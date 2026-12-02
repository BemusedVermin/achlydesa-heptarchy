package observe_test

import (
	"reflect"
	"sync"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/observe"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

type source struct {
	now   int64
	cap   int
	space *space.Space
	store *store.Store
}

func (s *source) Now() int64                   { return s.now }
func (s *source) Space() *space.Space          { return s.space }
func (s *source) Store() *store.Store          { return s.store }
func (s *source) Cap() int                     { return s.cap }
func (s *source) Sight() registry.SightID      { return "sight.test" }
func (s *source) NeverForgets() registry.TagID { return 0 }

func newSource(tb testing.TB) *source {
	tb.Helper()
	catalog := space.Fixed{
		Terrains: map[registry.TerrainID]space.Terrain{
			"terrain.air":  {ID: "terrain.air"},
			"terrain.wall": {ID: "terrain.wall", Solid: true, Opaque: true},
		},
		Sights: map[registry.SightID]space.SightProfile{"sight.test": {Radius: 6, Depth: 1}},
	}
	src := space.FuncSource(func(c kernel.Cell) space.Terrain {
		if c.Hex.Q == 3 && c.Hex.R == 0 {
			return space.Terrain{ID: "terrain.wall", Solid: true, Opaque: true}
		}
		return space.Terrain{ID: "terrain.air"}
	})
	world := kernel.NewWorld(1)
	return &source{
		cap:   2,
		space: space.New(src, space.Prisms{}, catalog),
		store: store.New(world, (*registry.Registry)(nil).Schema()),
	}
}

func fact(subject kernel.UID, confidence float64) kernel.Fact {
	return kernel.Fact{Subject: subject, Claim: "claim.at", Origin: "origin.seen", Confidence: confidence}
}

func TestPerceptsBuiltInParallelEqualThoseBuiltInOrder(t *testing.T) {
	src := newSource(t)
	o := observe.New(src)
	agents := make([]kernel.UID, 0, 12)
	for i := range 12 {
		uid := kernel.UID(i + 1)
		at := kernel.Cell{Hex: kernel.Hex{Q: i - 6, R: i % 3}}
		if err := src.space.Place(uid, at); err != nil {
			t.Fatal(err)
		}
		o.Learn(uid, fact(kernel.UID(100+i), 0.5))
		agents = append(agents, uid)
	}
	for _, uid := range agents {
		if err := o.Prepare(uid); err != nil {
			t.Fatal(err)
		}
	}
	inOrder := make([]observe.Percept, len(agents))
	for i, uid := range agents {
		p, err := o.Percept(uid)
		if err != nil {
			t.Fatal(err)
		}
		inOrder[i] = p
	}
	parallel := make([]observe.Percept, len(agents))
	errs := make([]error, len(agents))
	var wg sync.WaitGroup
	for i, uid := range agents {
		wg.Go(func() { parallel[i], errs[i] = o.Percept(uid) })
	}
	wg.Wait()
	for i := range agents {
		if errs[i] != nil {
			t.Fatal(errs[i])
		}
		if !reflect.DeepEqual(parallel[i], inOrder[i]) {
			t.Errorf("agent %d: percept in parallel differs from percept in order", agents[i])
		}
	}
	if len(inOrder[0].Visible) == 0 || len(inOrder[0].Cells) == 0 {
		t.Errorf(
			"percept saw %d bodies and %d cells, want some of each",
			len(inOrder[0].Visible), len(inOrder[0].Cells),
		)
	}
}

func TestLearnPastTheCapForgetsTheLeastSureThenTheOldest(t *testing.T) {
	src := newSource(t)
	o := observe.New(src)
	o.Learn(1, fact(10, 0.9))
	src.now = 5
	o.Learn(1, fact(11, 0.3))
	src.now = 6
	o.Learn(1, fact(12, 0.6))
	got := o.Facts(1)
	if len(got) != 2 || got[0].Subject != 10 || got[1].Subject != 12 {
		t.Errorf("facts after the cap = %+v, want subjects 10 and 12", got)
	}
	if result := o.Learn(1, fact(13, 0.1)); result.Kept {
		t.Error("a fact weaker than every other was kept past the cap")
	}
}

func TestSavedStateImportsAsItWas(t *testing.T) {
	src := newSource(t)
	o := observe.New(src)
	o.Learn(1, fact(10, 0.9))
	o.MarkSeen(1, []kernel.Cell{{Hex: kernel.Hex{Q: 1, R: 2}}, {Hex: kernel.Hex{Q: -20, R: 3}, Depth: 4}})
	copied := observe.New(src)
	if err := copied.Import(o.Export()); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(copied.Export(), o.Export()) {
		t.Error("export after import differs")
	}
	if !copied.HasSeen(1, kernel.Cell{Hex: kernel.Hex{Q: 1, R: 2}}) {
		t.Error("a seen cell was lost")
	}
}

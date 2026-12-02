package agents

import (
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/observe"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

var wall = api.Hex{Q: 2, R: 0}

func sightWorld(tb testing.TB) *gameworld.World {
	tb.Helper()
	w := gameworld.NewWorld(1)
	w.Content = contenttest.Sample(tb)
	w.BuildSpace(space.FuncSource(func(c api.Cell) space.Terrain {
		if c.Hex == wall {
			return space.Terrain{ID: "terrain.wall", Solid: true, Opaque: true}
		}
		return space.Terrain{ID: "terrain.air"}
	}), space.Prisms{})
	return w
}

// observingWorld is sightWorld with the observation rule's extras installed.
func observingWorld(tb testing.TB) *gameworld.World {
	tb.Helper()
	w := sightWorld(tb)
	if err := actions.InstallEffects(w); err != nil {
		tb.Fatal(err)
	}
	if err := installObserve(w); err != nil {
		tb.Fatal(err)
	}
	return w
}

func spawnBody(tb testing.TB, w *gameworld.World, at api.Cell) ecs.Entity {
	tb.Helper()
	body := w.NewIdentified("template.test")
	placeAt(tb, w, body, at)
	ecs.NewMap[comp.Body](w.ECS).Add(body, &comp.Body{})
	return body
}

func at(q, r, depth int) api.Cell { return api.Cell{Hex: api.Hex{Q: q, R: r}, Depth: depth} }

func TestABodySeesOnlyInsideItsRadiusAndLineOfSight(t *testing.T) {
	w := observingWorld(t)
	cfg := w.Content.Agents()
	sight, _ := w.Content.Sight(cfg.Sight)
	radius := sight.Radius
	looker := spawnBody(t, w, at(0, 0, 0))
	near := spawnBody(t, w, at(0, 3, 0))
	edge := spawnBody(t, w, at(-radius, 0, 0))
	beyond := spawnBody(t, w, at(-radius-1, 0, 0))
	behindWall := spawnBody(t, w, at(4, 0, 0))
	tooDeep := spawnBody(t, w, at(0, 1, sight.Depth+1))
	corpse := spawnBody(t, w, at(0, -2, 0))
	ecs.NewMap[comp.Dead](w.ECS).Add(corpse, &comp.Dead{})

	if err := sense(w, looker); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name       string
		body       ecs.Entity
		where      api.Cell
		seen, dead bool
	}{
		{"near", near, at(0, 3, 0), true, false},
		{"at the edge of the radius", edge, at(-radius, 0, 0), true, false},
		{"beyond the radius", beyond, api.Cell{}, false, false},
		{"behind a wall", behindWall, api.Cell{}, false, false},
		{"deeper than sight", tooDeep, api.Cell{}, false, false},
		{"dead", corpse, at(0, -2, 0), true, true},
	} {
		uid := w.UIDOf(test.body)
		fact, seen := w.Best(looker, uid, cfg.AtClaim)
		if seen != test.seen || (seen && fact.Value != observe.CellValue(test.where)) {
			t.Errorf("%s: at fact = %+v, %v; want seen %v at %v", test.name, fact, seen, test.seen, test.where)
		}
		if _, dead := w.Best(looker, uid, cfg.DeadClaim); dead != test.dead {
			t.Errorf("%s: dead fact known = %v, want %v", test.name, dead, test.dead)
		}
	}
	if got := w.Observe().About(w.UIDOf(looker), w.UIDOf(looker)); len(got) != 0 {
		t.Errorf("the looker learned about itself: %v", got)
	}
}

func TestANewSightingReplacesTheOldAndAnUnseenMoveIsNotKnown(t *testing.T) {
	w := observingWorld(t)
	cfg := w.Content.Agents()
	looker := spawnBody(t, w, at(0, 0, 0))
	walker := spawnBody(t, w, at(0, 2, 0))
	uid := w.UIDOf(walker)
	if err := sense(w, looker); err != nil {
		t.Fatal(err)
	}
	placeAt(t, w, walker, at(5, 0, 0))
	w.Warp(10)
	if err := sense(w, looker); err != nil {
		t.Fatal(err)
	}
	if fact, _ := w.Best(
		looker,
		uid,
		cfg.AtClaim,
	); fact.Value != observe.CellValue(at(0, 2, 0)) ||
		fact.Tick != 0 {
		t.Errorf("after an unseen move the belief is %+v, want the old cell at tick 0", fact)
	}
	placeAt(t, w, walker, at(1, 1, 0))
	w.Warp(20)
	if err := sense(w, looker); err != nil {
		t.Fatal(err)
	}
	facts := w.Observe().About(w.UIDOf(looker), uid)
	if len(facts) != 1 || facts[0].Value != observe.CellValue(at(1, 1, 0)) || facts[0].Tick != 20 {
		t.Errorf("after a new sighting the beliefs are %+v, want one at (1,1,0) from tick 20", facts)
	}
}

func TestReSensingAnUnchangedScenePublishesNothing(t *testing.T) {
	w := observingWorld(t)
	looker := spawnBody(t, w, at(0, 0, 0))
	spawnBody(t, w, at(0, 2, 0))
	corpse := spawnBody(t, w, at(0, -2, 0))
	ecs.NewMap[comp.Dead](w.ECS).Add(corpse, &comp.Dead{})
	var learned int
	w.Bus.SubscribeAll("test", func(_ *gameworld.World, e api.Event) {
		if _, ok := e.(api.FactLearned); ok {
			learned++
		}
	})
	for _, look := range []struct {
		name string
		tick int64
		want int
	}{
		{"first look", 0, 3},
		{"second look at the same scene", 10, 0},
	} {
		learned = 0
		w.Warp(look.tick)
		if err := sense(w, looker); err != nil {
			t.Fatal(err)
		}
		if _, err := w.Bus.Drain(w); err != nil {
			t.Fatal(err)
		}
		if learned != look.want {
			t.Errorf("%s published %d FactLearned, want %d", look.name, learned, look.want)
		}
	}
}

func BenchmarkThousandAgentsSenseOnce(b *testing.B) {
	w := observingWorld(b)
	bundle := contenttest.SampleBundle(b)
	bundle.World.Geography = "geography.deep"
	w.Content = contenttest.Registry(b, bundle)
	w.Epoch = 2
	var bodies []ecs.Entity
	for i := range 1000 {
		bodies = append(bodies, spawnBody(b, w, at(i%32*2, i/32*2, i/7%4)))
	}
	b.ResetTimer()
	for b.Loop() {
		for _, body := range bodies {
			if err := sense(w, body); err != nil {
				b.Fatal(err)
			}
			if _, err := w.Bus.Drain(w); err != nil {
				b.Fatal(err)
			}
		}
	}
}

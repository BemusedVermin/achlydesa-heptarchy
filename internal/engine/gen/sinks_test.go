package gen_test

import (
	"testing"

	"pgregory.net/rapid"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

const (
	sinkRim   = 1
	sinkFloor = 7
)

const (
	walkMove   kernel.ContentID = "move.walk"
	verifyMove kernel.ContentID = "move.verify"
)

var testMoves = space.Fixed{Moves: map[kernel.ContentID]space.MoveProfile{
	walkMove:   {MaxStepUp: 1, MaxStepDown: 1, MaxDrop: 8},
	verifyMove: {MaxStepUp: 1, MaxStepDown: 1, MaxDrop: 1},
}}

// tryStep is Space.Step with a plain ok, for tests that only ask whether a step exists.
func tryStep(m *space.Space, from kernel.Cell, dir kernel.Dir, move kernel.ContentID) (space.Step, bool, error) {
	step, refusal, err := m.Step(from, dir, move)
	return step, !refusal.Refused(), err
}

type sinkWorld struct {
	m      *space.Space
	src    *gen.Source
	open   space.Terrain
	bounds space.Bounds
}

func sinkParams(riserChance float64) map[string]float64 {
	return map[string]float64{
		"spacing": 44, "jitter": 0.4, "density": 1, "riser_chance": riserChance,
		"rim_depth": sinkRim, "lap_height": 3, "laps": 2, "headroom": 2,
		"shaft_radius": 1.5, "outer_radius": 8,
	}
}

func newSinkWorld(tb testing.TB, seed, epoch uint64, riserChance float64) sinkWorld {
	tb.Helper()
	reg := sample(tb)
	fixed, err := gen.NewWorld(reg, 0)
	if err != nil {
		tb.Fatal(err)
	}
	open, err := gen.Terrain(reg, reg.World().Open)
	if err != nil {
		tb.Fatal(err)
	}
	edge, err := gen.Terrain(reg, reg.World().Edge)
	if err != nil {
		tb.Fatal(err)
	}
	stages := gen.NewStages()
	if err := gen.RegisterSinks(stages); err != nil {
		tb.Fatal(err)
	}
	src, err := gen.Compose(gen.Config{
		Seed: seed, Epoch: epoch, Bounds: fixed.Bounds(),
		Geography: registry.GeographyDef{Stages: []registry.StageDef{
			{Stage: gen.SinksStage, Params: sinkParams(riserChance)},
		}},
		Stages: stages, Fixed: fixed, Open: open,
	})
	if err != nil {
		tb.Fatal(err)
	}
	m := space.New(src, space.Prisms{}, testMoves)
	m.SetBounds(fixed.Bounds(), edge)
	return sinkWorld{m: m, src: src, open: open, bounds: fixed.Bounds()}
}

func (w sinkWorld) standable(tb testing.TB, cell kernel.Cell) bool {
	tb.Helper()
	ok, err := w.m.Standable(cell)
	if err != nil {
		tb.Fatal(err)
	}
	return ok
}

func (w sinkWorld) findShaft(tb testing.TB) kernel.Hex {
	tb.Helper()
	for row := w.bounds.MinRow; row <= w.bounds.MaxRow; row++ {
		for col := w.bounds.MinCol; col <= w.bounds.MaxCol; col++ {
			hex := space.FromOffsetOddR(col, row)
			column := true
			for depth := sinkRim; depth <= sinkFloor; depth++ {
				terrain, err := w.m.TerrainAt(kernel.Cell{Hex: hex, Depth: depth})
				if err != nil {
					tb.Fatal(err)
				}
				column = column && !terrain.Solid
			}
			if column {
				return hex
			}
		}
	}
	tb.Fatal("no shaft found")
	return kernel.Hex{}
}

func hexesAround(center kernel.Hex, radius int) []kernel.Hex {
	var hexes []kernel.Hex
	for dq := -radius; dq <= radius; dq++ {
		for dr := -radius; dr <= radius; dr++ {
			if dq+dr >= -radius && dq+dr <= radius {
				hexes = append(hexes, kernel.Hex{Q: center.Q + dq, R: center.R + dr})
			}
		}
	}
	return hexes
}

func (w sinkWorld) walkable(tb testing.TB, from, to kernel.Cell) bool {
	tb.Helper()
	seen := map[kernel.Cell]bool{from: true}
	queue := []kernel.Cell{from}
	for len(queue) > 0 {
		cur := queue[0]
		queue = queue[1:]
		if cur == to {
			return true
		}
		for dir := range kernel.DirCount {
			step, ok, err := tryStep(w.m, cur, kernel.Dir(dir), walkMove)
			if err != nil {
				tb.Fatal(err)
			}
			if !ok || step.Kind == space.StepDrop || seen[step.To.Cell] {
				continue
			}
			seen[step.To.Cell] = true
			queue = append(queue, step.To.Cell)
		}
	}
	return false
}

func TestSinkAndRiserCanBeWalked(t *testing.T) {
	for _, tc := range []struct {
		name        string
		riserChance float64
	}{{"sink", 0}, {"riser", 1}} {
		t.Run(tc.name, func(t *testing.T) {
			w := newSinkWorld(t, 3, 0, tc.riserChance)
			shaft := w.findShaft(t)
			bottom := kernel.Cell{Hex: shaft, Depth: sinkFloor}
			if !w.standable(t, bottom) {
				t.Fatalf("shaft bottom %v is not standable", bottom)
			}
			var rim kernel.Cell
			for _, hex := range hexesAround(shaft, 9) {
				if cell := (kernel.Cell{Hex: hex, Depth: sinkRim}); w.standable(t, cell) {
					rim = cell
					break
				}
			}
			if rim == (kernel.Cell{}) {
				t.Fatal("no floor at the rim depth")
			}
			if !w.walkable(t, rim, bottom) {
				t.Errorf("no walk without drops from rim %v down to bottom %v", rim, bottom)
			}
			if !w.walkable(t, bottom, rim) {
				t.Errorf("no walk without drops from bottom %v up to rim %v", bottom, rim)
			}
		})
	}
}

func TestSinkShaftIsAFall(t *testing.T) {
	w := newSinkWorld(t, 3, 0, 0)
	shaft := w.findShaft(t)
	var deepest space.Step
	for _, hex := range hexesAround(shaft, 9) {
		from := kernel.Cell{Hex: hex, Depth: sinkRim}
		if !w.standable(t, from) {
			continue
		}
		for dir := range kernel.DirCount {
			step, ok, err := tryStep(w.m, from, kernel.Dir(dir), walkMove)
			if err != nil {
				t.Fatal(err)
			}
			if ok && step.Kind == space.StepDrop && step.Fall > deepest.Fall {
				deepest = step
			}
		}
	}
	if deepest.Fall < 2 {
		t.Fatalf("deepest drop from the rim level is %d, want several depth steps", deepest.Fall)
	}
	if !w.standable(t, deepest.To.Cell) {
		t.Errorf("fall lands on %v, which is not standable", deepest.To.Cell)
	}
}

func TestSinksIgnoreChunkOrder(t *testing.T) {
	var keys []space.ChunkKey
	for r := range 3 {
		for q := range 4 {
			keys = append(keys, space.ChunkKey{Q: q, R: r})
		}
	}
	reference := newSinkWorld(t, 5, 1, 0.5)
	fixed, err := gen.NewWorld(sample(t), 0)
	if err != nil {
		t.Fatal(err)
	}
	want := map[space.ChunkKey]string{}
	changed := false
	for _, key := range keys {
		want[key] = drawChunk(t, reference.src, key, reference.open)
		changed = changed || want[key] != drawChunk(t, fixed, key, reference.open)
	}
	if !changed {
		t.Fatal("no sink reaches the chunks")
	}
	rapid.Check(t, func(rt *rapid.T) {
		w := newSinkWorld(t, 5, 1, 0.5)
		order := rapid.Permutation(keys).Draw(rt, "order")
		for _, key := range order {
			if got := drawChunk(t, w.src, key, w.open); got != want[key] {
				rt.Fatalf("chunk %v differs when built in order %v", key, order)
			}
		}
	})
}

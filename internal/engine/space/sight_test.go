package space

import (
	"slices"
	"testing"

	"pgregory.net/rapid"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

func TestSeesAgreesWithVisible(t *testing.T) {
	m := New(FuncSource(checkerSource), Prisms{}, catalog)
	rapid.Check(t, func(rt *rapid.T) {
		from := cell(
			rapid.IntRange(-10, 10).Draw(rt, "q"),
			rapid.IntRange(-10, 10).Draw(rt, "r"),
			rapid.IntRange(-3, 3).Draw(rt, "depth"),
		)
		radius, depthRange := rapid.IntRange(0, 5).Draw(rt, "radius"), rapid.IntRange(0, 2).Draw(rt, "depthRange")
		visible, err := m.Visible(from, sight(radius, depthRange))
		if err != nil {
			rt.Fatal(err)
		}
		for _, to := range m.CellsIn(from.Hex, radius+1, from.Depth-depthRange-1, from.Depth+depthRange+1) {
			sees, err := m.Sees(from, to, sight(radius, depthRange))
			if err != nil {
				rt.Fatal(err)
			}
			if want := slices.Contains(visible, to); sees != want {
				rt.Fatalf("Sees(%v, %v) = %v, Visible says %v", from, to, sees, want)
			}
		}
	})
}

func visibleSet(t *testing.T, m *Space, from kernel.Cell, radius, depthRange int) map[kernel.Cell]bool {
	t.Helper()
	cells, err := m.Visible(from, sight(radius, depthRange))
	if err != nil {
		t.Fatal(err)
	}
	set := make(map[kernel.Cell]bool, len(cells))
	for _, c := range cells {
		set[c] = true
	}
	return set
}

func TestVisibleOpenRoomAndWalls(t *testing.T) {
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		if c.Depth != 0 || Distance(c.Hex, kernel.Hex{}) > 3 {
			return rock
		}
		return air
	}), Prisms{}, catalog)
	seen := visibleSet(t, m, cell(0, 0, 0), 6, 0)
	for _, c := range m.CellsIn(kernel.Hex{}, 3, 0, 0) {
		if !seen[c] {
			t.Errorf("room cell %v not visible", c)
		}
	}
	for _, c := range m.CellsIn(kernel.Hex{}, 4, 0, 0) {
		if Distance(c.Hex, kernel.Hex{}) == 4 && !seen[c] {
			t.Errorf("wall cell %v not visible", c)
		}
	}
	for _, c := range m.CellsIn(kernel.Hex{}, 6, 0, 0) {
		if Distance(c.Hex, kernel.Hex{}) >= 5 && seen[c] {
			t.Errorf("cell %v behind the wall is visible", c)
		}
	}
}

func TestVisibleShaftAndRock(t *testing.T) {
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		if c.Depth < 1 {
			return air
		}
		return rock
	}), Prisms{}, catalog)
	dig(t, m, cell(1, 0, 1), cell(1, 0, 2), cell(1, 0, 3), cell(1, 0, 4))
	dig(t, m, cell(-3, 0, 4))
	seen := visibleSet(t, m, cell(0, 0, 0), 4, 4)
	for depth := 1; depth <= 4; depth++ {
		if !seen[cell(1, 0, depth)] {
			t.Errorf("shaft cell at depth %d not visible", depth)
		}
	}
	if seen[cell(-3, 0, 4)] {
		t.Error("tunnel through solid rock is visible")
	}
}

func TestVisibleRampDown(t *testing.T) {
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		floor := 1 + max(0, c.Hex.Q)
		if c.Depth >= floor {
			return rock
		}
		return air
	}), Prisms{}, catalog)
	seen := visibleSet(t, m, cell(0, 0, 0), 4, 4)
	for q := 1; q <= 4; q++ {
		if !seen[cell(q, 0, q)] {
			t.Errorf("ramp cell %v not visible", cell(q, 0, q))
		}
	}
}

func TestVisibleSortedAndStable(t *testing.T) {
	m := floorWorld()
	raise(t, m, cell(1, 0, 0), cell(-2, 1, 0))
	first, err := m.Visible(cell(0, 0, 0), sight(5, 2))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.IsSortedFunc(first, CompareCells) {
		t.Error("result is not sorted by Depth, R, Q")
	}
	again, err := m.Visible(cell(0, 0, 0), sight(5, 2))
	if err != nil || !slices.Equal(first, again) {
		t.Fatalf("repeat call differs: %v", err)
	}
}

func BenchmarkVisible(b *testing.B) {
	m := floorWorld()
	for _, c := range m.CellsIn(kernel.Hex{Q: 2, R: -1}, 1, 0, 0) {
		_ = m.Edit(c, rock.ID)
	}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := m.Visible(cell(0, 0, 0), sight(6, 6)); err != nil {
			b.Fatal(err)
		}
	}
}

func TestAnEditDropsOnlyTheSightsWhoseReachTouchesItsChunk(t *testing.T) {
	m := floorWorld()
	near, far := cell(2, 2, 0), cell(5*ChunkSize, 2, 0)
	for _, from := range []kernel.Cell{near, far} {
		if _, err := m.Visible(from, sight(4, 2)); err != nil {
			t.Fatal(err)
		}
	}
	remembered := func(from kernel.Cell) bool {
		entry, ok := m.sights[sightKey{from: from, radius: 4, depthRange: 2}]
		return ok && m.current(entry.stamps)
	}
	if err := m.Edit(cell(ChunkSize-1, 0, 0), rock.ID); err != nil {
		t.Fatal(err)
	}
	if remembered(near) {
		t.Error("the sight from the edited chunk is still remembered")
	}
	if !remembered(far) {
		t.Error("an edit four chunks away dropped a sight that cannot reach it")
	}
}

func TestVisibleRemembersUntilAnEdit(t *testing.T) {
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		if c.Depth != 0 {
			return rock
		}
		return air
	}), Prisms{}, catalog)
	from := cell(0, 0, 0)
	first, err := m.Visible(from, sight(4, 0))
	if err != nil {
		t.Fatal(err)
	}
	want := slices.Clone(first)
	first[0] = cell(9, 9, 9)
	again, err := m.Visible(from, sight(4, 0))
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(again, want) {
		t.Fatal("a remembered result changed when the caller edited its copy")
	}

	wall := cell(1, 0, 0)
	if !slices.Contains(again, cell(3, 0, 0)) {
		t.Fatal("setup: the open room should show (3,0)")
	}
	if err := m.Edit(wall, rock.ID); err != nil {
		t.Fatal(err)
	}
	after, err := m.Visible(from, sight(4, 0))
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := m.computeVisible(from, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(after, fresh) {
		t.Error("after an edit, Visible differs from a fresh computation")
	}
	if slices.Contains(after, cell(3, 0, 0)) {
		t.Error("the new wall at (1,0) should hide (3,0)")
	}
}

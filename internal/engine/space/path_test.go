package space

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

func TestPathDownRamp(t *testing.T) {
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		if c.Depth >= 1+max(0, c.Hex.Q) {
			return rock
		}
		return air
	}), Prisms{}, catalog)
	route, ok, err := m.Path(cell(0, 0, 0), cell(3, 0, 3), walk, nil, 1000)
	if err != nil || !ok {
		t.Fatalf("Path = %v, %v, %v; want a route", route, ok, err)
	}
	if route[0] != cell(0, 0, 0) || route[len(route)-1] != cell(3, 0, 3) || len(route) != 4 {
		t.Errorf("route = %v", route)
	}
}

func TestPathLedgeAndDrop(t *testing.T) {
	high := FuncSource(func(c kernel.Cell) Terrain {
		floor := 1
		if c.Hex.Q >= 1 {
			floor = -2
		}
		if c.Depth >= floor {
			return rock
		}
		return air
	})
	m := New(high, Prisms{}, catalog)
	top, low := cell(1, 0, -3), cell(0, 0, 0)

	if _, ok, err := m.Path(low, top, walk, nil, 2000); err != nil || ok {
		t.Errorf("climbing a 3-cell ledge: ok=%v err=%v; want refused", ok, err)
	}
	route, ok, err := m.Path(top, low, walk, nil, 2000)
	if err != nil || !ok {
		t.Fatalf("dropping down the ledge: %v %v", ok, err)
	}
	if route[len(route)-1] != low {
		t.Errorf("route = %v", route)
	}
}

func TestPathGivesUp(t *testing.T) {
	m := floorWorld()
	raise(t, m, cell(50, 0, 0))
	route, ok, err := m.Path(cell(0, 0, 0), cell(50, 0, 0), walk, nil, 200)
	if err != nil || ok || route != nil {
		t.Errorf("Path = %v, %v, %v; want no route", route, ok, err)
	}

	solid := New(FuncSource(func(kernel.Cell) Terrain { return rock }), Prisms{}, catalog)
	if _, ok, err := solid.Path(cell(0, 0, 0), cell(5, 0, 0), walk, nil, 100); err != nil || ok {
		t.Errorf("all-solid map: ok=%v err=%v", ok, err)
	}
}

func TestReachableWalksTheStepRulesWithinTheLimit(t *testing.T) {
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		if c.Depth >= 1+max(0, c.Hex.Q) {
			return rock
		}
		return air
	}), Prisms{}, catalog)
	reached, err := m.Reachable(cell(0, 0, 0), walk, 3, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(reached, cell(3, 0, 3)) {
		t.Error("the ramp's third cell, three steps away, was not reached")
	}
	if slices.Contains(reached, cell(4, 0, 4)) {
		t.Error("a cell four steps away was reached with a limit of three")
	}
	if !slices.Contains(reached, cell(0, 0, 0)) {
		t.Error("the start is not in the reached set")
	}
	if !slices.IsSortedFunc(reached, CompareCells) {
		t.Error("Reachable is not sorted by Depth, R, Q")
	}
	only, err := m.Reachable(cell(0, 0, 0), walk, 3, func(c kernel.Cell) bool { return c.Hex.Q <= 1 })
	if err != nil {
		t.Fatal(err)
	}
	if slices.Contains(only, cell(2, 0, 2)) {
		t.Error("allow did not stop the search at q=1")
	}
}

func TestPathDeterministic(t *testing.T) {
	m := floorWorld()
	raise(t, m, cell(1, 0, 0), cell(1, -1, 0), cell(2, -1, 0))
	first, ok, err := m.Path(cell(0, 0, 0), cell(4, 0, 0), walk, nil, 1000)
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	again, _, _ := m.Path(cell(0, 0, 0), cell(4, 0, 0), walk, nil, 1000)
	if !slices.Equal(first, again) {
		t.Fatalf("route changed between calls: %v, then %v", first, again)
	}
}

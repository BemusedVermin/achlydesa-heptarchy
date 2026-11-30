package space

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

func TestPlacingKeepsPositionsAndOccupantsInStep(t *testing.T) {
	m := New(nil, Prisms{}, catalog)
	here, there := cell(0, 0, 0), cell(3, 0, 1)
	for _, id := range []kernel.UID{7, 2, 5} {
		if err := m.Place(id, here); err != nil {
			t.Fatal(err)
		}
	}
	if got := m.At(here); !slices.Equal(got, []kernel.UID{2, 5, 7}) {
		t.Fatalf("At(here) = %v, want UID order 2 5 7", got)
	}
	if err := m.Place(5, there); err != nil {
		t.Fatal(err)
	}
	m.Remove(7)
	if got := m.At(here); !slices.Equal(got, []kernel.UID{2}) {
		t.Errorf("At(here) after a move and a removal = %v, want 2", got)
	}
	if at, ok := m.Position(5); !ok || at != there {
		t.Errorf("Position(5) = %v %v, want %v", at, ok, there)
	}
	if _, ok := m.Position(7); ok {
		t.Error("a removed entity still has a position")
	}
	if err := m.Place(0, here); err == nil {
		t.Error("placing UID 0 succeeded")
	}
	m.Reset(FuncSource(checkerSource), Prisms{})
	if !slices.Equal(m.Placed(), []kernel.UID{2, 5}) {
		t.Errorf("Placed after a reset = %v, want 2 5", m.Placed())
	}
}

func TestWithinFindsTheSameEntitiesWhicheverWayItSearches(t *testing.T) {
	m := New(nil, Prisms{}, catalog)
	center := cell(0, 0, 0)
	placed := map[kernel.UID]kernel.Cell{
		1: cell(9, 0, 0), 2: cell(2, -1, 0), 3: cell(0, 0, 3), 4: cell(-3, 3, 1), 5: cell(0, 0, 0),
	}
	for id, at := range placed {
		if err := m.Place(id, at); err != nil {
			t.Fatal(err)
		}
	}
	want := []kernel.UID{2, 4, 5}
	if got := slices.Collect(m.Within(center, 3, 2)); !slices.Equal(got, want) {
		t.Errorf("Within over few occupied cells = %v, want %v", got, want)
	}
	for id := range kernel.UID(200) {
		if err := m.Place(id+100, cell(int(id), 50, 0)); err != nil {
			t.Fatal(err)
		}
	}
	if got := slices.Collect(m.Within(center, 3, 2)); !slices.Equal(got, want) {
		t.Errorf("Within over many occupied cells = %v, want %v", got, want)
	}
}

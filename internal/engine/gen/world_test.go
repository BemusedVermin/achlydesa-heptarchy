package gen_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

func TestWorldSourcePlacesEachPlaceInTheFill(t *testing.T) {
	bundle := sampleBundle(t)
	noStart(&bundle)
	bundle.World = registry.WorldDef{
		Cols: 32, Rows: 16, MinDepth: 0, MaxDepth: 5,
		Fill: "terrain.air", Edge: "terrain.packed_clay", Open: "terrain.air",
	}
	legend := map[string]kernel.ContentID{"#": "terrain.packed_clay"}
	bundle.Places = map[string]registry.PlaceDef{
		"place.test.b": {
			Name:   "text.place.test.b",
			At:     registry.PlaceAt{Col: 20, Row: 10, Depth: 3},
			Layers: []registry.LayerDef{{Depth: 1, Rows: []string{"#c#", " # "}}},
			Legend: legend,
			Marks:  map[string]string{"c": "creature"},
			Spawns: map[string]kernel.ContentID{"c": "template.creature.moving_clay"},
		},
		"place.test.a": {
			Name:   "text.place.test.a",
			At:     registry.PlaceAt{Col: 2, Row: 2},
			Layers: []registry.LayerDef{{Depth: 0, Rows: []string{"###", "#@#", "#c#"}}},
			Legend: legend,
			Marks:  map[string]string{"@": "start", "c": "creature"},
			Spawns: map[string]kernel.ContentID{"c": "template.creature.moving_clay"},
		},
	}
	bundle.Text["text.place.test.a"] = "a"
	bundle.Text["text.place.test.b"] = "b"
	src, err := gen.NewWorld(newRegistry(t, bundle), 0)
	if err != nil {
		t.Fatal(err)
	}
	world := space.New(src, space.Prisms{}, space.Fixed{})
	world.SetBounds(src.Bounds(), src.Edge())

	cell := func(col, row, depth int) kernel.Cell {
		return kernel.Cell{Hex: space.FromOffsetOddR(col, row), Depth: depth}
	}
	tests := []struct {
		name string
		cell kernel.Cell
		want kernel.ContentID
	}{
		{"a wall of place a", cell(2, 3, 0), "terrain.packed_clay"},
		{"the start of place a", cell(3, 3, 0), "terrain.air"},
		{"a wall of place b, deeper", cell(21, 11, 4), "terrain.packed_clay"},
		{"a space in place b leaves the fill", cell(20, 11, 4), "terrain.air"},
		{"the fill between them", cell(10, 6, 2), "terrain.air"},
		{"place b's cell at the wrong depth", cell(21, 11, 3), "terrain.air"},
		{"west of the bounds", cell(-1, 3, 0), "terrain.packed_clay"},
		{"below the bounds", cell(10, 6, 6), "terrain.packed_clay"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := world.TerrainAt(test.cell)
			if err != nil {
				t.Fatal(err)
			}
			if got.ID != test.want {
				t.Errorf("At(%v) = %q, want %q", test.cell, got.ID, test.want)
			}
		})
	}

	if got, ok := src.Mark("place.test.a", "start"); !ok || got != cell(3, 3, 0) {
		t.Errorf("Mark(place.test.a, start) = %v, %v; want %v", got, ok, cell(3, 3, 0))
	}
	if _, ok := src.Mark("place.test.b", "start"); ok {
		t.Error("place.test.b has a start mark, want marks kept per place")
	}
	var spawned []kernel.Cell
	for _, spawn := range src.Spawns() {
		spawned = append(spawned, spawn.Cell)
	}
	if want := []kernel.Cell{cell(3, 4, 0), cell(21, 10, 4)}; !slices.Equal(spawned, want) {
		t.Errorf("spawns at %v, want %v (places in ID order)", spawned, want)
	}
}

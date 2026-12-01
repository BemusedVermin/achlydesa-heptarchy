package gen_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// landmarkTownBundle is the test town in a world with the deep, and a lake laid in the deep a walk
// outside it and at least two depths below it.
func landmarkTownBundle(tb testing.TB) registry.Bundle {
	tb.Helper()
	bundle := townBundle(tb)
	bundle.World.Geography = "geography.deep"
	edit(bundle.Geographies, "geography.deep", func(geography *registry.GeographyDef) {
		geography.Landmarks = []registry.GeographyLandmark{{
			Piece: "piece.lake", Near: townID, MinDistance: 26, MaxDistance: 34, MinDepth: 2, MaxDepth: 5,
		}}
	})
	return bundle
}

func TestALandmarkStandsInTheDeepOutsideItsTown(t *testing.T) {
	reg := newRegistry(t, landmarkTownBundle(t))
	def, _ := reg.Settlement(townID)
	center := space.FromOffsetOddR(def.At.Col, def.At.Row)
	reach := 34 + space.ChunkSize
	for seed := uint64(1); seed <= 4; seed++ {
		src, err := gen.NewWorld(reg, seed)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		outside := 0
		for _, spawn := range src.Spawns() {
			if spawn.Template != "template.source.lake" {
				continue
			}
			switch distance := space.Distance(spawn.Cell.Hex, center); {
			case distance <= def.Radius:
				t.Errorf("seed %d: the lake stands inside the town at %v", seed, spawn.Cell)
			case distance <= reach:
				outside++
			}
		}
		if outside == 0 {
			t.Errorf("seed %d: no lake stands in the deep near the town", seed)
		}
	}
}

func TestATownAndItsLandmarkConnectToTheDeep(t *testing.T) {
	reg := newRegistry(t, landmarkTownBundle(t))
	for seed := uint64(1); seed <= 4; seed++ {
		src, m := verifiedWorldOf(t, reg, seed, 0, 0, 0)
		openings := src.Openings()
		frontier := []kernel.Cell{openings[0].Cell, openings[0].Exit}
		seen := map[kernel.Cell]bool{frontier[0]: true, frontier[1]: true}
		for len(frontier) > 0 {
			from := frontier[0]
			frontier = frontier[1:]
			for dir := range kernel.Dir(kernel.DirCount) {
				step, ok, err := tryStep(m, from, dir, verifyMove)
				if err != nil {
					t.Fatal(err)
				}
				if ok && !seen[step.To.Cell] {
					seen[step.To.Cell] = true
					frontier = append(frontier, step.To.Cell)
				}
			}
		}
		for _, place := range []kernel.ContentID{townID, "piece.lake"} {
			reached := false
			for _, opening := range openings {
				reached = reached || opening.Place == place && (seen[opening.Cell] || seen[opening.Exit])
			}
			if !reached {
				t.Errorf("seed %d: %s is not reachable from %v", seed, place, openings[0].Place)
			}
		}
	}
}

package worldgen_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/explore"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/hexmap"
)

// landmarkTownBundle is the test town in a world with the deep, and a lake laid in the deep a walk
// outside it.
//
// TODO(C2-01.F1): a band of 2 to 5 leaves the lake cut off from the deep on seed 1.
func landmarkTownBundle(tb testing.TB) content.Bundle {
	tb.Helper()
	bundle := townBundle(tb)
	bundle.World.Geography = "geography.deep"
	contenttest.Edit(bundle.Geographies, "geography.deep", func(geography *content.GeographyDef) {
		geography.Landmarks = []content.GeographyLandmark{{
			Piece: "piece.lake", Near: townID, MinDistance: 26, MaxDistance: 34, MinDepth: 4, MaxDepth: 7,
		}}
	})
	return bundle
}

func TestALandmarkStandsInTheDeepOutsideItsTown(t *testing.T) {
	reg := contenttest.Registry(t, landmarkTownBundle(t))
	def, _ := reg.Settlement(townID)
	center := hexmap.FromOffsetOddR(def.At.Col, def.At.Row)
	reach := 34 + hexmap.ChunkSize
	for seed := uint64(1); seed <= 4; seed++ {
		src, err := explore.NewWorldSource(reg, seed)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		outside := 0
		for _, spawn := range src.Spawns() {
			if spawn.Template != "template.source.lake" {
				continue
			}
			switch distance := hexmap.Distance(spawn.Cell.Hex, center); {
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
	src, m := verifiedWorldOf(t, contenttest.Registry(t, landmarkTownBundle(t)), 1, 0, 0, 0)
	openings := src.Openings()
	frontier := []api.Cell{openings[0].Cell, openings[0].Exit}
	seen := map[api.Cell]bool{frontier[0]: true, frontier[1]: true}
	for len(frontier) > 0 {
		from := frontier[0]
		frontier = frontier[1:]
		for dir := range api.Dir(api.DirCount) {
			step, ok, err := m.Step(from, dir, verifyRules)
			if err != nil {
				t.Fatal(err)
			}
			if ok && !seen[step.To.Cell] {
				seen[step.To.Cell] = true
				frontier = append(frontier, step.To.Cell)
			}
		}
	}
	for _, place := range []api.ContentID{townID, "piece.lake"} {
		reached := false
		for _, opening := range openings {
			reached = reached || opening.Place == place && (seen[opening.Cell] || seen[opening.Exit])
		}
		if !reached {
			t.Errorf("%s is not reachable from %v", place, openings[0].Place)
		}
	}
}

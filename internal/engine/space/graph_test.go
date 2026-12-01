package space_test

import (
	"reflect"
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

var (
	rock = space.Terrain{ID: "rock", Solid: true, Opaque: true}
	air  = space.Terrain{ID: "air"}
)

// tunnelConfig is solid rock with a tunnel at depth 5 along R = 5 through chunks Q 0 to 2, and a sealed chamber
// in chunk (0, 1, 0).
func tunnelConfig(workers int) space.ChunkGraphConfig {
	ground := space.FuncSource(func(cell kernel.Cell) space.Terrain {
		tunnel := cell.Hex.R == 5 && cell.Hex.Q >= 5 && cell.Hex.Q <= 40
		chamber := cell.Hex.R >= 20 && cell.Hex.R <= 22 && cell.Hex.Q >= 5 && cell.Hex.Q <= 8
		if cell.Depth == 5 && (tunnel || chamber) {
			return air
		}
		return rock
	})
	return space.ChunkGraphConfig{
		Source:  ground,
		Bounds:  space.Bounds{MaxCol: 70, MaxRow: 40, MaxDepth: 20},
		Edge:    rock,
		Rules:   space.MoveProfile{MaxStepUp: 1, MaxStepDown: 1, MaxDrop: 3},
		Workers: workers,
	}
}

func TestARouteFollowsTheTunnelBetweenChunks(t *testing.T) {
	graph := space.NewChunkGraph(tunnelConfig(0))
	west, middle, east := space.ChunkKey{}, space.ChunkKey{Q: 1}, space.ChunkKey{Q: 2}
	route, ok, err := graph.Route(whole(west), whole(east), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !ok {
		t.Fatal("no route along the tunnel")
	}
	if want := []space.ChunkKey{west, middle, east}; !slices.Equal(route.Chunks, want) {
		t.Fatalf("route %v, want %v", route.Chunks, want)
	}
	if route.Cost != 50 {
		t.Fatalf("route cost %d, want 50: two links of 10 to the opening, 1 across and 14 on", route.Cost)
	}
	links, err := graph.Neighbors(middle)
	if err != nil {
		t.Fatal(err)
	}
	var linked []space.ChunkKey
	for _, link := range links {
		linked = append(linked, link.To)
	}
	if !slices.Equal(linked, []space.ChunkKey{west, east}) {
		t.Fatalf("middle chunk links %v, want the west and east chunks", links)
	}
	if _, ok, err := graph.Route(whole(west), whole(space.ChunkKey{R: 1}), 0); err != nil || ok {
		t.Fatalf("route into the sealed chamber: ok %v, err %v; want none", ok, err)
	}
}

func TestTheGraphIsTheSameColdOrWarmAndWithAnyWorkers(t *testing.T) {
	var keys []space.ChunkKey
	for r := range 3 {
		for q := range 4 {
			keys = append(keys, space.ChunkKey{Q: q, R: r})
		}
	}
	summaries := func(graph *space.ChunkGraph) []space.OpeningSummary {
		var out []space.OpeningSummary
		for _, key := range keys {
			summary, err := graph.Summary(key)
			if err != nil {
				t.Fatal(err)
			}
			out = append(out, summary)
		}
		return out
	}
	cold := space.NewChunkGraph(tunnelConfig(1))
	coldRoute, _, err := cold.Route(whole(space.ChunkKey{}), whole(space.ChunkKey{Q: 2}), 0)
	if err != nil {
		t.Fatal(err)
	}
	warm := space.NewChunkGraph(tunnelConfig(8))
	if err := warm.Prepare(keys); err != nil {
		t.Fatal(err)
	}
	warmRoute, _, err := warm.Route(whole(space.ChunkKey{}), whole(space.ChunkKey{Q: 2}), 0)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(coldRoute, warmRoute) {
		t.Fatalf("cold route %v, warm route %v", coldRoute, warmRoute)
	}
	if !reflect.DeepEqual(summaries(cold), summaries(warm)) {
		t.Fatal("summaries differ between one worker and eight")
	}
}

func TestARouteNeverCrossesAChunkBetweenAreasThatDoNotMeetInIt(t *testing.T) {
	cfg := tunnelConfig(0)
	cfg.Source = space.FuncSource(func(cell kernel.Cell) space.Terrain {
		if cell.Depth == 5 && cell.Hex.R == 5 && cell.Hex.Q >= 5 && cell.Hex.Q <= 40 && cell.Hex.Q != 24 {
			return air
		}
		return rock
	})
	graph := space.NewChunkGraph(cfg)
	west, middle, east := space.ChunkKey{}, space.ChunkKey{Q: 1}, space.ChunkKey{Q: 2}
	summary, err := graph.Summary(middle)
	if err != nil {
		t.Fatal(err)
	}
	if summary.Areas != 2 {
		t.Fatalf("middle chunk has %d areas, want 2 either side of the wall", summary.Areas)
	}
	if _, ok, err := graph.Route(whole(west), whole(east), 0); err != nil || ok {
		t.Fatalf("route across the walled middle chunk: ok %v, err %v; want none", ok, err)
	}
	if route, ok, err := graph.Route(whole(west), whole(middle), 0); err != nil || !ok || len(route.Chunks) != 2 {
		t.Fatalf("route into the middle chunk's west area: %v, ok %v, err %v", route, ok, err)
	}
}

func TestARouteWithANodeLimitStopsSearchingForAnUnreachableChunk(t *testing.T) {
	cfg := tunnelConfig(0)
	cfg.Source = space.FuncSource(func(cell kernel.Cell) space.Terrain {
		floor := cell.Depth == 5
		chamber := cell.Depth == 20 && cell.Hex.R == 8 && cell.Hex.Q >= 8 && cell.Hex.Q <= 10
		if floor || chamber {
			return air
		}
		return rock
	})
	cfg.Bounds = space.Bounds{MaxCol: 400, MaxRow: 400, MaxDepth: 40}
	graph := space.NewChunkGraph(cfg)
	if _, ok, err := graph.Route(
		whole(space.ChunkKey{Q: 5, R: 5}),
		whole(space.ChunkKey{Depth: 1}),
		10,
	); err != nil ||
		ok {
		t.Fatalf("route into the sealed chamber: ok %v, err %v; want none", ok, err)
	}
	if count := space.SummaryCount(graph); count > 100 {
		t.Fatalf("the search summarized %d chunks, want it to stop near its limit of 10 areas", count)
	}
}

func TestARouteFromACellStartsInThatCellsArea(t *testing.T) {
	cfg := tunnelConfig(0)
	cfg.Source = space.FuncSource(func(cell kernel.Cell) space.Terrain {
		if cell.Depth == 5 && cell.Hex.R == 5 && cell.Hex.Q >= 5 && cell.Hex.Q <= 40 && cell.Hex.Q != 24 {
			return air
		}
		return rock
	})
	graph := space.NewChunkGraph(cfg)
	east := space.ChunkKey{Q: 2}
	west := kernel.Cell{Hex: kernel.Hex{Q: space.ChunkSize, R: 5}, Depth: 5}
	if _, ok, err := graph.Route(areaOf(t, graph, west), whole(east), 0); err != nil || ok {
		t.Fatalf("route out of the middle chunk's west area: ok %v, err %v; want none", ok, err)
	}
	inEast := kernel.Cell{Hex: kernel.Hex{Q: 2*space.ChunkSize - 1, R: 5}, Depth: 5}
	route, ok, err := graph.Route(areaOf(t, graph, inEast), whole(east), 0)
	if err != nil || !ok {
		t.Fatalf("route out of the middle chunk's east area: ok %v, err %v", ok, err)
	}
	if len(route.Entries) != len(route.Chunks)-1 {
		t.Fatalf("%d entries for %d chunks", len(route.Entries), len(route.Chunks))
	}
}

func whole(key space.ChunkKey) space.ChunkArea { return space.ChunkArea{Key: key, Area: space.AnyArea} }

func areaOf(tb testing.TB, graph *space.ChunkGraph, c kernel.Cell) space.ChunkArea {
	tb.Helper()
	area, err := graph.AreaOf(c)
	if err != nil {
		tb.Fatal(err)
	}
	return area
}

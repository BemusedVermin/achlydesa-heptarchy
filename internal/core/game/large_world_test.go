package game_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

func startLarge(t *testing.T, seed uint64) (*game.Game, *gameworld.World, game.Config) {
	t.Helper()
	return gametest.New(t, seed, contenttest.Deep)
}

// deepAround renders whether each cell of a block around the places in the generated deep is solid.
func deepAround(t *testing.T, w *gameworld.World) string {
	t.Helper()
	var out []byte
	for depth := 8; depth <= 14; depth++ {
		for row := 80; row < 120; row++ {
			for col := 50; col < 160; col++ {
				terrain, err := w.Space().TerrainAt(api.Cell{Hex: api.Hex{Q: col - row/2, R: row}, Depth: depth})
				if err != nil {
					t.Fatal(err)
				}
				if terrain.Solid {
					out = append(out, '#')
				} else {
					out = append(out, '.')
				}
			}
		}
	}
	return string(out)
}

func TestLargeWorldStartsLazily(t *testing.T) {
	_, w, cfg := startLarge(t, 1)
	world := cfg.Content.World()
	total := world.Cols * world.Rows * (world.MaxDepth + 1) / (space.ChunkSize * space.ChunkSize * space.ChunkSize)
	if loaded := len(w.Space().Loaded()); loaded*20 > total {
		t.Errorf("loaded %d of %d chunks at start", loaded, total)
	}
}

func TestLargeWorldDeepFollowsTheSeed(t *testing.T) {
	_, a, _ := startLarge(t, 1)
	_, b, _ := startLarge(t, 1)
	_, c, _ := startLarge(t, 2)
	if deepAround(t, a) != deepAround(t, b) {
		t.Error("the same seed generated different deeps")
	}
	if deepAround(t, a) == deepAround(t, c) {
		t.Error("different seeds generated the same deep")
	}
}

func TestLargeWorldSurvivesSaveAndLoad(t *testing.T) {
	g, w, cfg := startLarge(t, 1)
	air, err := w.Space().TerrainAt(api.Cell{Hex: api.Hex{Q: 0, R: 0}, Depth: 0})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.Space().Edit(api.Cell{Hex: api.Hex{Q: 60, R: 100}, Depth: 9}, air.ID); err != nil {
		t.Fatal(err)
	}
	want, err := g.Hash()
	if err != nil {
		t.Fatal(err)
	}
	loaded, loadedWorld, _ := gametest.Reload(t, cfg, g)
	got, err := loaded.Hash()
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Error("loaded game hashes differently")
	}
	if !slices.Equal(loadedWorld.Space().Edits(), w.Space().Edits()) || deepAround(t, loadedWorld) != deepAround(t, w) {
		t.Error("loaded world differs")
	}
}

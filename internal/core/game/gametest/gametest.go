package gametest

import (
	"bytes"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/clock"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// New builds a game on the test content, after mutate has edited a fresh bundle (nil leaves it as it
// is). Each configure function may set fields of the config, such as Spawn, before the game starts.
// It returns the game, its world and the config, which Reload and game.Load need.
func New(
	tb testing.TB,
	seed uint64,
	mutate func(*content.Bundle),
	configure ...func(*game.Config),
) (*game.Game, *gameworld.World, game.Config) {
	tb.Helper()
	bundle := contenttest.SampleBundle(tb)
	if mutate != nil {
		mutate(&bundle)
	}
	cfg := game.Config{Seed: seed, Content: contenttest.Registry(tb, bundle)}
	for _, f := range configure {
		f(&cfg)
	}
	return Start(tb, cfg)
}

// Start builds a game from cfg and returns it with its world, keeping any Install the config has.
func Start(tb testing.TB, cfg game.Config) (*game.Game, *gameworld.World, game.Config) {
	tb.Helper()
	var world *gameworld.World
	cfg.Install = capture(cfg.Install, &world)
	g, err := game.New(cfg)
	if err != nil {
		tb.Fatal(err)
	}
	return g, world, cfg
}

// Reload saves g and loads the bytes into a new game with the same config. It returns the new game,
// its world and the load warnings.
func Reload(tb testing.TB, cfg game.Config, g *game.Game) (*game.Game, *gameworld.World, []string) {
	tb.Helper()
	var buf bytes.Buffer
	if err := g.Save(&buf); err != nil {
		tb.Fatal(err)
	}
	var world *gameworld.World
	cfg.Install = capture(cfg.Install, &world)
	loaded, warnings, err := game.Load(cfg, &buf)
	if err != nil {
		tb.Fatal(err)
	}
	return loaded, world, warnings
}

func capture(
	next func(*gameworld.World, *clock.Clock) error,
	world **gameworld.World,
) func(*gameworld.World, *clock.Clock) error {
	return func(w *gameworld.World, c *clock.Clock) error {
		*world = w
		if next != nil {
			return next(w, c)
		}
		return nil
	}
}

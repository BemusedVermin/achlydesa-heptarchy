package agents_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
)

func playPhases(tb testing.TB, g *game.Game, phases int) {
	tb.Helper()
	for range phases {
		if _, err := g.Apply(api.Wait{Source: g.Current(), Until: api.WaitPhase}); err != nil {
			tb.Fatal(err)
		}
	}
}

func hashOf(tb testing.TB, g *game.Game) string {
	tb.Helper()
	hash, err := g.Hash()
	if err != nil {
		tb.Fatal(err)
	}
	return string(hash[:])
}

func TestTheSameSeedGivesTheSameWorldWithOrWithoutASaveInTheMiddle(t *testing.T) {
	const near, far, phases = 20, 80, 6
	straight, _ := crowdGame(t, 3, near, far)
	playPhases(t, straight, phases)
	again, _ := crowdGame(t, 3, near, far)
	playPhases(t, again, phases)
	saved, cfg := crowdGame(t, 3, near, far)
	playPhases(t, saved, phases/2)
	reloaded, _, _ := gametest.Reload(t, cfg, saved)
	playPhases(t, reloaded, phases-phases/2)
	want := hashOf(t, straight)
	if got := hashOf(t, again); got != want {
		t.Error("the same seed gave a different world")
	}
	if got := hashOf(t, reloaded); got != want {
		t.Error("a save in the middle gave a different world")
	}
	other, _ := crowdGame(t, 4, near, far)
	playPhases(t, other, phases)
	if hashOf(t, other) == want {
		t.Error("a different seed gave the same world")
	}
}

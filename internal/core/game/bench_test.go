package game_test

import (
	"strings"
	"testing"

	heptarchy "github.com/BemusedVermin/achlydesa-heptarchy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/harness"
)

// benchSeed is the seed every benchmark plays, so runs on one machine compare.
const benchSeed = 1

// production loads the embedded production content: the benchmarks measure the game players get.
func production(b *testing.B) *content.Registry {
	b.Helper()
	reg, err := heptarchy.LoadContent("")
	if err != nil {
		b.Fatal(err)
	}
	return reg
}

func start(b *testing.B, reg *content.Registry) *game.Game {
	b.Helper()
	g, err := game.New(game.Config{Seed: benchSeed, Content: reg})
	if err != nil {
		b.Fatal(err)
	}
	return g
}

// warm starts a game and plays the random policy until ready holds or the steps run out.
func warm(
	b *testing.B,
	reg *content.Registry,
	steps int,
	ready func(api.View) bool,
) (*game.Game, *harness.RandomPolicy) {
	b.Helper()
	g, policy := start(b, reg), harness.NewRandomPolicy(benchSeed)
	for range steps {
		view, err := g.View()
		if err != nil {
			b.Fatal(err)
		}
		if ready(view) {
			break
		}
		if _, ok, err := harness.Step(g, policy); err != nil || !ok {
			b.Fatalf("warm-up stopped: ok %v, err %v", ok, err)
		}
	}
	return g, policy
}

// step plays one step of the policy, and starts over from a warmed game, untimed, when the policy has
// nothing left to do.
func step(b *testing.B, g **game.Game, policy harness.Policy, again func() *game.Game) {
	b.Helper()
	_, ok, err := harness.Step(*g, policy)
	if err != nil {
		b.Fatal(err)
	}
	if !ok {
		b.StopTimer()
		*g = again()
		b.StartTimer()
	}
}

func BenchmarkNewGame(b *testing.B) {
	reg := production(b)
	for b.Loop() {
		start(b, reg)
	}
}

func BenchmarkStep(b *testing.B) {
	reg := production(b)
	for _, bench := range []struct {
		name  string
		steps int
		ready func(api.View) bool
	}{
		{"explore", 10, func(api.View) bool { return false }},
		{"combat", 400, func(view api.View) bool { return view.Party != nil && view.Party.Alert }},
	} {
		b.Run(bench.name, func(b *testing.B) {
			g, policy := warm(b, reg, bench.steps, bench.ready)
			for b.Loop() {
				step(b, &g, policy, func() *game.Game {
					again, _ := warm(b, reg, bench.steps, bench.ready)
					return again
				})
			}
		})
	}
}

// eastward steps east when it can, and otherwise takes the first step offered, so the party walks
// over chunk boundaries.
type eastward struct{}

func (eastward) Choose(view api.View) (api.Option, bool) {
	var first api.Option
	found := false
	for _, o := range view.Options {
		if !o.Enabled || !strings.HasPrefix(o.ID, api.OptionStepPrefix) {
			continue
		}
		if o.ID == api.StepOption("e") {
			return o, true
		}
		if !found {
			first, found = o, true
		}
	}
	if found {
		return first, true
	}
	for _, o := range view.Options {
		if o.ID == api.OptionWaitEvent {
			return o, true
		}
	}
	return api.Option{}, false
}

func BenchmarkExplore(b *testing.B) {
	reg := production(b)
	g := start(b, reg)
	for b.Loop() {
		for range 24 {
			step(b, &g, eastward{}, func() *game.Game { return start(b, reg) })
		}
	}
}

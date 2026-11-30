package harness_test

import (
	"io"
	"sync"
	"testing"

	heptarchy "github.com/BemusedVermin/achlydesa-heptarchy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/harness"
)

// benchSteps is how many steps each benchmarked game plays.
const benchSteps = 20

// production loads the embedded production content: the benchmarks measure the game players get.
func production(b *testing.B) *content.Registry {
	b.Helper()
	reg, err := heptarchy.LoadContent("")
	if err != nil {
		b.Fatal(err)
	}
	return reg
}

func BenchmarkHarnessGame(b *testing.B) {
	reg := production(b)
	for b.Loop() {
		if err := harness.Run(
			harness.RunConfig{Seeds: 1, SeedStart: 1, Steps: benchSteps, Content: reg},
			io.Discard,
		); err != nil {
			b.Fatal(err)
		}
	}
}

// BenchmarkHarnessRun plays four games side by side, each on its own seed and goroutine.
func BenchmarkHarnessRun(b *testing.B) {
	reg := production(b)
	for b.Loop() {
		var wg sync.WaitGroup
		errs := make([]error, 4)
		for i := range errs {
			wg.Go(func() {
				errs[i] = harness.Run(harness.RunConfig{
					Seeds: 1, SeedStart: uint64(i + 1), Steps: benchSteps, Content: reg,
				}, io.Discard)
			})
		}
		wg.Wait()
		for _, err := range errs {
			if err != nil {
				b.Fatal(err)
			}
		}
	}
}

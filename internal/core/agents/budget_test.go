package agents_test

import (
	"os"
	"testing"
	"time"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
)

// phaseBudget is what one phase of 1,000 minds may take on the CI runner.
const phaseBudget = 2500 * time.Millisecond

const budgetEnv = "HEPTARCHY_BUDGET"

// TestAThousandMindsStepWithinTheBudget judges the fastest of several phases, so a busy machine is less likely to fail it. Other packages' tests running at once slow it past the budget, so it runs only when asked.
func TestAThousandMindsStepWithinTheBudget(t *testing.T) {
	if os.Getenv(budgetEnv) == "" {
		t.Skipf("a timing test: set %s=1 and run it alone", budgetEnv)
	}
	fastest := time.Duration(1<<63 - 1)
	for range 3 {
		fastest = min(fastest, time.Duration(testing.Benchmark(BenchmarkPhaseWithFarAgents).NsPerOp()))
	}
	if fastest > phaseBudget {
		t.Errorf("a phase of %d minds took %v at best, budget %v", crowdNear+crowdFar, fastest, phaseBudget)
	}
}

// BenchmarkPopulatedWorldPhase plays phases of the real content's world, populated at its start.
func BenchmarkPopulatedWorldPhase(b *testing.B) {
	g, _, _ := gametest.Start(b, game.Config{Seed: 1, Content: contenttest.Full(b)})
	for b.Loop() {
		if _, err := g.Apply(api.Wait{Source: g.Current(), Until: api.WaitPhase}); err != nil {
			b.Fatal(err)
		}
	}
}

package content_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
)

// TestTheProductionContentLoads is the one test that reads content/data. It checks only that the
// content loads and passes every check a new game makes, so tuning it never breaks a test.
func TestTheProductionContentLoads(t *testing.T) {
	reg, err := content.Load("../../content/data")
	if err != nil {
		t.Fatal(err)
	}
	if err := game.Validate(reg); err != nil {
		t.Fatal(err)
	}
}

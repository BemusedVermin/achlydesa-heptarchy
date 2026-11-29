package content_test

import (
	"testing"

	heptarchy "github.com/BemusedVermin/achlydesa-heptarchy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
)

// TestTheProductionContentLoads checks that the embedded production content loads and passes every
// check a new game makes, so tuning it never breaks a test.
func TestTheProductionContentLoads(t *testing.T) {
	reg, err := heptarchy.LoadContent("")
	if err != nil {
		t.Fatal(err)
	}
	if err := game.Validate(reg); err != nil {
		t.Fatal(err)
	}
}

// TestTheEmbeddedContentMatchesTheFolder fails when the embed leaves out a file the folder load
// reads, or the two loads differ.
func TestTheEmbeddedContentMatchesTheFolder(t *testing.T) {
	embedded, err := heptarchy.LoadContent("")
	if err != nil {
		t.Fatal(err)
	}
	folder, err := content.Load("../../content/data")
	if err != nil {
		t.Fatal(err)
	}
	if embedded.Hash() != folder.Hash() {
		t.Errorf("embedded content hash %s, folder %s", embedded.Hash(), folder.Hash())
	}
}

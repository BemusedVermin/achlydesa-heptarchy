package inventory_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
)

func TestAContainerAtItsCapacityTakesNothingMore(t *testing.T) {
	const capacity = 4
	_, w, _ := gametest.New(t, 1, func(b *content.Bundle) {
		cistern := b.Templates[cisternTemplate]
		cistern.Capacity = capacity
		b.Templates[cisternTemplate] = cistern
	})
	well := spawnAt(t, w, wellTemplate, api.Cell{})
	cistern := spawnAt(t, w, cisternTemplate, api.Cell{Hex: api.Hex{Q: 1}})
	if !inventory.HasRoom(w, cistern) {
		t.Fatal("an empty cistern has no room")
	}
	if !inventory.Move(w, well, cistern, water, capacity) {
		t.Fatal("filling the cistern to capacity was refused")
	}
	if inventory.HasRoom(w, cistern) {
		t.Error("a full cistern reports room")
	}
	if got := inventory.CheckTransfer(w, well, cistern, cistern, water, 1); got != inventory.Full {
		t.Errorf("put into a full cistern = %v, want Full", got)
	}
	if got := inventory.Count(w, cistern, water, 0); got != capacity {
		t.Errorf("cistern holds %d, want %d", got, capacity)
	}
}

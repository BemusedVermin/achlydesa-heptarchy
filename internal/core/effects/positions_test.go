package effects_test

import (
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// cellOf is where the entity stands, or the zero cell when it stands nowhere.
func cellOf(w *gameworld.World, e ecs.Entity) api.Cell {
	at, _ := w.Position(e)
	return at
}

// placeAt puts the entity at a cell.
func placeAt(tb testing.TB, w *gameworld.World, e ecs.Entity, at api.Cell) {
	tb.Helper()
	if err := w.Place(e, at); err != nil {
		tb.Fatal(err)
	}
}

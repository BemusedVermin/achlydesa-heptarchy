package anatomy

import (
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// Hostile reports whether two bodies are enemies: either one's faction lists the other's. A body
// with no allegiance is nobody's enemy.
func Hostile(w *gameworld.World, a, b ecs.Entity) bool {
	if !w.Alive(a) || !w.Alive(b) {
		return false
	}
	factionA, okA := w.Faction(a)
	factionB, okB := w.Faction(b)
	if !okA || !okB {
		return false
	}
	return lists(w, factionA, factionB) || lists(w, factionB, factionA)
}

func lists(w *gameworld.World, faction, other api.ContentID) bool {
	def, ok := w.Content.Faction(faction)
	return ok && slices.Contains(def.HostileTo, other)
}

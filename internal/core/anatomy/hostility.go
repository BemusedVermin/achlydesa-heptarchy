package anatomy

import (
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// Hostile reports whether two bodies are enemies: either one's faction lists the other's. A body
// with no allegiance is nobody's enemy.
func Hostile(w *gameworld.World, a, b ecs.Entity) bool {
	allegiances := ecs.NewMap[comp.Allegiance](w.ECS)
	if !w.Alive(a) || !w.Alive(b) || !allegiances.Has(a) || !allegiances.Has(b) {
		return false
	}
	factionA, factionB := allegiances.Get(a).Faction, allegiances.Get(b).Faction
	return lists(w, factionA, factionB) || lists(w, factionB, factionA)
}

func lists(w *gameworld.World, faction, other api.ContentID) bool {
	def, ok := w.Content.Faction(faction)
	return ok && slices.Contains(def.HostileTo, other)
}

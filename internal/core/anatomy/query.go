package anatomy

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// Parts lists the parts attached to the body, sorted by UID. A severed part is not listed.
func Parts(w *gameworld.World, body ecs.Entity) []ecs.Entity {
	if !w.Alive(body) {
		return nil
	}
	return w.Sources(body, w.Lib().PartOf)
}

// Functioning reports whether the part is attached to a living body and has integrity left.
func Functioning(w *gameworld.World, part ecs.Entity) bool {
	if !w.Alive(part) {
		return false
	}
	parts := ecs.NewMap[comp.Part](w.ECS)
	if !parts.Has(part) {
		return false
	}
	_, attached := w.Target(part, w.Lib().PartOf)
	return attached && parts.Get(part).Integrity > 0
}

// Grants totals the values of the body's functioning parts' grants of one kind.
func Grants(w *gameworld.World, body ecs.Entity, kind string) int { return GrantTotals(w, body)[kind] }

// GrantTotals totals the values of the body's functioning parts' grants, by kind.
func GrantTotals(w *gameworld.World, body ecs.Entity) map[string]int {
	schema := w.Store().Schema()
	totals := map[string]int{}
	for _, part := range Parts(w, body) {
		if !Functioning(w, part) {
			continue
		}
		for _, grant := range w.Grants(part) {
			totals[schema.Name(grant.Key)] += grant.Count
		}
	}
	return totals
}

// Members lists the members of a party, sorted by UID. Party order is in comp.Party.Order.
func Members(w *gameworld.World, party ecs.Entity) []ecs.Entity {
	if !w.Alive(party) {
		return nil
	}
	return w.Sources(party, w.Lib().MemberOf)
}

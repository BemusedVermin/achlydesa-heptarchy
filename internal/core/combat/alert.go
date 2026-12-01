package combat

import (
	"fmt"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

const alertSystem = "combat.alert"

// livingMembers lists the members of a party that are neither dead nor downed, by UID.
func livingMembers(w *gameworld.World, party ecs.Entity) []ecs.Entity {
	return slices.DeleteFunc(anatomy.Members(w, party), func(e ecs.Entity) bool { return anatomy.OutOfFight(w, e) })
}

// hostileCandidates lists every standing body with a position and a faction, by UID.
func hostileCandidates(w *gameworld.World) []ecs.Entity {
	var out []ecs.Entity
	for _, uid := range w.Space().Placed() {
		if e, ok := w.ByUID(uid); ok && hasFaction(w, e) && !anatomy.OutOfFight(w, e) {
			out = append(out, e)
		}
	}
	return out
}

// hasFaction reports whether the body fights for a side.
func hasFaction(w *gameworld.World, body ecs.Entity) bool {
	_, ok := w.Faction(body)
	return ok
}

// firstHostileSeen finds the hostile body with the lowest UID that any living member can see.
func firstHostileSeen(w *gameworld.World, party ecs.Entity) (ecs.Entity, bool, error) {
	m := w.Space()
	id := w.Content.Combat().Sight
	sight, err := m.Sight(id)
	if err != nil {
		return ecs.Entity{}, false, fmt.Errorf("combat: sight: %w", err)
	}
	var first ecs.Entity
	for _, member := range livingMembers(w, party) {
		from, placed := w.Position(member)
		if !placed || !m.IsLoaded(space.KeyOf(from)) {
			continue
		}
		for uid := range m.Within(from, sight.Radius, sight.Depth) {
			other, ok := w.ByUID(uid)
			if !ok || !hasFaction(w, other) || !anatomy.Hostile(w, member, other) || anatomy.OutOfFight(w, other) {
				continue
			}
			at, _ := m.Position(uid)
			visible, err := m.Sees(from, at, id)
			if err != nil {
				return ecs.Entity{}, false, fmt.Errorf("combat: sight: %w", err)
			}
			if !visible {
				continue
			}
			if first.IsZero() || w.UIDOf(other) < w.UIDOf(first) {
				first = other
			}
			// Candidates are in UID order: nothing later can beat this one.
			break
		}
	}
	return first, !first.IsZero(), nil
}

// alert raises the controlled party's alert while a hostile is in sight, and ends it once the
// calm spell has passed.
func alert(w *gameworld.World) error {
	party, ok := anatomy.ControlledParty(w)
	if !ok {
		return nil
	}
	calms := ecs.NewMap[comp.Calm](w.ECS)
	if !calms.Has(party) {
		calms.Add(party, &comp.Calm{})
	}
	// Fetch after Add: adding a component moves the entity, which leaves earlier pointers stale.
	state := ecs.NewMap[comp.Party](w.ECS).Get(party)
	calm := calms.Get(party)
	hostile, seen, err := firstHostileSeen(w, party)
	if err != nil {
		return err
	}
	switch {
	case seen:
		calm.Since = w.Now()
		if !state.Alert {
			state.Alert = true
			w.Bus.Publish(api.AlertStarted{
				Party: w.UIDOf(party), Hostile: w.UIDOf(hostile), Name: nameOf(w, hostile), Tick: w.Now(),
			})
		}
	case state.Alert && w.Now()-calm.Since >= w.Content.Combat().CalmTicks:
		state.Alert = false
		w.Bus.Publish(api.AlertEnded{Party: w.UIDOf(party), Tick: w.Now()})
	}
	return nil
}

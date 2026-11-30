package explore

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
)

// SetRestPlace records where the party wakes after a wipe.
func SetRestPlace(w *gameworld.World, party ecs.Entity, at api.Cell) {
	gameworld.Put(w, party, comp.RestPlace{At: at})
}

// CanWake reports whether the controlled party has a rest place and a downed member to get up. A
// party of the dead only has nothing to wake.
func CanWake(w *gameworld.World) bool {
	party, ok := anatomy.ControlledParty(w)
	if !ok || !ecs.NewMap[comp.RestPlace](w.ECS).Has(party) {
		return false
	}
	downed := ecs.NewMap[comp.Downed](w.ECS)
	return slices.ContainsFunc(membersOf(w, party), downed.Has)
}

// Wake gets the controlled party's downed members up at its rest place: their parts mended to full
// integrity and back on the timeline under their template's controller. Every member who is not
// dead is set down around the rest cell; the dead stay where they fell. The caller advances
// time first, so the members decide from the time they wake. It does nothing unless [CanWake].
func Wake(w *gameworld.World) error {
	if !CanWake(w) {
		return nil
	}
	party, _ := anatomy.ControlledParty(w)
	place := *ecs.NewMap[comp.RestPlace](w.ECS).Get(party)
	m := w.Space()
	if !m.HasCells() {
		return errors.New("explore: wake: the world has no cells")
	}
	dead := ecs.NewMap[comp.Dead](w.ECS)
	downed := ecs.NewMap[comp.Downed](w.ECS)
	identities := ecs.NewMap[comp.Identity](w.ECS)
	parts := ecs.NewMap[comp.Part](w.ECS)
	actors := ecs.NewMap[comp.Actor](w.ECS)
	taken := map[api.Cell]bool{}
	for _, uid := range m.Placed() {
		if e, ok := w.ByUID(uid); ok && actors.Has(e) {
			at, _ := m.Position(uid)
			taken[at] = true
		}
	}
	var woke []ecs.Entity
	for _, member := range membersOf(w, party) {
		if dead.Has(member) {
			continue
		}
		at, err := nearestFree(m, place.At, partyMove(w), taken)
		if err != nil {
			return fmt.Errorf("explore: wake: %w", err)
		}
		taken[at] = true
		if err := w.Place(member, at); err != nil {
			return fmt.Errorf("explore: wake: %w", err)
		}
		gameworld.Put(w, member, comp.Trail{Last: at})
		if !downed.Has(member) {
			continue
		}
		for _, part := range anatomy.Parts(w, member) {
			parts.Get(part).Integrity = parts.Get(part).MaxIntegrity
		}
		downed.Remove(member)
		template, ok := w.Content.Template(identities.Get(member).Template)
		if !ok || template.Actor == nil {
			return fmt.Errorf("explore: wake: member %d has no controller in its template", w.UIDOf(member))
		}
		actors.Add(member, &comp.Actor{Controller: template.Actor.Controller})
		woke = append(woke, member)
	}
	leadFromStanding(w, party)
	applyControllers(w, party)
	for _, member := range woke {
		timeline.Reschedule(w, member)
	}
	if err := markSeenByParty(w, party); err != nil {
		return err
	}
	unloadFar(w)
	w.Bus.Publish(api.PartyWoke{Party: w.UIDOf(party), At: place.At, Tick: w.Now()})
	return nil
}

// leadFromStanding makes the first member in party order who is not dead the leader, when the
// leader is dead, so that the party wakes with somebody deciding for it.
func leadFromStanding(w *gameworld.World, party ecs.Entity) {
	state := ecs.NewMap[comp.Party](w.ECS).Get(party)
	dead := ecs.NewMap[comp.Dead](w.ECS)
	if leader, ok := w.ByUID(state.Leader); ok && !dead.Has(leader) {
		return
	}
	for _, uid := range state.Order {
		if next, ok := w.ByUID(uid); ok && !dead.Has(next) {
			anatomy.SetLeader(w, party, uid)
			return
		}
	}
}

func markSeenByParty(w *gameworld.World, party ecs.Entity) error {
	sight, err := partySight(w, party)
	if err != nil {
		return err
	}
	markSeen(w, party, slices.Collect(maps.Keys(sight)))
	return nil
}

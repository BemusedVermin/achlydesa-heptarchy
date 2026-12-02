package anatomy

import (
	"fmt"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// ControlledParty returns the party the player commands.
func ControlledParty(w *gameworld.World) (ecs.Entity, bool) {
	query := ecs.NewFilter1[comp.Controlled](w.ECS).Query()
	for query.Next() {
		party := query.Entity()
		query.Close()
		return party, true
	}
	return ecs.Entity{}, false
}

// PartyOf returns the party a body is a member of.
func PartyOf(w *gameworld.World, body ecs.Entity) (ecs.Entity, bool) {
	if !w.Alive(body) {
		return ecs.Entity{}, false
	}
	return w.Target(body, w.Lib().MemberOf)
}

// InControlledParty reports whether e is the controlled party or one of its members.
func InControlledParty(w *gameworld.World, e ecs.Entity) bool {
	if !w.Alive(e) {
		return false
	}
	if ecs.NewMap[comp.Controlled](w.ECS).Has(e) {
		return true
	}
	party, ok := PartyOf(w, e)
	return ok && ecs.NewMap[comp.Controlled](w.ECS).Has(party)
}

// OutOfFight reports whether a body is dead or downed, and so cannot act or lead.
func OutOfFight(w *gameworld.World, body ecs.Entity) bool {
	return ecs.NewMap[comp.Dead](w.ECS).Has(body) || ecs.NewMap[comp.Downed](w.ECS).Has(body)
}

// SetLeader makes the member with the UID the party's leader: it moves to the front of the party
// order, and api.LeaderChanged is published. The caller checks that the member may lead.
func SetLeader(w *gameworld.World, party ecs.Entity, leader api.UID) {
	state := ecs.NewMap[comp.Party](w.ECS).Get(party)
	order := append([]api.UID{leader}, slices.DeleteFunc(slices.Clone(state.Order), func(uid api.UID) bool {
		return uid == leader
	})...)
	state.Order, state.Leader = order, leader
	w.Bus.Publish(api.LeaderChanged{Party: w.UIDOf(party), Leader: leader, Name: nameOf(w, leader)})
}

// nameOf renders the name of the body with the UID from its template.
func nameOf(w *gameworld.World, uid api.UID) string {
	e, _ := w.ByUID(uid)
	return w.Content.Render(w.Content.TemplateName(w.TemplateOf(e)))
}

// Join makes the body the last member of the party.
func Join(w *gameworld.World, party, member ecs.Entity) error {
	if err := w.Relate(member, w.Lib().MemberOf, party); err != nil {
		return fmt.Errorf("anatomy: join: %w", err)
	}
	state := ecs.NewMap[comp.Party](w.ECS).Get(party)
	state.Order = append(state.Order, w.UIDOf(member))
	if ecs.NewMap[comp.Controlled](w.ECS).Has(party) {
		w.SetNeverForgets(member, true)
	}
	return nil
}

// Leave takes the member out of the party. It reports false for a body that is not a member or is
// the party's leader, which cannot leave.
func Leave(w *gameworld.World, member ecs.Entity) bool {
	party, ok := PartyOf(w, member)
	if !ok {
		return false
	}
	state := ecs.NewMap[comp.Party](w.ECS).Get(party)
	uid := w.UIDOf(member)
	if state.Leader == uid {
		return false
	}
	state.Order = slices.DeleteFunc(state.Order, func(other api.UID) bool { return other == uid })
	w.Unrelate(member, w.Lib().MemberOf)
	w.SetNeverForgets(member, false)
	return true
}

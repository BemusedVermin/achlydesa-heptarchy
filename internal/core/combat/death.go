package combat

import (
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
)

// actorGoneReason is the text ID of why an out-of-fight body's pending actions are canceled.
const actorGoneReason api.ContentID = "text.combat.actor_gone"

// onPartDamaged and onPartSevered check the body the part belongs to (or belonged to).
func onPartDamaged(w *gameworld.World, ev api.PartDamaged) { checkBody(w, ev.Body) }
func onPartSevered(w *gameworld.World, ev api.PartSevered) { checkBody(w, ev.Body) }

func planHasVital(w *gameworld.World, body ecs.Entity) bool {
	bodies := ecs.NewMap[comp.Body](w.ECS)
	if !bodies.Has(body) || bodies.Get(body).Plan == "" {
		return false
	}
	plan, ok := w.Content.Body(bodies.Get(body).Plan)
	if !ok {
		return false
	}
	for _, entry := range plan.Parts {
		if def, ok := w.Content.Part(entry.Part); ok && def.Vital {
			return true
		}
	}
	return false
}

// shouldBeOut applies the death rule: a body with vital parts is out when none is left, and one with
// none is out when it has no parts left at all.
func shouldBeOut(w *gameworld.World, body ecs.Entity) bool {
	parts := ecs.NewMap[comp.Part](w.ECS)
	attached := anatomy.Parts(w, body)
	hadVital := planHasVital(w, body)
	for _, part := range attached {
		if parts.Get(part).Vital {
			hadVital = true
		}
	}
	if !hadVital {
		return len(attached) == 0
	}
	for _, part := range attached {
		if parts.Get(part).Vital && anatomy.Functioning(w, part) {
			return false
		}
	}
	return true
}

func checkBody(w *gameworld.World, uid api.UID) {
	body, ok := w.ByUID(uid)
	if !ok || !ecs.NewMap[comp.Body](w.ECS).Has(body) || anatomy.OutOfFight(w, body) || !shouldBeOut(w, body) {
		return
	}
	leaveTimeline(w, body)
	if ecs.NewMap[comp.Protected](w.ECS).Has(body) {
		ecs.NewMap[comp.Downed](w.ECS).Add(body, &comp.Downed{})
		w.Bus.Publish(api.BodyDowned{Body: uid, Name: nameOf(w, body), Tick: w.Now()})
	} else {
		ecs.NewMap[comp.Dead](w.ECS).Add(body, &comp.Dead{Tick: w.Now()})
		makeCorpse(w, body)
		w.Bus.Publish(api.BodyDied{Body: uid, Name: nameOf(w, body), Tick: w.Now()})
	}
	handOverLead(w, body)
	checkPartyWiped(w, body)
}

// handOverLead gives the lead to the first member in party order still standing when the leader
// is out of the fight, so that somebody is always deciding for the party in follow mode.
func handOverLead(w *gameworld.World, body ecs.Entity) {
	party, ok := anatomy.PartyOf(w, body)
	if !ok {
		return
	}
	state := ecs.NewMap[comp.Party](w.ECS).Get(party)
	if state.Leader != w.UIDOf(body) {
		return
	}
	for _, uid := range state.Order {
		if next, ok := w.ByUID(uid); ok && !anatomy.OutOfFight(w, next) {
			anatomy.SetLeader(w, party, uid)
			return
		}
	}
}

// leaveTimeline cancels the body's pending actions and takes it off the timeline.
func leaveTimeline(w *gameworld.World, body ecs.Entity) {
	for _, pending := range timeline.PendingOf(w, w.UIDOf(body)) {
		timeline.Cancel(w, pending, actorGoneReason)
	}
	actors := ecs.NewMap[comp.Actor](w.ECS)
	if actors.Has(body) {
		actors.Remove(body)
	}
}

func makeCorpse(w *gameworld.World, body ecs.Entity) {
	cfg := w.Content.Combat()
	if err := w.SetAppearance(body, gameworld.Appearance{Glyph: cfg.CorpseGlyph, Color: cfg.CorpseColor}); err != nil {
		w.Bus.Fail(fmt.Errorf("combat: corpse: %w", err))
	}
}

// checkPartyWiped publishes PartyWiped when the body belonged to the controlled party and every
// member of it is now dead or downed.
func checkPartyWiped(w *gameworld.World, body ecs.Entity) {
	party, ok := anatomy.PartyOf(w, body)
	if !ok {
		return
	}
	if !ecs.NewMap[comp.Controlled](w.ECS).Has(party) || len(livingMembers(w, party)) > 0 {
		return
	}
	w.Bus.Publish(api.PartyWiped{Party: w.UIDOf(party), Tick: w.Now()})
}

// PartyWiped reports whether the controlled party has members and all of them are dead or downed.
func PartyWiped(w *gameworld.World) bool {
	party, ok := anatomy.ControlledParty(w)
	return ok && len(anatomy.Members(w, party)) > 0 && len(livingMembers(w, party)) == 0
}

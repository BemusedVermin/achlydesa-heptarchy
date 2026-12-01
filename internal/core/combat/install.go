package combat

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"
)

const expireSystem = "combat.expire_statuses"

// Install registers the combat events, the primitives and the system that expires statuses. It
// needs effects installed first.
func Install(w *gameworld.World) error {
	for _, register := range []func(*api.Codec) error{
		api.RegisterEvent[api.PartDamaged],
		api.RegisterEvent[api.PartSevered],
		api.RegisterEvent[api.PartAttached],
		api.RegisterEvent[api.StatusAdded],
	} {
		if err := register(w.Codec); err != nil {
			return err
		}
	}
	if err := actions.RegisterEmitter(w, api.PartDamagedKind, emitPartDamaged); err != nil {
		return err
	}
	if err := actions.RegisterExtra(w, "sever", severExtra); err != nil {
		return err
	}
	for _, p := range primitives() {
		if err := actions.RegisterPrimitive(w, p); err != nil {
			return err
		}
	}
	if err := installSides(w); err != nil {
		return err
	}
	return w.Systems.Register(gameworld.System{Name: expireSystem, Cadence: timeline.EachStep, Run: expireStatuses})
}

func primitives() []actions.Primitive {
	parts := map[string]rules.Kind{"parts": rules.KindChannels}
	return []actions.Primitive{
		{Name: "sever", Params: []string{"parts"}, Optional: []string{"when"}, Kinds: parts, Apply: applySever},
		{
			Name: "add_status", Params: []string{"bodies", "status", "ticks"},
			Kinds:         map[string]rules.Kind{"bodies": rules.KindEntities, "status": rules.KindText},
			VerifyContent: verifyKnownIDs, Apply: applyAddStatus,
		},
		{
			Name: "attach_part", Params: []string{"from"}, Optional: []string{"item", "to"},
			Kinds: map[string]rules.Kind{
				"from": rules.KindText, "item": rules.KindText, "to": rules.KindText,
			},
			Verify: verifyAttach, VerifyContent: verifyAttachContent, Apply: applyAttach, Check: checkAttach,
		},
		{Name: "raise_max_integrity", Params: []string{"parts", "amount"}, Kinds: parts, Apply: applyRaiseMaxIntegrity},
		{
			Name: "reveal", Params: []string{"claim", "value", "origin"}, Optional: []string{"parts"},
			Kinds: map[string]rules.Kind{
				"claim": rules.KindText, "value": rules.KindText, "origin": rules.KindText,
				"parts": rules.KindChannels,
			},
			VerifyContent: verifyKnownIDs, Apply: applyReveal,
		},
		{
			Name: "consume", Optional: []string{"item", "choice"},
			Kinds:         map[string]rules.Kind{"item": rules.KindText, "choice": rules.KindText},
			Verify:        verifyConsume,
			VerifyContent: verifyKnownIDs, Apply: applyConsume, Check: checkConsume,
		},
		{Name: "act_alone", Apply: applyActAlone},
		{Name: "remove_corpse", Apply: applyRemoveCorpse},
		{
			Name: "spawn_from_part", Params: []string{"faction", "controller"},
			Kinds:         map[string]rules.Kind{"faction": rules.KindText, "controller": rules.KindText},
			VerifyContent: verifyKnownIDs, Apply: applySpawnFromPart,
		},
	}
}

func installSides(w *gameworld.World) error {
	for _, register := range []func(*api.Codec) error{
		api.RegisterEvent[api.AlertStarted],
		api.RegisterEvent[api.AlertEnded],
		api.RegisterEvent[api.BodyDied],
		api.RegisterEvent[api.BodyDowned],
		api.RegisterEvent[api.PartyWiped],
	} {
		if err := register(w.Codec); err != nil {
			return err
		}
	}
	if err := timeline.RegisterController(w, stillController, stiller{}); err != nil {
		return err
	}
	if err := timeline.RegisterController(w, huntController, hunter{}); err != nil {
		return err
	}
	if err := RegisterChooser(w, scoreChooser, ScoreChooser{}); err != nil {
		return err
	}
	if err := w.Views.Register(gameworld.ViewBuilder{Name: bodiesView, Build: buildBodies}); err != nil {
		return err
	}
	actions.SetHostile(w, anatomy.Hostile)
	timeline.SetHalt(w, PartyWiped)
	kernel.Subscribe(w.Bus, "combat.death", onPartDamaged)
	kernel.Subscribe(w.Bus, "combat.death_severed", onPartSevered)
	return w.Systems.Register(gameworld.System{Name: alertSystem, Cadence: timeline.EachStep, Run: alert})
}

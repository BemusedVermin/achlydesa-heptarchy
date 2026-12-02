package gameworld

import (
	"math"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/observe"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

// observeSource lets observe read the world as it is at each call, so a content reload reaches it.
type observeSource struct{ w *World }

func (s observeSource) Now() int64 { return s.w.Now() }

func (s observeSource) Space() *space.Space { return s.w.space }

func (s observeSource) Store() *store.Store { return s.w.Store() }

func (s observeSource) Cap() int {
	if s.w.Content == nil {
		return math.MaxInt
	}
	return s.w.Content.Knowledge().Cap
}

func (s observeSource) Sight() registry.SightID {
	if s.w.Content == nil {
		return ""
	}
	return s.w.Content.Agents().Sight
}

func (s observeSource) NeverForgets() registry.TagID {
	if s.w.Content == nil {
		return 0
	}
	id, _ := s.w.Content.Schema().TagID(s.w.Content.Knowledge().NeverForgets)
	return id
}

// Observe returns the world's beliefs, memory of cells and percepts.
func (w *World) Observe() *observe.Observe { return w.observe }

// SetNeverForgets exempts the entity from the knowledge cap, or ends the exemption.
func (w *World) SetNeverForgets(e ecs.Entity, exempt bool) {
	tag := observeSource{w}.NeverForgets()
	if tag == 0 || !w.Alive(e) {
		return
	}
	if exempt {
		w.Store().Tag(w.UIDOf(e), tag, 0)
	} else {
		w.Store().Untag(w.UIDOf(e), tag)
	}
}

// Learn records f for the knower, stamped with the current tick, and publishes [api.FactLearned]
// for a fact it keeps and did not already hold, and [api.FactNoticed] for a fact an exempt knower
// keeps, even one it already held.
func (w *World) Learn(knower ecs.Entity, f api.Fact) {
	if known := ecs.NewMap[comp.Knower](w.ECS); !known.Has(knower) {
		known.Add(knower, &comp.Knower{})
	}
	result := w.observe.Learn(w.UIDOf(knower), f)
	if !result.Kept {
		return
	}
	f.Tick = w.Now()
	if result.Changed {
		w.Bus.Publish(api.FactLearned{Knower: w.UIDOf(knower), Fact: f})
	}
	if result.Exempt {
		noticed := api.FactNoticed{Fact: f}
		if w.Content != nil {
			noticed.Shown = w.Content.RenderValue(f.Claim, f.Value)
		}
		w.Bus.Publish(noticed)
	}
}

// Forget drops the knower's fact with the key (subject, claim, origin), and reports whether it held one.
func (w *World) Forget(knower ecs.Entity, subject api.UID, claim, origin api.ContentID) bool {
	return w.observe.Forget(w.UIDOf(knower), subject, claim, origin)
}

// Best is the knower's best fact about the subject's claim; see [observe.Observe.Best].
func (w *World) Best(knower ecs.Entity, subject api.UID, claim api.ContentID) (api.Fact, bool) {
	return w.observe.Best(w.UIDOf(knower), subject, claim)
}

// Facts is a copy of every fact the knower holds, in key order.
func (w *World) Facts(knower ecs.Entity) []api.Fact { return w.observe.Facts(w.UIDOf(knower)) }

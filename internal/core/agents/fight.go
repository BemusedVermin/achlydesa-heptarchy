package agents

import (
	"fmt"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/knowledge"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

const (
	// EngagePicker is the target picker that hands the body to the fighting controller.
	EngagePicker = "engage"
	// FightController is the name combat registers its hunting controller under.
	FightController = "hunt"
	rethinkSystem   = "agents.rethink"
)

func installFight(w *gameworld.World) error {
	if err := RegisterPicker(w, EngagePicker, engagePicker{}); err != nil {
		return err
	}
	for name, fn := range map[string]effects.ExtraFunc{
		"sense": senseExtra, "believed_hostiles": believedHostilesExtra, "held_cells": heldCellsExtra,
	} {
		if err := effects.RegisterExtra(w, name, fn); err != nil {
			return err
		}
	}
	return w.Systems.Register(gameworld.System{Name: rethinkSystem, Cadence: timeline.EachStep, Run: rethink})
}

// hostileBelief is a body the agent believes is hostile and near, and the cell it believes it in.
type hostileBelief struct {
	subject api.UID
	at      api.Cell
}

// believedHostiles lists the bodies the body believes hostile and near, in UID order: seen within
// agents.hostile_ticks, within sight radius of where it saw them, and not seen dead.
func believedHostiles(w *gameworld.World, body ecs.Entity) ([]hostileBelief, error) {
	cfg := w.Content.Agents()
	from, placed := w.Position(body)
	if cfg.AtClaim == "" || cfg.HostileTicks <= 0 || !w.Alive(body) || !placed {
		return nil, nil
	}
	sight, err := w.Space().Sight(cfg.Sight)
	if err != nil {
		return nil, fmt.Errorf("agents: sight: %w", err)
	}
	var out []hostileBelief
	seen := map[api.UID]bool{}
	for _, fact := range factsOf(w, body, cfg.AtClaim) {
		if seen[fact.Subject] {
			continue
		}
		seen[fact.Subject] = true
		other, ok := w.ByUID(fact.Subject)
		if !ok || other == body || !w.Alive(other) || anatomy.OutOfFight(w, other) || !anatomy.Hostile(w, body, other) {
			continue
		}
		best, _ := knowledge.Best(w, body, fact.Subject, cfg.AtClaim)
		if w.Now()-best.Tick > int64(cfg.HostileTicks) {
			continue
		}
		if cfg.DeadClaim != "" {
			if _, dead := knowledge.Best(w, body, fact.Subject, cfg.DeadClaim); dead {
				continue
			}
		}
		at, err := knowledge.ParseCell(best.Value)
		if err != nil {
			return nil, err
		}
		if space.CellDistance(from, at) <= sight.Radius {
			out = append(out, hostileBelief{subject: fact.Subject, at: at})
		}
	}
	slices.SortFunc(out, func(a, b hostileBelief) int { return int(a.subject) - int(b.subject) })
	return out, nil
}

// engagePicker hands the body to the hunt controller. It starts no action itself, so its step fails
// and the plan is dropped; the hunter takes over from the next decision.
type engagePicker struct{}

func (engagePicker) Pick(w *gameworld.World, body ecs.Entity, _ Step) (actions.Intent, bool, error) {
	if err := sense(w, body); err != nil {
		return actions.Intent{}, false, err
	}
	foes, err := believedHostiles(w, body)
	if err != nil || len(foes) == 0 {
		return actions.Intent{}, false, err
	}
	return actions.Intent{}, false, timeline.DelegateTo(w, body, FightController)
}

// rethink lets a delegated mind choose its goal again every agents.think_ticks, and takes the body
// back from its delegate when the goal changes, so a fight can end in flight and a flight in a fight.
func rethink(w *gameworld.World) error {
	dead := ecs.NewMap[comp.Dead](w.ECS)
	far := ecs.NewMap[comp.Far](w.ECS)
	minds := ecs.NewMap[comp.Mind](w.ECS)
	var bodies []ecs.Entity
	query := ecs.NewFilter2[comp.Mind, comp.Delegate](w.ECS).Query()
	for query.Next() {
		bodies = append(bodies, query.Entity())
	}
	for _, body := range w.SortByUID(bodies) {
		mind := minds.Get(body)
		if dead.Has(body) || far.Has(body) || w.Now()-mind.Thought < int64(w.Content.Agents().ThinkTicks) {
			continue
		}
		previous := mind.Goal
		if err := think(w, body); err != nil {
			return err
		}
		if mind.Goal != previous {
			drop(w, body)
			timeline.Resume(w, body)
		}
	}
	return nil
}

// senseExtra lets a rule's agent look around.
func senseExtra(ctx *effects.Context, args []any) (any, error) {
	body, err := effects.EntityArg(ctx.World, args, 0)
	if err != nil {
		return nil, err
	}
	return nil, sense(ctx.World, body)
}

// believedHostilesExtra gives a rule the cells of the hostiles its agent believes near, by UID.
func believedHostilesExtra(ctx *effects.Context, args []any) (any, error) {
	body, err := effects.EntityArg(ctx.World, args, 0)
	if err != nil {
		return nil, err
	}
	foes, err := believedHostiles(ctx.World, body)
	if err != nil {
		return nil, err
	}
	cells := make([]any, len(foes))
	for i, foe := range foes {
		cells[i] = foe.at
	}
	return cells, nil
}

// heldCellsExtra gives a rule the cells agents other than its own stand in, in UID order.
func heldCellsExtra(ctx *effects.Context, args []any) (any, error) {
	body, err := effects.EntityArg(ctx.World, args, 0)
	if err != nil {
		return nil, err
	}
	w := ctx.World
	actors := ecs.NewMap[comp.Actor](w.ECS)
	var cells []any
	for _, uid := range w.Space().Placed() {
		if e, ok := w.ByUID(uid); ok && e != body && actors.Has(e) {
			at, _ := w.Space().Position(uid)
			cells = append(cells, at)
		}
	}
	return cells, nil
}

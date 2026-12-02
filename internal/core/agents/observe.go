package agents

import (
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/observe"
)

// installObserve gives the observation rule the extras it reads and learns through.
func installObserve(w *gameworld.World) error {
	for name, fn := range map[string]actions.ExtraFunc{
		"percept": perceptExtra, "thing_of": thingExtra, "ground_level": groundLevelExtra,
		"learn": learnExtra, "learn_cell": learnCellExtra, "cell_value": cellValueExtra,
	} {
		if err := actions.RegisterExtra(w, name, fn); err != nil {
			return err
		}
	}
	return nil
}

func values(fields []observe.Value) []any {
	out := make([]any, len(fields))
	for i, v := range fields {
		out[i] = map[string]any{"field": v.Field, "number": v.Number, "int": v.Int, "text": v.Text}
	}
	return out
}

func perceptExtra(ctx *actions.EffectContext, args []any) (any, error) {
	body, err := actions.EntityArg(ctx.World, args, 0)
	if err != nil {
		return nil, err
	}
	p, err := ctx.World.Observe().Percept(ctx.World.UIDOf(body))
	if err != nil {
		return nil, err
	}
	visible := make([]any, len(p.Visible))
	for i, s := range p.Visible {
		visible[i] = map[string]any{"uid": s.UID, "at": s.At, "fields": values(s.Fields)}
	}
	cells := make([]any, len(p.Cells))
	for i, c := range p.Cells {
		cells[i] = map[string]any{"at": c.At, "terrain": string(c.Terrain), "solid": c.Solid}
	}
	return map[string]any{
		"tick": int64(p.Tick), "radius": int64(p.Sight.Radius), "depth": int64(p.Sight.Depth),
		"self": values(p.Self), "visible": visible, "cells": cells,
	}, nil
}

// thingExtra tells a rule what a seen entity is: whether it is a body, whether it carries
// affordances (a landmark), whether it is dead, and what it gives now.
func thingExtra(ctx *actions.EffectContext, args []any) (any, error) {
	w := ctx.World
	thing, err := actions.EntityArg(w, args, 0)
	if err != nil {
		return nil, err
	}
	affordances := ecs.NewMap[comp.Affordance](w.ECS)
	out := map[string]any{
		"body":     ecs.NewMap[comp.Body](w.ECS).Has(thing),
		"dead":     ecs.NewMap[comp.Dead](w.ECS).Has(thing),
		"landmark": affordances.Has(thing),
		"gives":    []any{},
	}
	if affordances.Has(thing) {
		gives := []any{}
		for _, tag := range givenNow(w, thing, affordances.Get(thing).Tags) {
			gives = append(gives, string(tag))
		}
		out["gives"] = gives
	}
	return out, nil
}

// groundLevelExtra is the decay level of the ground at a depth, or None when the world has no
// geography.
func groundLevelExtra(ctx *actions.EffectContext, args []any) (any, error) {
	w := ctx.World
	geography := w.Content.World().Geography
	depth, ok := args[0].(int64)
	if !ok {
		return nil, fmt.Errorf("ground_level: want a depth, got %T", args[0])
	}
	if geography == "" {
		return nil, nil
	}
	level, err := w.Content.DecayLevel(geography, content.DecayEnv{Depth: int(depth), Exports: max(w.Epoch, 0)})
	if err != nil {
		return nil, fmt.Errorf("ground_level: %w", err)
	}
	return level, nil
}

func factOf(args []any, subject bool) (api.Fact, error) {
	claim, _ := args[2].(string)
	value, _ := args[3].(string)
	origin, _ := args[4].(string)
	confidence, _ := args[5].(float64)
	if i, isInt := args[5].(int64); isInt {
		confidence = float64(i)
	}
	fact := api.Fact{Claim: api.ContentID(claim), Value: value, Origin: api.ContentID(origin), Confidence: confidence}
	if subject {
		uid, ok := args[1].(api.UID)
		if !ok {
			return api.Fact{}, fmt.Errorf("learn: want an entity subject, got %T", args[1])
		}
		fact.Subject = uid
		return fact, nil
	}
	cell, ok := args[1].(api.Cell)
	if !ok {
		return api.Fact{}, fmt.Errorf("learn_cell: want a cell, got %T", args[1])
	}
	fact.Cell = &cell
	return fact, nil
}

func learnExtra(ctx *actions.EffectContext, args []any) (any, error) {
	body, err := actions.EntityArg(ctx.World, args, 0)
	if err != nil {
		return nil, err
	}
	fact, err := factOf(args, true)
	if err != nil {
		return nil, err
	}
	ctx.World.Learn(body, fact)
	return nil, nil
}

func learnCellExtra(ctx *actions.EffectContext, args []any) (any, error) {
	body, err := actions.EntityArg(ctx.World, args, 0)
	if err != nil {
		return nil, err
	}
	fact, err := factOf(args, false)
	if err != nil {
		return nil, err
	}
	ctx.World.Learn(body, fact)
	return nil, nil
}

func cellValueExtra(_ *actions.EffectContext, args []any) (any, error) {
	cell, ok := args[0].(api.Cell)
	if !ok {
		return nil, fmt.Errorf("cell_value: want a cell, got %T", args[0])
	}
	return observe.CellValue(cell), nil
}

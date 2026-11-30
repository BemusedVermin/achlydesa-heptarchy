package explore

import (
	"strconv"
	"strings"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

var dirNames = [api.DirCount]string{"e", "ne", "nw", "w", "sw", "se"}

func bump() api.Text { return api.Text{ID: "text.explore.bump"} }

// partyMove is the move profile the party's members step by.
func partyMove(w *gameworld.World) api.ContentID { return w.Content.Party().Move }

// refusalText is the reason the party's move profile offers no step.
func refusalText(w *gameworld.World, refusal space.Refusal) api.Text {
	rules, _ := w.Content.Move(partyMove(w))
	switch refusal.Kind {
	case space.RefusedTooHigh:
		return api.Text{ID: "text.explore.too_high", Args: map[string]string{
			"cells": strconv.Itoa(refusal.Height), "limit": strconv.Itoa(rules.MaxStepUp),
		}}
	case space.RefusedTooFar:
		return api.Text{ID: "text.explore.too_far", Args: map[string]string{"limit": strconv.Itoa(rules.MaxDrop)}}
	case space.NotRefused, space.RefusedSolid:
	}
	return bump()
}

// movesFrom lists what a step from the body's cell in each direction would do.
func movesFrom(w *gameworld.World, body ecs.Entity, from api.Cell, m *space.Space) ([]api.MoveView, error) {
	move := partyMove(w)
	moves := make([]api.MoveView, 0, api.DirCount)
	for dir := range api.Dir(api.DirCount) {
		args := map[string]string{
			"dir": w.Content.Render(api.Text{ID: api.ContentID("text.actions.dir." + dirNames[dir])}),
		}
		view := api.MoveView{Dir: dir, Kind: api.MoveBlocked}
		step, refusal, err := m.Step(from, dir, move)
		if err != nil {
			return nil, err
		}
		var label api.Text
		if !refusal.Refused() {
			view.Below = step.To.Cell.Depth - from.Depth
			args["cells"] = strconv.Itoa(max(view.Below, -view.Below))
			if step.Kind == space.StepDrop {
				args["cells"] = strconv.Itoa(step.Fall)
			}
			view.Kind = moveKinds[step.Kind]
			label = api.Text{ID: api.ContentID("text.explore.move." + view.Kind)}
			if _, occupied, swappable := occupant(w, body, step); occupied && !swappable {
				view.Kind = api.MoveBlocked
				label.ID = "text.explore.move.occupied"
			}
		} else {
			label = api.Text{ID: "text.explore.move.solid"}
			switch refusal.Kind {
			case space.RefusedTooHigh:
				label.ID = "text.explore.move.too_high"
				args["cells"] = strconv.Itoa(refusal.Height)
			case space.RefusedTooFar:
				label.ID = "text.explore.move.too_far"
			case space.NotRefused, space.RefusedSolid:
			}
		}
		label.Args = args
		view.Label = strings.TrimSpace(w.Content.Render(label))
		moves = append(moves, view)
	}
	return moves, nil
}

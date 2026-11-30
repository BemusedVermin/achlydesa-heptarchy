package agents

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

const (
	// GoToPicker is the target picker that steps toward the cell a step's target names.
	GoToPicker = "go_to"
	// WanderPicker is the target picker that steps in a random open direction.
	WanderPicker = "wander"
	wanderStream = "agents.wander"
	// walkNodes bounds the search for a route to a believed cell.
	walkNodes = 200
	// heldCellCost prices a step into a cell a standing body holds: a short detour is taken first, but a
	// crowd cannot make the search run out its nodes.
	heldCellCost = 4
)

func installMovement(w *gameworld.World) error {
	if err := RegisterPicker(w, GoToPicker, goToPicker{}); err != nil {
		return err
	}
	if err := RegisterPicker(w, SeekGroundPicker, seekGroundPicker{}); err != nil {
		return err
	}
	if err := RegisterPicker(w, CorpsePicker, corpsePicker{}); err != nil {
		return err
	}
	return RegisterPicker(w, WanderPicker, wanderPicker{})
}

// goToPicker aims a step action one cell along the route to the step's target cell. The step is
// finished once the agent is there, or within agents.near_radius of a landmark.
type goToPicker struct{}

func (goToPicker) Pick(w *gameworld.World, body ecs.Entity, step Step) (actions.Intent, bool, error) {
	from, placed := w.Position(body)
	if step.Target == nil || !w.Space().HasCells() || !placed {
		return actions.Intent{}, false, nil
	}
	move := w.Content.Party().Move
	held := cellsHeldByOthers(w, body)
	goal := step.Target.At
	route, found, err := w.Space().Path(from, goal, move, avoidHeldCells(held, goal), walkNodes)
	if err == nil && !found {
		route, found, err = w.Space().Path(from, goal, move, nil, walkNodes)
	}
	if err != nil || !found || len(route) < 2 {
		return actions.Intent{}, false, err
	}
	dir, can, err := w.Space().DirTo(from, route[1], move)
	if err != nil || !can {
		return actions.Intent{}, false, err
	}
	return actions.Intent{Dir: &dir}, true, nil
}

func (goToPicker) Finished(w *gameworld.World, body ecs.Entity, step Step) bool {
	from, placed := w.Position(body)
	if step.Target == nil || !placed {
		return false
	}
	if from == step.Target.At {
		return true
	}
	return step.Target.Subject != 0 && space.CellDistance(from, step.Target.At) <= w.Content.Agents().NearRadius
}

// wanderPicker aims a step action at a random open direction, never back into the cell the agent
// just left unless that is the only way.
type wanderPicker struct{}

func (wanderPicker) Pick(w *gameworld.World, body ecs.Entity, _ Step) (actions.Intent, bool, error) {
	from, placed := w.Position(body)
	if !w.Space().HasCells() || !placed {
		return actions.Intent{}, false, nil
	}
	trails := ecs.NewMap[comp.Trail](w.ECS)
	if !trails.Has(body) {
		trails.Add(body, &comp.Trail{Last: from})
		// TODO(C2-10.F1): a first wander looks from the zero cell, as it did when it read its
		// position through a pointer this Add left stale; looking from the body changes pinned runs.
		from = api.Cell{}
	}
	left := trails.Get(body).Last
	held := cellsHeldByOthers(w, body)
	move := w.Content.Party().Move
	var open, forward []api.Dir
	for dir := range api.Dir(api.DirCount) {
		step, refusal, err := w.Space().Step(from, dir, move)
		if err != nil {
			return actions.Intent{}, false, err
		}
		if refusal.Refused() || held[step.To.Cell] {
			continue
		}
		open = append(open, dir)
		if step.To.Cell != left {
			forward = append(forward, dir)
		}
	}
	if len(forward) > 0 {
		open = forward
	}
	if len(open) == 0 {
		return actions.Intent{}, false, nil
	}
	dir := open[w.RNG.Derived(wanderStream, planSalt(w.UIDOf(body), w.Now())).IntN(len(open))]
	return actions.Intent{Dir: &dir}, true, nil
}

// cellsHeldByOthers lists the cells where a body other than self stands.
func cellsHeldByOthers(w *gameworld.World, self ecs.Entity) map[api.Cell]bool {
	held := map[api.Cell]bool{}
	actors := ecs.NewMap[comp.Actor](w.ECS)
	m := w.Space()
	for _, uid := range m.Placed() {
		if e, ok := w.ByUID(uid); ok && e != self && actors.Has(e) {
			at, _ := m.Position(uid)
			held[at] = true
		}
	}
	return held
}

func avoidHeldCells(held map[api.Cell]bool, goal api.Cell) func(space.Step) float64 {
	return func(step space.Step) float64 {
		if held[step.To.Cell] && step.To.Cell != goal {
			return heldCellCost
		}
		return 1
	}
}

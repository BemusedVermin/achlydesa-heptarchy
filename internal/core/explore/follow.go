package explore

import (
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

const (
	followController = "follow"
	// followPathNodes bounds the search for a way to a member that has fallen behind.
	followPathNodes = 200
)

// follower trails the member ahead of it in the party order, in single file.
type follower struct{}

// Decide steps into the cell the member ahead just left. A member that has fallen behind paths
// toward the one ahead. It never steps into an occupied cell, and when it cannot move it does
// nothing, which makes the timeline have it wait for the next entry.
func (follower) Decide(w *gameworld.World, body ecs.Entity) error {
	ahead, ok := memberAhead(w, body)
	if !ok {
		return nil
	}
	me, placed := w.Position(body)
	them, aheadPlaced := w.Position(ahead)
	if !placed || !aheadPlaced {
		return nil
	}
	m := w.Space()
	if !m.HasCells() {
		return nil
	}
	move := partyMove(w)
	if trails := ecs.NewMap[comp.Trail](w.ECS); trails.Has(ahead) {
		last := trails.Get(ahead).Last
		if dir, can, err := dirTo(w, me, last); err != nil {
			return err
		} else if can && last != them {
			return stepTo(w, body, me, dir)
		}
	}
	// Close enough already: the cell left behind is out of reach, but so is any reason to move.
	if _, adjacent, err := dirTo(w, me, them); err != nil || adjacent {
		return err
	}
	route, found, err := m.Path(me, them, move, nil, followPathNodes)
	if err != nil || !found || len(route) < 2 {
		return err
	}
	dir, can, err := dirTo(w, me, route[1])
	if err != nil || !can {
		return err
	}
	return stepTo(w, body, me, dir)
}

// memberAhead is the member just before body in the party order.
func memberAhead(w *gameworld.World, body ecs.Entity) (ecs.Entity, bool) {
	party, ok := anatomy.PartyOf(w, body)
	if !ok {
		return ecs.Entity{}, false
	}
	members := membersOf(w, party)
	i := slices.Index(members, body)
	if i < 1 {
		return ecs.Entity{}, false
	}
	return members[i-1], true
}

// dirTo finds the direction of the one step from a body's position that ends in the cell.
func dirTo(w *gameworld.World, from, cell api.Cell) (api.Dir, bool, error) {
	if !w.Space().HasCells() {
		return 0, false, nil
	}
	return w.Space().DirTo(from, cell, partyMove(w))
}

// stepTo steps the body one step in a direction, unless somebody stands there or the step is not
// allowed, in which case it does nothing.
func stepTo(w *gameworld.World, body ecs.Entity, from api.Cell, dir api.Dir) error {
	step, refusal, err := w.Space().Step(from, dir, partyMove(w))
	if err != nil || refusal.Refused() {
		return err
	}
	if _, occupied := bodyAt(w, step.To.Cell, body); occupied {
		return nil
	}
	in := actions.Intent{Actor: body, Action: w.Content.Party().FollowAction, Dir: &dir}
	if ok, _ := actions.Validate(w, in); !ok {
		return nil
	}
	return actions.Start(w, in)
}

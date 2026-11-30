package timeline

import (
	"errors"
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

const (
	// PlayerController is the reserved controller name for bodies the player plays: the loop
	// stops and waits for commands.
	PlayerController = "player"
	// IdleController is the built-in controller that does nothing, so the loop makes it wait.
	IdleController = "idle"
)

// Controller decides for anything the player doesn't control.
type Controller interface {
	// Decide may occupy channels or wait. If it does neither, the loop makes the body wait until
	// the next entry on the timeline.
	Decide(w *gameworld.World, body ecs.Entity) error
}

type idle struct{}

func (idle) Decide(*gameworld.World, ecs.Entity) error { return nil }

// RegisterController makes c available to templates as name. The name "player" is reserved, and
// names are unique.
func RegisterController(w *gameworld.World, name string, c Controller) error {
	switch {
	case name == "" || c == nil:
		return errors.New("timeline: a controller needs a name and an implementation")
	case name == PlayerController:
		return fmt.Errorf("timeline: controller name %q is reserved", name)
	}
	st := stateOf(w)
	if _, dup := st.controllers[name]; dup {
		return fmt.Errorf("timeline: controller %q already registered", name)
	}
	st.controllers[name] = c
	return nil
}

// DelegateTo makes the named controller decide for body in place of its own until [Resume], and
// replaces any delegate it had. The name must be registered; the player cannot be a delegate. When
// the body's controller hands off without acting, the delegate decides at once.
func DelegateTo(w *gameworld.World, body ecs.Entity, name string) error {
	st := stateOf(w)
	if _, ok := st.controllers[name]; !ok {
		return fmt.Errorf("timeline: cannot delegate to unknown controller %q", name)
	}
	if !w.ECS.Alive(body) || !st.actors.Has(body) {
		return fmt.Errorf("timeline: entity %d is not a living actor", w.UIDOf(body))
	}
	if st.delegates.Has(body) {
		st.delegates.Get(body).Controller = name
	} else {
		st.delegates.Add(body, &comp.Delegate{Controller: name})
	}
	st.schedule(w, body)
	return nil
}

// Resume gives the decisions back to the body's own controller. A body with no delegate is left
// alone. When the delegate resumes without acting, the body's own controller decides at once.
func Resume(w *gameworld.World, body ecs.Entity) {
	st := stateOf(w)
	if !w.ECS.Alive(body) || !st.delegates.Has(body) {
		return
	}
	st.delegates.Remove(body)
	if st.actors.Has(body) {
		st.schedule(w, body)
	}
}

// ControllerOf is the name of the controller deciding for body: its delegate's, or else its own.
func ControllerOf(w *gameworld.World, body ecs.Entity) string { return stateOf(w).controllerOf(body) }

func (st *state) controllerOf(body ecs.Entity) string {
	if st.delegates.Has(body) {
		return st.delegates.Get(body).Controller
	}
	return st.actors.Get(body).Controller
}

// SetChannels replaces how a body's channels are found. The default is one channel, the body
// itself, tagged "body"; anatomy adds one per attached part.
func SetChannels(w *gameworld.World, fn func(w *gameworld.World, body ecs.Entity) []Channel) {
	stateOf(w).channels = fn
}

// SetUsable replaces the test for whether a channel can be used at all. The default is that every
// channel is usable; the actions package installs [SetUsableChannels] instead, which marks a channel
// usable when some action could start with it.
func SetUsable(w *gameworld.World, fn func(w *gameworld.World, body ecs.Entity, c Channel) bool) {
	st := stateOf(w)
	st.usable, st.usableAll = fn, nil
}

// SetUsableChannels replaces the test for whether channels can be used at all with one that answers
// for all of a body's channels in one pass. It returns one flag per channel, in order, and must agree
// with what a per-channel test would say. A later [SetUsable] replaces it.
func SetUsableChannels(w *gameworld.World, fn func(w *gameworld.World, body ecs.Entity, channels []Channel) []bool) {
	stateOf(w).usableAll = fn
}

// SetSpeed replaces how a body's speed is found. The default is default_speed; errors from fn propagate.
func SetSpeed(w *gameworld.World, fn func(w *gameworld.World, body ecs.Entity) (int, error)) {
	stateOf(w).speed = fn
}

// SetVisible replaces which bodies the player may see on the timeline. The default is party members.
func SetVisible(w *gameworld.World, fn func(w *gameworld.World, body ecs.Entity) bool) {
	stateOf(w).visible = fn
}

// SetHalt sets a check Run makes before each step: when it reports true, Run returns at once with
// the zero entity and no error, because no decision is left to wait for. Combat sets it to the
// party being wiped, so a landing that downs the last member ends the call. The default never halts.
func SetHalt(w *gameworld.World, fn func(w *gameworld.World) bool) { stateOf(w).halt = fn }

// IsVisible reports whether the player may see the body, by the hook SetVisible installed.
func IsVisible(w *gameworld.World, body ecs.Entity) bool {
	return w.Alive(body) && stateOf(w).visible(w, body)
}

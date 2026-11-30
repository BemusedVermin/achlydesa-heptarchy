package timeline

import (
	"errors"
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// MaxAITurns is the most non-player decisions one Run takes, so a world with no player cannot hang.
const MaxAITurns = 10_000

// maxHandOffs is the most hand-offs between controllers in one decision.
const maxHandOffs = 2

// partOf is the one relation content may name as the channel relation: the body code in anatomy
// reads a body's parts through the library's part_of.
//
// TODO(C2-13.F2): take any declared relation once a body's parts are read through the declaration.
const partOf = gameworld.RelationPartOf

// The cadences systems run on.
const (
	EachStep  = timeline.EachStep
	EachPhase = timeline.EachPhase
	EachDay   = timeline.EachDay
)

// Channel is something that can be busy: a body itself, or one of its parts.
type Channel struct {
	// The body, or one of its parts.
	Entity ecs.Entity
	// Body is the body the channel belongs to. The zero entity means Entity is the body.
	Body ecs.Entity
	// The body's own channel and a part's carry the tags content's channels declaration gives them.
	Tags []string
}

// body returns the body that owns c.
func (c Channel) body() ecs.Entity {
	if c.Body.IsZero() {
		return c.Entity
	}
	return c.Body
}

// IsPart reports whether the channel is one of a body's parts rather than the body itself.
func (c Channel) IsPart() bool { return !c.Body.IsZero() && c.Entity != c.Body }

// FirstPart is the entity of the first channel that is a part, or the zero entity when none is.
func FirstPart(channels []Channel) ecs.Entity {
	for _, c := range channels {
		if c.IsPart() {
			return c.Entity
		}
	}
	return ecs.Entity{}
}

// UIDs lists the UIDs of the channels' entities, in the channels' order.
func UIDs(w *gameworld.World, channels []Channel) []api.UID {
	uids := make([]api.UID, len(channels))
	for i, c := range channels {
		uids[i] = w.UIDOf(c.Entity)
	}
	return uids
}

// engineChannel is c as the timeline keeps it.
func engineChannel(w *gameworld.World, c Channel) timeline.Channel {
	return timeline.Channel{ID: w.UIDOf(c.Entity), Owner: w.UIDOf(c.body()), Tags: c.Tags}
}

// state is what this package keeps beside the world's timeline: the controllers, the landers and
// the hooks other packages install. It is an Ark resource.
type state struct {
	cfg         content.TimelineConfig
	usable      func(w *gameworld.World, body ecs.Entity, c Channel) bool
	usableAll   func(w *gameworld.World, body ecs.Entity, channels []Channel) []bool
	visible     func(w *gameworld.World, body ecs.Entity) bool
	halt        func(w *gameworld.World) bool
	controllers map[string]Controller
	landers     map[string]Lander
	landings    map[PendingID]Landing
	actors      *ecs.Map[comp.Actor]
	delegates   *ecs.Map[comp.Delegate]
	bodies      *ecs.Map[comp.Body]
	parts       *ecs.Map[comp.Part]
}

// stateOf returns the world's timeline state, creating it, and attaching the world's timeline to
// it, on first use.
func stateOf(w *gameworld.World) *state {
	res := ecs.NewResource[state](w.ECS)
	if res.Has() {
		return res.Get()
	}
	st := &state{
		controllers: map[string]Controller{IdleController: idle{}},
		landers:     map[string]Lander{},
		landings:    map[PendingID]Landing{},
		actors:      ecs.NewMap[comp.Actor](w.ECS),
		delegates:   ecs.NewMap[comp.Delegate](w.ECS),
		bodies:      ecs.NewMap[comp.Body](w.ECS),
		parts:       ecs.NewMap[comp.Part](w.ECS),
	}
	st.usable = func(*gameworld.World, ecs.Entity, Channel) bool { return true }
	st.visible = func(w *gameworld.World, body ecs.Entity) bool {
		_, member := anatomy.PartyOf(w, body)
		return member
	}
	res.Add(st)
	w.Time.Attach(host{w: w, st: st}, host{w: w, st: st})
	return st
}

// host answers the timeline's questions about the world's agents and entities.
type host struct {
	w  *gameworld.World
	st *state
}

// IsAgent implements [timeline.Agents].
func (h host) IsAgent(uid api.UID) bool {
	e, ok := h.w.ByUID(uid)
	return ok && h.w.ECS.Alive(e) && h.st.actors.Has(e)
}

// ReadyTick implements [timeline.Agents].
func (h host) ReadyTick(uid api.UID) timeline.Tick {
	e, _ := h.w.ByUID(uid)
	return h.st.decisionTick(h.w, e)
}

// Sources implements [timeline.Entities]: the attached parts of a body.
func (h host) Sources(target api.UID, _ string) []api.UID {
	body, ok := h.w.ByUID(target)
	if !ok {
		return nil
	}
	parts := anatomy.Parts(h.w, body)
	uids := make([]api.UID, len(parts))
	for i, part := range parts {
		uids[i] = h.w.UIDOf(part)
	}
	return uids
}

// Tags implements [timeline.Entities]: a part's slot.
func (h host) Tags(uid api.UID) []string {
	if part, ok := h.w.ByUID(uid); ok && h.st.parts.Has(part) {
		return []string{h.st.parts.Get(part).Slot}
	}
	return nil
}

// Grants implements [timeline.Entities]: the kinds of a part's grants.
func (h host) Grants(uid api.UID) []string {
	part, ok := h.w.ByUID(uid)
	if !ok || !h.st.parts.Has(part) {
		return nil
	}
	grants := h.w.Grants(part)
	schema := h.w.Store().Schema()
	kinds := make([]string, len(grants))
	for i, grant := range grants {
		kinds[i] = schema.Name(grant.Key)
	}
	return kinds
}

// Channels lists a body's channels: the body first, then its parts by UID.
func Channels(w *gameworld.World, body ecs.Entity) []Channel {
	uid := w.UIDOf(body)
	if uid == 0 {
		return []Channel{{Entity: body, Tags: []string{w.Content.Timeline().Channels.Agent}}}
	}
	declared := w.Time.Channels(uid)
	channels := make([]Channel, len(declared))
	for i, c := range declared {
		if c.ID == uid {
			channels[i] = Channel{Entity: body, Tags: c.Tags}
			continue
		}
		part, _ := w.ByUID(c.ID)
		channels[i] = Channel{Entity: part, Body: body, Tags: c.Tags}
	}
	return channels
}

// Free reports whether the channel is not busy at the current tick.
func Free(w *gameworld.World, c Channel) bool { return w.Time.Free(w.UIDOf(c.Entity)) }

// BusyUntil is the tick the channel is free again: now when it is free already.
func BusyUntil(w *gameworld.World, c Channel) int64 {
	return int64(w.Time.BusyUntil(w.UIDOf(c.Entity)))
}

// StepTicks is the base ticks a step keeps a body's channels busy, from its speed.
func StepTicks(w *gameworld.World, body ecs.Entity) (int64, error) {
	speed, err := Speed(w, body)
	if err != nil {
		return 0, err
	}
	ticks, err := w.Content.StepTicks(content.SpeedEnv{Speed: speed})
	if err != nil {
		return 0, err
	}
	if ticks < 1 {
		return 0, fmt.Errorf("timeline: step_ticks gave %d; a step must take at least 1 tick", ticks)
	}
	return ticks, nil
}

// Speed is the speed formula over the grants of the body's functioning parts; an entity with no
// body has the default speed. A formula that fails is a content bug.
func Speed(w *gameworld.World, body ecs.Entity) (int, error) {
	st := stateOf(w)
	if !st.bodies.Has(body) {
		return st.cfg.DefaultSpeed, nil
	}
	speed, err := w.Content.Speed(content.GrantEnv{Grant: anatomy.GrantTotals(w, body)})
	if err != nil {
		return 0, fmt.Errorf("timeline: speed of %d: %w", w.UIDOf(body), err)
	}
	return speed, nil
}

// decisionTick is when body next decides: the later of its WaitUntil and the earliest time a usable
// channel is free (now, if one is free already). If no channel is usable it uses all of them, so a
// body that can do nothing still gets to wait.
func (st *state) decisionTick(w *gameworld.World, body ecs.Entity) timeline.Tick {
	channels := Channels(w, body)
	usable := make([]Channel, 0, len(channels))
	var flags []bool
	if st.usableAll != nil {
		flags = st.usableAll(w, body, channels)
		if len(flags) != len(channels) {
			// A hook that miscounts is ignored; fall back to the per-channel test.
			flags = nil
		}
	}
	for i, c := range channels {
		if (flags != nil && flags[i]) || (flags == nil && st.usable(w, body, c)) {
			usable = append(usable, c)
		}
	}
	if len(usable) == 0 {
		usable = channels
	}
	now := w.Time.Now()
	earliest := now
	if len(usable) > 0 {
		earliest = w.Time.BusyUntil(w.UIDOf(usable[0].Entity))
		for _, c := range usable[1:] {
			earliest = min(earliest, w.Time.BusyUntil(w.UIDOf(c.Entity)))
		}
	}
	return max(timeline.Tick(st.actors.Get(body).WaitUntil), earliest, now)
}

// Current returns the body that is deciding now: it has a free usable channel at this tick.
func Current(w *gameworld.World) (ecs.Entity, bool) {
	st := stateOf(w)
	uid, ok := w.Time.Current()
	if !ok {
		return ecs.Entity{}, false
	}
	body, ok := w.ByUID(uid)
	if ok && w.ECS.Alive(body) && st.actors.Has(body) && st.decisionTick(w, body) <= w.Time.Now() {
		return body, true
	}
	return ecs.Entity{}, false
}

// checkChannel returns the channel's body, or an error if the channel can't be used.
func (st *state) checkChannel(w *gameworld.World, c Channel, ticks int64) error {
	body := c.body()
	switch {
	case ticks < 1:
		return fmt.Errorf("timeline: a channel cannot be busy for %d ticks", ticks)
	case !w.ECS.Alive(c.Entity) || !w.ECS.Alive(body) || !st.actors.Has(body):
		return fmt.Errorf("timeline: entity %d is not a channel of a living actor", w.UIDOf(c.Entity))
	}
	return nil
}

// Occupy makes a channel busy for ticks from now and reschedules its body. The channel must be free.
func Occupy(w *gameworld.World, c Channel, ticks int64) error {
	if err := stateOf(w).checkChannel(w, c, ticks); err != nil {
		return err
	}
	return w.Time.Occupy(engineChannel(w, c), timeline.Tick(ticks))
}

// Extend adds ticks to a channel's busy time, counting from now if it is free, and reschedules its body.
// It leaves alone whether a lock holds the channel; use Lock for that.
func Extend(w *gameworld.World, c Channel, ticks int64) error { return extend(w, c, ticks, false) }

// Lock is Extend for the lock effect: the channel then counts as held (see Locked) until its busy
// time ends or it is released.
func Lock(w *gameworld.World, c Channel, ticks int64) error { return extend(w, c, ticks, true) }

// Locked reports whether the channel is busy because a lock holds it, not because of its own action.
func Locked(w *gameworld.World, c Channel) bool {
	return w.ECS.Alive(c.Entity) && w.Time.Locked(w.UIDOf(c.Entity))
}

func extend(w *gameworld.World, c Channel, ticks int64, locked bool) error {
	if err := stateOf(w).checkChannel(w, c, ticks); err != nil {
		return err
	}
	return w.Time.Extend(engineChannel(w, c), timeline.Tick(ticks), locked)
}

// Release frees a busy channel at once and reschedules its body. A free channel is left alone.
func Release(w *gameworld.World, c Channel) error {
	if err := stateOf(w).checkChannel(w, c, 1); err != nil {
		return err
	}
	w.Time.Release(engineChannel(w, c))
	return nil
}

// waitUntil sets the body's WaitUntil and reschedules it.
func (st *state) waitUntil(w *gameworld.World, body ecs.Entity, tick int64) {
	st.actors.Get(body).WaitUntil = tick
	w.Time.Touch(w.UIDOf(body))
}

// Run plays the timeline forward until a player body decides, and returns it: the zero entity when
// SetHalt's check holds. It errors after MaxAITurns non-player decisions.
func Run(w *gameworld.World) (current ecs.Entity, err error) {
	st := stateOf(w)
	aiTurns := 0
	for {
		if st.halt != nil && st.halt(w) {
			return ecs.Entity{}, nil
		}
		if body, ok := Current(w); ok && st.controllerOf(body) == PlayerController && !w.Time.LandingDue() {
			return body, nil
		}
		if w.Time.StepDue() {
			w.Time.SetStepDue(false)
			if err := w.Systems.Run(w, EachStep); err != nil {
				return ecs.Entity{}, fmt.Errorf("timeline: each-step systems: %w", err)
			}
		}
		due, ok := w.Time.Next()
		if !ok {
			return ecs.Entity{}, errors.New("timeline: nobody is on the timeline")
		}
		if due.Landing != 0 {
			if err := st.land(w, due.Landing); err != nil {
				return ecs.Entity{}, err
			}
			continue
		}
		body, _ := w.ByUID(due.Ready[0])
		if err := st.open(w, body); err != nil {
			return ecs.Entity{}, err
		}
		if !w.ECS.Alive(body) || !st.actors.Has(body) {
			continue
		}
		controller := st.controllerOf(body)
		if controller == PlayerController {
			return body, nil
		}
		if aiTurns == MaxAITurns {
			return ecs.Entity{}, fmt.Errorf("timeline: %d decisions passed without the player acting", MaxAITurns)
		}
		aiTurns++
		if err := st.decide(w, body, controller); err != nil {
			return ecs.Entity{}, err
		}
	}
}

// open moves time to body's decision and announces it.
func (st *state) open(w *gameworld.World, body ecs.Entity) error {
	if tick := st.decisionTick(w, body); tick > w.Time.Now() {
		if err := w.Advance(int64(tick - w.Time.Now())); err != nil {
			return err
		}
	}
	w.Time.SetCurrent(w.UIDOf(body))
	w.Time.SetStepDue(true)
	w.Bus.Publish(api.Ready{Source: w.UIDOf(body), Tick: w.Now()})
	if _, err := w.Bus.Drain(w); err != nil {
		return fmt.Errorf("timeline: ready: %w", err)
	}
	return nil
}

// decide runs a non-player body's controller, and makes the body wait if it did nothing. A
// controller that hands the body off without acting lets the next one decide at once, up to
// maxHandOffs times, so two controllers handing back and forth cannot loop.
func (st *state) decide(w *gameworld.World, body ecs.Entity, name string) error {
	uid := w.UIDOf(body)
	for handOffs := 0; ; handOffs++ {
		controller, ok := st.controllers[name]
		if !ok {
			return fmt.Errorf("timeline: entity %d has unknown controller %q", uid, name)
		}
		before := w.Time.Changes()
		if err := controller.Decide(w, body); err != nil {
			return fmt.Errorf("timeline: controller %q: %w", name, err)
		}
		if w.Time.Changes() != before {
			w.Time.Acted(uid)
			return nil
		}
		if !w.ECS.Alive(body) || !st.actors.Has(body) {
			return nil
		}
		next := st.controllerOf(body)
		if next == PlayerController {
			return nil
		}
		if next == name || handOffs == maxHandOffs {
			break
		}
		name = next
	}
	w.Time.Waited(uid)
	st.waitUntil(w, body, int64(w.Time.NextOtherEntry(uid)))
	return nil
}

// Reschedule recomputes a body's decision tick and requeues it. Call it after a hook's answer
// changes, such as when parts are lost or attached. Deciding also takes a body off the timeline
// until it acts or waits, so a body whose controller changed while the player was deciding for it
// needs this to be decided for again. A body with no Actor is left alone.
func Reschedule(w *gameworld.World, body ecs.Entity) {
	st := stateOf(w)
	if w.ECS.Alive(body) && st.actors.Has(body) {
		w.Time.Schedule(w.UIDOf(body))
	}
}

// Park takes a body off the timeline: it has no entry and no controller decides for it until
// [Unpark], though its channels stay busy as they were. A body with no Actor is left alone.
func Park(w *gameworld.World, body ecs.Entity) {
	st := stateOf(w)
	if w.ECS.Alive(body) && st.actors.Has(body) {
		w.Time.Park(w.UIDOf(body))
	}
}

// Unpark puts a parked body back on the timeline at its decision tick.
func Unpark(w *gameworld.World, body ecs.Entity) {
	stateOf(w)
	if w.ECS.Alive(body) {
		w.Time.Unpark(w.UIDOf(body))
	}
}

// Parked reports whether the body is parked.
func Parked(w *gameworld.World, body ecs.Entity) bool {
	return w.ECS.Alive(body) && w.Time.Parked(w.UIDOf(body))
}

package rules

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// The kinds of event the timing verbs emit, as kernel.Declared events. Content declares their
// parameters, so the game can decode them.
const (
	ChannelsLocked     = "effects.channels_locked"
	ActionsInterrupted = "effects.actions_interrupted"
	ChannelsDelayed    = "effects.channels_delayed"
	ChannelsReadied    = "effects.channels_readied"
)

// timingVerbs are the verbs over time: occupy, extend, release and cancel_actions.
func (r *Rules) timingVerbs() []Verb {
	channelsKind := map[string]Kind{"channels": KindChannels}
	cancelKinds := map[string]Kind{"bodies": KindEntities, "channels": KindChannels}
	occupy := Verb{
		Name: "occupy", Params: []string{"channels", "ticks"}, Optional: []string{"locked"},
		Kinds: channelsKind, Apply: r.applyOccupy,
	}
	extend := Verb{Name: "extend", Params: []string{"channels", "ticks"}, Kinds: channelsKind, Apply: r.applyExtend}
	release := Verb{
		Name: "release", Params: []string{"channels", "count"}, Kinds: channelsKind, Apply: r.applyRelease,
	}
	cancel := Verb{
		Name: "cancel_actions", Optional: []string{"bodies", "channels", "when"}, Kinds: cancelKinds,
		Verify: verifyCancel, Apply: r.applyCancel,
	}
	return []Verb{occupy, extend, release, cancel}
}

// windingUp lists the pending actions that use the channel, so taking it away can cancel them.
func (r *Rules) windingUp(c timeline.Channel) []timeline.PendingID {
	var out []timeline.PendingID
	for _, id := range r.world.Timeline().Pending(c.Owner) {
		if r.world.Uses(id, c.ID) {
			out = append(out, id)
		}
	}
	return out
}

// checkChannel refuses a channel that isn't one of a living agent's.
func (r *Rules) checkChannel(c timeline.Channel) error {
	w := r.world
	if !w.Alive(c.ID) || !w.Alive(c.Owner) || !w.IsAgent(c.Owner) {
		return fmt.Errorf("timeline: entity %d is not a channel of a living actor", c.ID)
	}
	return nil
}

func ticksParam(p Params) (timeline.Tick, error) {
	ticks, err := p.Int("ticks")
	if err != nil {
		return 0, err
	}
	if ticks < 1 {
		return 0, fmt.Errorf("ticks must be at least 1, got %d", ticks)
	}
	return timeline.Tick(ticks), nil
}

func uidsOf(channels []timeline.Channel) []kernel.UID {
	uids := make([]kernel.UID, len(channels))
	for i, c := range channels {
		uids[i] = c.ID
	}
	return uids
}

func (r *Rules) now() int64 { return int64(r.world.Timeline().Now()) }

func (r *Rules) applyOccupy(_ *Call, p Params) error {
	locked := false
	if p.Has("locked") {
		var err error
		if locked, err = p.Bool("locked"); err != nil {
			return err
		}
	}
	channels, err := p.Channels("channels")
	if err != nil {
		return err
	}
	ticks, err := ticksParam(p)
	if err != nil {
		return err
	}
	return r.occupy(channels, ticks, locked)
}

// occupy takes the channels for ticks: what they were winding up is canceled, and they stay busy
// that much longer, held by a lock when locked is set.
func (r *Rules) occupy(channels []timeline.Channel, ticks timeline.Tick, locked bool) error {
	for _, c := range channels {
		for _, pending := range r.windingUp(c) {
			r.world.Interrupt(pending)
		}
		if err := r.checkChannel(c); err != nil {
			return err
		}
		if err := r.world.Timeline().Extend(c, ticks, locked); err != nil {
			return err
		}
	}
	if len(channels) == 0 {
		return nil
	}
	kind := ChannelsDelayed
	if locked {
		kind = ChannelsLocked
	}
	r.world.Emit(kernel.Declared{Kind: kind, Params: map[string]any{
		"channels": uidsOf(channels), "ticks": int64(ticks), "tick": r.now(),
	}})
	return nil
}

func verifyCancel(raw map[string]string) error {
	_, entities := raw["bodies"]
	_, channels := raw["channels"]
	if entities == channels {
		return errors.New("give exactly one of bodies or channels")
	}
	return nil
}

func (r *Rules) applyCancel(_ *Call, p Params) error {
	if p.Has("when") {
		holds, err := p.Bool("when")
		if err != nil {
			return err
		}
		if !holds {
			return nil
		}
	}
	w := r.world
	var pendings []timeline.PendingID
	switch {
	case p.Has("bodies") && !p.Has("channels"):
		entities, err := p.Entities("bodies")
		if err != nil {
			return err
		}
		for _, id := range entities {
			pendings = append(pendings, w.Timeline().Pending(id)...)
		}
	case p.Has("channels") && !p.Has("bodies"):
		channels, err := p.Channels("channels")
		if err != nil {
			return err
		}
		for _, c := range channels {
			pendings = append(pendings, r.windingUp(c)...)
		}
	default:
		return errors.New("give exactly one of bodies or channels")
	}
	r.cancel(pendings)
	return nil
}

// cancel cancels the pending actions and tells of the actors they belonged to.
func (r *Rules) cancel(pendings []timeline.PendingID) {
	w := r.world
	actors := map[kernel.UID]bool{}
	for _, id := range pendings {
		pending, _ := w.Timeline().Get(id)
		actors[pending.Actor] = true
	}
	for _, id := range pendings {
		w.Interrupt(id)
	}
	if len(actors) > 0 {
		w.Emit(kernel.Declared{Kind: ActionsInterrupted, Params: map[string]any{
			"actors": slices.Sorted(maps.Keys(actors)), "tick": r.now(),
		}})
	}
}

func (r *Rules) applyExtend(_ *Call, p Params) error {
	channels, err := p.Channels("channels")
	if err != nil {
		return err
	}
	ticks, err := ticksParam(p)
	if err != nil {
		return err
	}
	return r.extend(channels, ticks)
}

func (r *Rules) extend(channels []timeline.Channel, ticks timeline.Tick) error {
	for _, c := range channels {
		if err := r.checkChannel(c); err != nil {
			return err
		}
		if err := r.world.Timeline().Extend(c, ticks, false); err != nil {
			return err
		}
	}
	if len(channels) > 0 {
		r.world.Emit(kernel.Declared{Kind: ChannelsDelayed, Params: map[string]any{
			"channels": uidsOf(channels), "ticks": int64(ticks), "tick": r.now(),
		}})
	}
	return nil
}

func (r *Rules) applyRelease(_ *Call, p Params) error {
	channels, err := p.Channels("channels")
	if err != nil {
		return err
	}
	count, err := p.Int("count")
	if err != nil {
		return err
	}
	return r.release(channels, count)
}

func (r *Rules) release(channels []timeline.Channel, count int) error {
	if count < 1 {
		return fmt.Errorf("count must be at least 1, got %d", count)
	}
	var freed []timeline.Channel
	for _, c := range channels {
		if len(freed) == count {
			break
		}
		if r.world.Timeline().Free(c.ID) || len(r.windingUp(c)) > 0 {
			continue
		}
		if err := r.checkChannel(c); err != nil {
			return err
		}
		r.world.Timeline().Release(c)
		freed = append(freed, c)
	}
	if len(freed) > 0 {
		r.world.Emit(kernel.Declared{Kind: ChannelsReadied, Params: map[string]any{
			"channels": uidsOf(freed), "tick": r.now(),
		}})
	}
	return nil
}

// channelsOf finds the channels with the IDs, as a rule passes them, sorted by UID.
func (r *Rules) channelsOf(ids []kernel.UID) ([]timeline.Channel, error) {
	w := r.world
	out := make([]timeline.Channel, 0, len(ids))
	for _, id := range slices.Sorted(slices.Values(ids)) {
		owner := id
		if !w.IsAgent(id) {
			var ok bool
			if owner, ok = w.RelatedTo(id); !ok {
				return nil, fmt.Errorf("entity %d is no channel", id)
			}
		}
		at := slices.IndexFunc(w.Timeline().Channels(owner), func(c timeline.Channel) bool { return c.ID == id })
		if at < 0 {
			return nil, fmt.Errorf("entity %d is no channel", id)
		}
		out = append(out, w.Timeline().Channels(owner)[at])
	}
	return out, nil
}

// Occupy is the occupy verb for a rule, which passes channels as entities.
func (r *Rules) Occupy(channels []kernel.UID, ticks int64, locked bool) error {
	found, err := r.channelsOf(channels)
	if err != nil {
		return err
	}
	if ticks < 1 {
		return fmt.Errorf("ticks must be at least 1, got %d", ticks)
	}
	return r.occupy(found, timeline.Tick(ticks), locked)
}

// Extend is the extend verb for a rule.
func (r *Rules) Extend(channels []kernel.UID, ticks int64) error {
	found, err := r.channelsOf(channels)
	if err != nil {
		return err
	}
	if ticks < 1 {
		return fmt.Errorf("ticks must be at least 1, got %d", ticks)
	}
	return r.extend(found, timeline.Tick(ticks))
}

// Release is the release verb for a rule.
func (r *Rules) Release(channels []kernel.UID, count int) error {
	found, err := r.channelsOf(channels)
	if err != nil {
		return err
	}
	return r.release(found, count)
}

// CancelActions is the cancel_actions verb for a rule: it cancels every action the entity has
// pending.
func (r *Rules) CancelActions(entity kernel.UID) {
	r.cancel(r.world.Timeline().Pending(entity))
}

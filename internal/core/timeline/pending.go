package timeline

import (
	"errors"
	"fmt"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// canceledGone is the reason when the actor or its part is gone by the time an action lands.
const canceledGone api.ContentID = "text.timeline.canceled.gone"

// Pending is an action that has started and not yet landed.
type Pending = timeline.Pending

// PendingID names a pending action; 0 names none.
type PendingID = timeline.PendingID

// Tick is the unit of time.
type Tick = timeline.Tick

// Landing is what an action from content needs to land, kept beside its pending action. It names
// every channel the action occupies, so a lock on any of them cancels it.
type Landing struct {
	Action api.ContentID `json:"action"`
	// Channels lists the channels it occupies, in UID order.
	Channels []api.UID `json:"channels"`
	// TargetPart is the part aimed at, or 0.
	TargetPart api.UID           `json:"target_part"`
	HasDir     bool              `json:"has_dir"`
	Dir        api.Dir           `json:"dir"`
	Choices    map[string]string `json:"choices,omitempty"`
}

// Lander applies one kind of pending action when it lands.
type Lander struct {
	// Land applies the action. The pending action and its landing can still be read while it runs,
	// and are removed afterwards. Whether the action hits is its business.
	Land func(w *gameworld.World, pending PendingID) error
	// Label describes the action for the timeline view, e.g. "Clay-thing's Strike lands on the
	// Reaper (left arm)". Without one, the view uses text.timeline.lands.
	Label func(w *gameworld.World, pending PendingID) string
}

// RegisterLander makes l available to Start as kind. Kinds are unique.
func RegisterLander(w *gameworld.World, kind string, l Lander) error {
	if kind == "" || l.Land == nil {
		return errors.New("timeline: a lander needs a kind and a Land function")
	}
	st := stateOf(w)
	if _, dup := st.landers[kind]; dup {
		return fmt.Errorf("timeline: lander %q already registered", kind)
	}
	st.landers[kind] = l
	return nil
}

// Start puts p on the timeline, setting its Started and Seq. Lands must be after now and Kind must
// have a lander.
func Start(w *gameworld.World, p Pending) (PendingID, error) {
	st := stateOf(w)
	if _, ok := st.landers[p.Kind]; !ok {
		return 0, fmt.Errorf("timeline: no lander for kind %q", p.Kind)
	}
	return w.Time.Start(p)
}

// SetLanding keeps what the pending action needs to land beside it.
func SetLanding(w *gameworld.World, pending PendingID, landing Landing) {
	stateOf(w).landings[pending] = landing
}

// Get returns a pending action, and its landing when it has one.
func Get(w *gameworld.World, pending PendingID) (Pending, *Landing, bool) {
	p, ok := w.Time.Get(pending)
	if !ok {
		return Pending{}, nil, false
	}
	if landing, has := stateOf(w).landings[pending]; has {
		return p, &landing, true
	}
	return p, nil, true
}

// remove takes a pending action and its landing off the timeline.
func (st *state) remove(w *gameworld.World, pending PendingID) {
	w.Time.Remove(pending)
	delete(st.landings, pending)
}

// Cancel removes a pending action without landing it and publishes ActionCanceled.
func Cancel(w *gameworld.World, pending PendingID, reason api.ContentID) {
	st := stateOf(w)
	p, landing, ok := Get(w, pending)
	if !ok {
		return
	}
	line := canceledLine(w, p, landing, reason)
	st.remove(w, pending)
	w.Bus.Publish(api.ActionCanceled{
		Kind: p.Kind, Source: p.Actor, Target: p.Target, Tick: w.Now(), Reason: api.Text{ID: reason}, Line: line,
	})
}

func canceledLine(w *gameworld.World, p Pending, landing *Landing, reason api.ContentID) api.Text {
	actor, _ := w.ByUID(p.Actor)
	target, _ := w.ByUID(p.Target)
	if landing == nil || !w.Alive(actor) || (!IsVisible(w, actor) && !IsVisible(w, target)) {
		return api.Text{}
	}
	return api.Text{ID: "text.timeline.canceled_line", Args: map[string]string{
		"actor": w.NameOf(actor), "action": w.ActionName(landing.Action),
		"reason": w.Content.Render(api.Text{ID: reason}),
	}}
}

// PendingOf lists the actions the actor has in flight, sorted by Lands then Seq.
func PendingOf(w *gameworld.World, actor api.UID) []PendingID { return w.Time.Pending(actor) }

// AimedAt lists the actions aimed at the target, sorted by Lands then Seq.
func AimedAt(w *gameworld.World, target api.UID) []PendingID { return w.Time.AimedAt(target) }

// land lands a pending action, first moving time to it.
func (st *state) land(w *gameworld.World, pending PendingID) error {
	p, _ := w.Time.Get(pending)
	if p.Lands > w.Time.Now() {
		if err := w.Advance(int64(p.Lands - w.Time.Now())); err != nil {
			return err
		}
	}
	w.Time.SetStepDue(true)
	if !exists(w, p.Actor) || (p.Channel != 0 && !exists(w, p.Channel)) {
		Cancel(w, pending, canceledGone)
	} else {
		if err := st.landers[p.Kind].Land(w, pending); err != nil {
			return fmt.Errorf("timeline: landing %q: %w", p.Kind, err)
		}
		st.remove(w, pending)
		w.Bus.Publish(api.ActionLanded{Kind: p.Kind, Source: p.Actor, Target: p.Target, Tick: w.Now()})
	}
	if _, err := w.Bus.Drain(w); err != nil {
		return fmt.Errorf("timeline: landing %q: %w", p.Kind, err)
	}
	return nil
}

func exists(w *gameworld.World, uid api.UID) bool {
	_, ok := w.ByUID(uid)
	return ok
}

// landsEntries lists the pending actions whose actor or target is visible.
func (st *state) landsEntries(w *gameworld.World) []api.TimelineEntry {
	var entries []api.TimelineEntry
	for _, id := range w.Time.All() {
		p, _ := w.Time.Get(id)
		if int64(p.Lands) > w.Now()+st.cfg.WindowTicks {
			continue
		}
		actor, actorOK := w.ByUID(p.Actor)
		target, targetOK := w.ByUID(p.Target)
		if (!actorOK || !st.visible(w, actor)) && (!targetOK || !st.visible(w, target)) {
			continue
		}
		entry := api.TimelineEntry{Tick: int64(p.Lands), Kind: api.EntryLands, Source: p.Actor, Target: p.Target}
		if actorOK {
			if look, ok := appearanceOf(w, actor); ok {
				entry.Glyph, entry.Color = look.Glyph, look.Color
			}
		}
		if label := st.landers[p.Kind].Label; label != nil {
			entry.Label = label(w, id)
		} else {
			entry.Label = w.Content.Render(api.Text{
				ID: "text.timeline.lands", Args: map[string]string{"kind": p.Kind},
			})
		}
		entries = append(entries, entry)
	}
	return entries
}

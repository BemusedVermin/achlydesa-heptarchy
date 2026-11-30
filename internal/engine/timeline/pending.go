package timeline

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// PendingID names a pending action. It is the action's Seq, so it is never reused.
type PendingID uint64

// Pending is an action that has started and not yet landed.
type Pending struct {
	// Kind names the lander that applies it, e.g. "actions.land".
	Kind  string     `json:"kind"`
	Actor kernel.UID `json:"actor"`
	// Channel is the channel it uses, or the actor's own.
	Channel kernel.UID `json:"channel"`
	// Target is the agent it is aimed at, or 0.
	Target  kernel.UID `json:"target"`
	Started Tick       `json:"started"`
	Lands   Tick       `json:"lands"`
	// Seq orders actions that land at one tick.
	Seq uint64 `json:"seq"`
}

// Start puts p on the timeline, setting its Started and Seq. It must land after Now.
func (t *Timeline) Start(p Pending) (PendingID, error) {
	if p.Lands <= t.now {
		return 0, fmt.Errorf("timeline: %q lands at tick %d, which is not after now (%d)", p.Kind, p.Lands, t.now)
	}
	t.seq++
	p.Seq, p.Started = t.seq, t.now
	id := PendingID(p.Seq)
	t.pending[id] = p
	return id, nil
}

// Get returns a pending action. It stays readable until Remove, so a lander can read its own.
func (t *Timeline) Get(id PendingID) (Pending, bool) {
	p, ok := t.pending[id]
	return p, ok
}

// Remove takes a pending action off the timeline without landing it, and reports whether it was on.
func (t *Timeline) Remove(id PendingID) bool {
	_, ok := t.pending[id]
	delete(t.pending, id)
	return ok
}

// All lists every pending action in landing order: by Lands, then Seq.
func (t *Timeline) All() []PendingID {
	ids := slices.Collect(maps.Keys(t.pending))
	slices.SortFunc(ids, func(a, b PendingID) int {
		pa, pb := t.pending[a], t.pending[b]
		return cmp.Or(cmp.Compare(pa.Lands, pb.Lands), cmp.Compare(pa.Seq, pb.Seq))
	})
	return ids
}

// Pending lists the actions the actor has in flight, in landing order.
func (t *Timeline) Pending(of kernel.UID) []PendingID {
	return slices.DeleteFunc(t.All(), func(id PendingID) bool { return t.pending[id].Actor != of })
}

// AimedAt lists the actions aimed at the target, in landing order.
func (t *Timeline) AimedAt(target kernel.UID) []PendingID {
	return slices.DeleteFunc(t.All(), func(id PendingID) bool { return t.pending[id].Target != target })
}

// first is the pending action that lands first.
func (t *Timeline) first() (PendingID, Pending, bool) {
	var best PendingID
	var found Pending
	ok := false
	for id, p := range t.pending {
		if !ok || p.Lands < found.Lands || (p.Lands == found.Lands && p.Seq < found.Seq) {
			best, found, ok = id, p, true
		}
	}
	return best, found, ok
}

// LandingDue reports whether an action lands at or before Now.
func (t *Timeline) LandingDue() bool {
	_, p, ok := t.first()
	return ok && p.Lands <= t.now
}

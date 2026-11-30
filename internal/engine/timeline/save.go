package timeline

import (
	"cmp"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// Saved is the timeline's state as plain data, so a save can hold it. Lists are sorted, so equal
// timelines save equal bytes.
type Saved struct {
	Now Tick `json:"now"`
	// Line lists the live entries, by tick then UID.
	Line []SavedEntry `json:"line"`
	// Current is the agent deciding now, or 0 when there is none.
	Current kernel.UID `json:"current"`
	// SystemsDue says the last step has not had its EachStep systems run yet.
	SystemsDue bool `json:"systems_due"`
	// Sleeping lists the agents whose last decision only waited.
	Sleeping []kernel.UID `json:"sleeping,omitempty"`
	Changes  int64        `json:"changes"`
	// Seq is the last Seq handed out, so a load never reuses one.
	Seq     uint64       `json:"seq"`
	Busy    []SavedBusy  `json:"busy,omitempty"`
	Pending []Pending    `json:"pending,omitempty"`
	Parked  []kernel.UID `json:"parked,omitempty"`
}

// SavedEntry is one live entry of the queue.
type SavedEntry struct {
	Tick Tick       `json:"tick"`
	UID  kernel.UID `json:"uid"`
}

// SavedBusy is one channel busy past Now.
type SavedBusy struct {
	Channel kernel.UID `json:"channel"`
	Until   Tick       `json:"until"`
	Locked  bool       `json:"locked,omitempty"`
}

// Export returns the timeline's state. Stale entries and busy times already over are left out, and
// so is anything of an entity exists says is gone.
func (t *Timeline) Export(exists func(kernel.UID) bool) Saved {
	saved := Saved{
		Now: t.now, Line: []SavedEntry{}, SystemsDue: t.stepDue, Changes: t.changes, Seq: t.seq,
	}
	for _, e := range t.line {
		if t.live(e) {
			saved.Line = append(saved.Line, SavedEntry{Tick: e.tick, UID: e.uid})
		}
	}
	slices.SortFunc(saved.Line, func(a, b SavedEntry) int {
		return cmp.Or(cmp.Compare(a.Tick, b.Tick), cmp.Compare(a.UID, b.UID))
	})
	for id := range t.sleeping {
		if t.live(entry{tick: t.queued[id], uid: id}) {
			saved.Sleeping = append(saved.Sleeping, id)
		}
	}
	slices.Sort(saved.Sleeping)
	if t.hasCurrent {
		saved.Current = t.current
	}
	for _, id := range slices.Sorted(maps.Keys(t.busy)) {
		if b := t.busy[id]; b.until > t.now && exists(id) {
			saved.Busy = append(saved.Busy, SavedBusy{Channel: id, Until: b.until, Locked: b.locked})
		}
	}
	for _, id := range t.All() {
		saved.Pending = append(saved.Pending, t.pending[id])
	}
	for _, id := range slices.Sorted(maps.Keys(t.parked)) {
		if exists(id) {
			saved.Parked = append(saved.Parked, id)
		}
	}
	return saved
}

// Import replaces the timeline's state with saved. The agents must already exist.
func (t *Timeline) Import(saved Saved) error {
	t.now = saved.Now
	t.parked = map[kernel.UID]bool{}
	for _, id := range saved.Parked {
		t.parked[id] = true
	}
	t.busy = map[kernel.UID]busy{}
	for _, b := range saved.Busy {
		t.busy[b.Channel] = busy{until: b.Until, locked: b.Locked}
	}
	t.pending = map[PendingID]Pending{}
	for _, p := range saved.Pending {
		t.pending[PendingID(p.Seq)] = p
	}
	t.line = t.line[:0]
	t.queued = map[kernel.UID]Tick{}
	t.sleeping = map[kernel.UID]bool{}
	for _, e := range saved.Line {
		if !t.agents.IsAgent(e.UID) {
			return fmt.Errorf("timeline: saved entry for UID %d has no agent", e.UID)
		}
		t.line = append(t.line, entry{tick: e.Tick, uid: e.UID})
		t.queued[e.UID] = e.Tick
	}
	for _, id := range saved.Sleeping {
		if !t.agents.IsAgent(id) {
			return fmt.Errorf("timeline: saved sleeping agent %d has no agent", id)
		}
		t.sleeping[id] = true
	}
	// Sorted by (tick, uid) is already a valid min-heap.
	t.current, t.hasCurrent = saved.Current, saved.Current != 0
	t.stepDue, t.changes, t.seq = saved.SystemsDue, saved.Changes, saved.Seq
	return nil
}

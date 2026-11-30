package timeline

import (
	"fmt"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// Channel is something that can be busy: an agent, or an entity related to it as content declares.
type Channel struct {
	ID kernel.UID
	// Owner is the agent the channel belongs to; ID itself for the agent's own channel.
	Owner kernel.UID
	Tags  []string
}

// busy is a channel's busy time. No record means free.
type busy struct {
	until Tick
	// locked is true when a lock, not the channel's own action, holds it busy.
	locked bool
}

// Channels lists the agent's channels: its own first, then its related entities in UID order.
func (t *Timeline) Channels(id kernel.UID) []Channel {
	decl := t.channels
	channels := []Channel{{ID: id, Owner: id, Tags: []string{decl.Agent}}}
	for _, related := range t.entities.Sources(id, decl.Relation) {
		own := t.entities.Tags(related)
		grants := t.entities.Grants(related)
		tags := make([]string, 0, 1+len(own)+len(grants))
		tags = append(tags, decl.Related)
		tags = append(tags, own...)
		for _, kind := range grants {
			tags = append(tags, decl.GrantPrefix+kind)
		}
		channels = append(channels, Channel{ID: related, Owner: id, Tags: tags})
	}
	return channels
}

// BusyUntil is the tick the channel is free again: Now when it is free already.
func (t *Timeline) BusyUntil(id kernel.UID) Tick {
	if b, ok := t.busy[id]; ok {
		return max(b.until, t.now)
	}
	return t.now
}

// Free reports whether the channel is not busy at Now.
func (t *Timeline) Free(id kernel.UID) bool { return t.BusyUntil(id) <= t.now }

// Locked reports whether the channel is busy because a lock holds it, not because of its own action.
func (t *Timeline) Locked(id kernel.UID) bool {
	b, ok := t.busy[id]
	return ok && b.locked && b.until > t.now
}

// Occupy makes a free channel busy for ticks from Now, and reschedules its owner.
func (t *Timeline) Occupy(c Channel, ticks Tick) error {
	if ticks < 1 {
		return fmt.Errorf("timeline: a channel cannot be busy for %d ticks", ticks)
	}
	if !t.Free(c.ID) {
		return fmt.Errorf("timeline: channel of entity %d is already busy until tick %d", c.ID, t.busy[c.ID].until)
	}
	t.setBusy(c.ID, t.now+ticks, false)
	t.changes++
	t.Schedule(c.Owner)
	return nil
}

// Extend adds ticks to a channel's busy time, counting from Now if it is free, and reschedules its
// owner. locked marks the channel held by a lock until its busy time ends; false leaves the mark as
// it is.
func (t *Timeline) Extend(c Channel, ticks Tick, locked bool) error {
	if ticks < 1 {
		return fmt.Errorf("timeline: a channel cannot be busy for %d ticks", ticks)
	}
	t.setBusy(c.ID, t.BusyUntil(c.ID)+ticks, locked)
	t.changes++
	t.Schedule(c.Owner)
	return nil
}

// Release frees a channel at once and reschedules its owner.
func (t *Timeline) Release(c Channel) {
	delete(t.busy, c.ID)
	t.changes++
	t.Schedule(c.Owner)
}

// setBusy records the busy time. A lock left from busy time that has already ended is dropped; an
// active one stays unless this call sets it.
func (t *Timeline) setBusy(id kernel.UID, until Tick, locked bool) {
	old, ok := t.busy[id]
	t.busy[id] = busy{until: until, locked: locked || (ok && old.locked && old.until > t.now)}
}

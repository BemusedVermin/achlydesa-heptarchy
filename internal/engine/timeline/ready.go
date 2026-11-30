package timeline

import (
	"container/heap"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// entry is one agent's place on the timeline. Entries go stale when the agent's ready tick changes
// or it stops being an agent; the queue skips them by checking queued.
type entry struct {
	tick Tick
	uid  kernel.UID
}

// queue is a min-heap of entries ordered by (tick, uid).
type queue []entry

func (q queue) Len() int { return len(q) }
func (q queue) Less(i, j int) bool {
	if q[i].tick != q[j].tick {
		return q[i].tick < q[j].tick
	}
	return q[i].uid < q[j].uid
}
func (q queue) Swap(i, j int) { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)   { *q = append(*q, x.(entry)) }
func (q *queue) Pop() any {
	old := *q
	last := old[len(old)-1]
	*q = old[:len(old)-1]
	return last
}

// Due is the next step of the timeline: a landing, or agents ready to decide.
type Due struct {
	// Landing is the action to land, or 0.
	Landing PendingID
	// Ready lists the agents ready at At, in UID order. Until agents ready together decide together,
	// it holds only the first of them, already taken off the queue.
	Ready []kernel.UID
	At    Tick
}

// Next takes the earliest step: the first pending action if it lands no later than the first ready
// agent (landings go first at one tick), or else that agent.
func (t *Timeline) Next() (Due, bool) {
	if id, p, ok := t.first(); ok {
		if tick, ok := t.peek(); !ok || p.Lands <= tick {
			return Due{Landing: id, At: p.Lands}, true
		}
	}
	at, id, ok := t.pop()
	if !ok {
		return Due{}, false
	}
	return Due{Ready: []kernel.UID{id}, At: at}, true
}

// Schedule gives the agent a live entry at its ready tick, replacing any other. A parked agent is
// left alone.
func (t *Timeline) Schedule(id kernel.UID) {
	if t.parked[id] || !t.agents.IsAgent(id) {
		return
	}
	tick := t.agents.ReadyTick(id)
	if old, ok := t.queued[id]; ok && old == tick {
		return
	}
	t.queued[id] = tick
	heap.Push(&t.line, entry{tick: tick, uid: id})
}

// live reports whether e is still its agent's live entry.
func (t *Timeline) live(e entry) bool {
	tick, ok := t.queued[e.uid]
	return ok && tick == e.tick && !t.parked[e.uid] && t.agents.IsAgent(e.uid)
}

// pop removes and returns the agent with the earliest live entry (ties by UID). An entry whose ready
// tick has moved since it was queued is requeued rather than dropped.
func (t *Timeline) pop() (Tick, kernel.UID, bool) {
	for t.line.Len() > 0 {
		next := heap.Pop(&t.line).(entry)
		if !t.live(next) {
			continue
		}
		delete(t.queued, next.uid)
		if tick := t.agents.ReadyTick(next.uid); tick != next.tick {
			t.Schedule(next.uid)
			continue
		}
		delete(t.sleeping, next.uid)
		return next.tick, next.uid, true
	}
	return 0, 0, false
}

// peek is the tick of the earliest ready agent, discarding stale entries as pop does.
func (t *Timeline) peek() (Tick, bool) {
	for t.line.Len() > 0 {
		next := t.line[0]
		if !t.live(next) {
			heap.Pop(&t.line)
			continue
		}
		if tick := t.agents.ReadyTick(next.uid); tick != next.tick {
			heap.Pop(&t.line)
			delete(t.queued, next.uid)
			t.Schedule(next.uid)
			continue
		}
		return next.tick, true
	}
	return 0, false
}

// Current is the agent last made current, if any. Whether it can still decide is the caller's
// question.
func (t *Timeline) Current() (kernel.UID, bool) { return t.current, t.hasCurrent }

// SetCurrent makes the agent the one deciding now.
func (t *Timeline) SetCurrent(id kernel.UID) { t.current, t.hasCurrent = id, true }

// Waited records that the agent's last decision only waited, so other waiting agents don't wake
// for it.
func (t *Timeline) Waited(id kernel.UID) { t.sleeping[id] = true }

// Acted records that the agent's last decision did something.
func (t *Timeline) Acted(id kernel.UID) { delete(t.sleeping, id) }

// Touch counts a change made outside the channels, such as a new wait, and reschedules the agent.
func (t *Timeline) Touch(id kernel.UID) {
	t.changes++
	t.Schedule(id)
}

// NextOtherEntry is the tick of the earliest live entry that is not the agent's, but never before
// the next tick, so waiting always moves time on. Entries of agents whose last decision only waited
// are skipped, so agents that do nothing don't wake each other a tick at a time. With no other
// entry it is the next tick.
func (t *Timeline) NextOtherEntry(id kernel.UID) Tick {
	best := t.now + 1
	found := false
	for _, e := range t.line {
		if e.uid == id || t.sleeping[e.uid] || !t.live(e) {
			continue
		}
		if !found || e.tick < best {
			found, best = true, e.tick
		}
	}
	return max(best, t.now+1)
}

// Entries lists every agent's live entry, in heap order: the caller sorts them.
func (t *Timeline) Entries() []Entry {
	var out []Entry
	for _, e := range t.line {
		if t.live(e) {
			out = append(out, Entry{Tick: e.tick, UID: e.uid})
		}
	}
	return out
}

// Entry is an agent's place in the queue.
type Entry struct {
	Tick Tick
	UID  kernel.UID
}

// Park takes an agent off the timeline: it has no entry and nobody decides for it until Unpark,
// though its channels stay busy as they were.
func (t *Timeline) Park(id kernel.UID) {
	if t.parked[id] {
		return
	}
	t.parked[id] = true
	t.changes++
	delete(t.queued, id)
	delete(t.sleeping, id)
	if t.hasCurrent && t.current == id {
		t.hasCurrent = false
	}
}

// Unpark puts a parked agent back on the timeline at its ready tick.
func (t *Timeline) Unpark(id kernel.UID) {
	if !t.parked[id] {
		return
	}
	delete(t.parked, id)
	t.Schedule(id)
}

// Parked reports whether the agent is parked.
func (t *Timeline) Parked(id kernel.UID) bool { return t.parked[id] }

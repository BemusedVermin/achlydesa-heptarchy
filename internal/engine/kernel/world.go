package kernel

import "sync/atomic"

// World is the handle every component's state hangs off: the UID counter, the named random
// streams and the queue of events not yet taken. Whoever holds it is the one writer.
type World struct {
	RNG     *Streams
	nextUID atomic.Uint64
	queue   []Event
	queuing bool
}

// NewWorld returns a world whose random streams derive from seed and whose first UID is 1.
func NewWorld(seed uint64) *World {
	w := &World{RNG: NewStreams(seed)}
	w.nextUID.Store(1)
	return w
}

// NewUID returns the next unused UID: 1, 2, 3, ... Never reused. Safe for concurrent use.
func (w *World) NewUID() UID {
	return UID(w.nextUID.Add(1) - 1)
}

// NextUID returns the UID NewUID will hand out next, for saves.
func (w *World) NextUID() UID { return UID(w.nextUID.Load()) }

// SetNextUID sets the next UID, for loading saves.
func (w *World) SetNextUID(uid UID) { w.nextUID.Store(uint64(uid)) }

// Stream returns the named random stream, creating it on first use.
func (w *World) Stream(name string) *Stream { return w.RNG.Get(name) }

// Queue turns the event queue on or off. While it is off, Emit drops what it is given, so a world
// nothing listens to keeps no events. Turning it off empties it.
func (w *World) Queue(on bool) {
	w.queuing = on
	if !on {
		w.queue = nil
	}
}

// Queuing reports whether the event queue is on, so an emitter can skip building an event no one
// would take.
func (w *World) Queuing() bool { return w.queuing }

// Emit queues e for TakeEvents, in the order the writes that caused it happen.
func (w *World) Emit(e Event) {
	if w.queuing {
		w.queue = append(w.queue, e)
	}
}

// TakeEvents returns the queued events, first in first out, and empties the queue.
func (w *World) TakeEvents() []Event {
	events := w.queue
	w.queue = nil
	return events
}

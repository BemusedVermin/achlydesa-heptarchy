package kernel

import "sync/atomic"

// World is the handle every component's state hangs off: the UID counter and the named random
// streams. Whoever holds it is the one writer.
type World struct {
	RNG     *Streams
	nextUID atomic.Uint64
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

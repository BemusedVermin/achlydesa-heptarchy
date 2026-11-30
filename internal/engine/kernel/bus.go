package kernel

import (
	"fmt"
	"sync"
)

// MaxCascade is the most events one Drain may deliver before it gives up.
const MaxCascade = 10_000

type subscriber[W any] struct {
	name string
	fn   func(w W, e Event)
}

// Bus queues events and delivers them first in, first out, passing each subscriber the world W that
// Drain was given. It is separate from Ark's own event system, which reports ECS changes. Safe for
// concurrent use:
// the lock guards the queue and subscriber lists and is never held while a
// subscriber runs.
type Bus[W any] struct {
	mu          sync.Mutex
	draining    bool
	subscribers map[string][]subscriber[W]
	all         []subscriber[W]
	queue       []Event
	failure     error
}

// Fail records an error from a subscriber, which cannot return one. The drain in progress stops
// delivering after the current event and returns the first error recorded.
func (b *Bus[W]) Fail(err error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.failure == nil {
		b.failure = err
	}
}

// NewBus returns an empty bus.
func NewBus[W any]() *Bus[W] {
	return &Bus[W]{subscribers: make(map[string][]subscriber[W])}
}

// Subscribe registers fn for events of type E. name identifies the subscriber
// in diagnostics. Subscribers of one kind run in the order they subscribed.
func Subscribe[E Event, W any](b *Bus[W], name string, fn func(w W, e E)) {
	var zero E
	kind := zero.EventKind()
	b.mu.Lock()
	defer b.mu.Unlock()
	b.subscribers[kind] = append(b.subscribers[kind], subscriber[W]{
		name: name,
		fn: func(w W, e Event) {
			if typed, ok := e.(E); ok {
				fn(w, typed)
			}
		},
	})
}

// SubscribeAll registers fn for every event. It runs after the subscribers of the event's own
// kind, in the order the all-event subscribers subscribed. Games use it to build the message log.
func (b *Bus[W]) SubscribeAll(name string, fn func(w W, e Event)) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.all = append(b.all, subscriber[W]{name: name, fn: fn})
}

// Publish queues e for the next Drain.
func (b *Bus[W]) Publish(e Event) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.queue = append(b.queue, e)
}

// Drain delivers queued events, including ones published by subscribers during
// delivery, until the queue is empty. It returns every delivered event in
// delivery order, and an error once more than MaxCascade events are delivered
// in one drain. Events with no subscribers are still returned.
//
// Only one drain runs at a time. A call made while another is in progress (from
// another goroutine, or from a subscriber) returns nil, nil at once; the drain
// already running delivers the queued events.
func (b *Bus[W]) Drain(w W) ([]Event, error) {
	b.mu.Lock()
	if b.draining {
		b.mu.Unlock()
		return nil, nil
	}
	b.draining = true
	b.mu.Unlock()

	var delivered []Event
	for {
		b.mu.Lock()
		if b.failure != nil {
			err := b.failure
			b.failure, b.queue, b.draining = nil, nil, false
			b.mu.Unlock()
			return delivered, err
		}
		if len(b.queue) == 0 {
			b.queue = nil
			b.draining = false
			b.mu.Unlock()
			return delivered, nil
		}
		if len(delivered) >= MaxCascade {
			next := b.queue[0].EventKind()
			b.queue = nil
			b.draining = false
			b.mu.Unlock()
			return delivered, fmt.Errorf("kernel: event cascade exceeded %d events (next was %q)", MaxCascade, next)
		}
		e := b.queue[0]
		b.queue = b.queue[1:]
		// Append-only, so these snapshots stay valid
		subs := b.subscribers[e.EventKind()]
		all := b.all
		b.mu.Unlock()

		delivered = append(delivered, e)
		for _, sub := range subs {
			sub.fn(w, e)
		}
		for _, sub := range all {
			sub.fn(w, e)
		}
	}
}

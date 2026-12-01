package rules

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// Host is the world a rule acts on. A host that is only checking, not acting, refuses every verb
// with an error, so a check can never change the world.
type Host interface {
	// Get is the entity's value of a field, or nil when it has none: an int64, float64, bool,
	// string or kernel.Cell.
	Get(entity kernel.UID, field string) (any, error)
	Set(entity kernel.UID, field string, value any) error
	// Add adds delta to an integer field and returns the new value, clamped to the field's bounds.
	Add(entity kernel.UID, field string, delta int64) (int64, error)
	TargetOf(entity kernel.UID, relation string) (kernel.UID, bool, error)
	// SourcesOf lists, in UID order, the entities whose relation names entity as its target.
	SourcesOf(entity kernel.UID, relation string) ([]kernel.UID, error)
	Alive(entity kernel.UID) bool
	Position(entity kernel.UID) (kernel.Cell, bool)
	Space() *space.Space
	// Nearest is the placed entity carrying tag that is nearest from and within radius hexes of it,
	// the lowest UID among equals.
	Nearest(from kernel.Cell, tag string, radius int) (kernel.UID, bool, error)
	Delegate(entity kernel.UID, controller string) error
	Emit(event string, params map[string]any) error
	// Occupy, Extend, Release and CancelActions run the timing verbs of the same names, with
	// channels as entities.
	Occupy(channels []kernel.UID, ticks int64, locked bool) error
	Extend(channels []kernel.UID, ticks int64) error
	Release(channels []kernel.UID, count int) error
	CancelActions(entity kernel.UID) error
	Now() int64
	Stream(name string) *kernel.Stream
	// Extra runs a host builtin named in [Compile]'s extras.
	Extra(name string, args []any) (any, error)
	// Checking reports whether the rule runs only to check, so its verbs must refuse.
	Checking() bool
}

package timeline

import (
	"errors"
	"fmt"
	"slices"
	"sync"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// Cadence says when a system runs.
type Cadence uint8

const (
	// EachStep systems run after every step of the timeline: a landing or a decision.
	EachStep Cadence = iota
	// EachPhase systems run as each phase of the calendar starts.
	EachPhase
	// EachDay systems run as each day starts, after that boundary's phase systems.
	EachDay
	cadenceCount
)

// System is one unit of work run on a cadence, over a world of type W.
type System[W any] struct {
	// Name is unique, "<package>.<what>", e.g. "agents.think".
	Name    string
	Cadence Cadence
	// After names systems of the same cadence that must run first.
	After []string
	Run   func(w W) error
}

// Systems holds the registered systems and, once frozen, their run order. Safe for concurrent use;
// the lock is never held while a system runs.
type Systems[W any] struct {
	mu      sync.RWMutex
	systems map[string]System[W]
	order   [cadenceCount][]string
	frozen  bool
	settle  func(W) error
}

// NewSystems returns an empty, unfrozen registry. settle runs after each system, so what a system
// set off (the world's queued events) is handled before the next one starts.
func NewSystems[W any](settle func(W) error) *Systems[W] {
	return &Systems[W]{systems: map[string]System[W]{}, settle: settle}
}

// Register adds a system. It fails on a duplicate name, an unknown cadence, a missing Run, or after
// Freeze.
func (s *Systems[W]) Register(sys System[W]) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch {
	case s.frozen:
		return fmt.Errorf("timeline: register system %q after freeze", sys.Name)
	case sys.Cadence >= cadenceCount:
		return fmt.Errorf("timeline: system %q has invalid cadence %d", sys.Name, sys.Cadence)
	case sys.Run == nil:
		return fmt.Errorf("timeline: system %q has no Run func", sys.Name)
	}
	if _, dup := s.systems[sys.Name]; dup {
		return fmt.Errorf("timeline: duplicate system %q", sys.Name)
	}
	s.systems[sys.Name] = sys
	return nil
}

// Freeze sorts each cadence on After, breaking ties by name. It fails on an unknown After name, an
// After naming a system of another cadence, or a cycle.
func (s *Systems[W]) Freeze() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	var perCadence [cadenceCount][]kernel.Named
	for _, sys := range s.systems {
		for _, dep := range sys.After {
			other, ok := s.systems[dep]
			if ok && other.Cadence != sys.Cadence {
				return fmt.Errorf("timeline: system %q (cadence %d) runs after %q of another cadence (%d)",
					sys.Name, sys.Cadence, dep, other.Cadence)
			}
		}
		perCadence[sys.Cadence] = append(perCadence[sys.Cadence], kernel.Named{Name: sys.Name, After: sys.After})
	}
	var order [cadenceCount][]string
	for cadence := range perCadence {
		sorted, err := kernel.SortByAfter("system", perCadence[cadence])
		if err != nil {
			return fmt.Errorf("timeline: %w", err)
		}
		order[cadence] = sorted
	}
	s.order = order
	s.frozen = true
	return nil
}

// Order returns the names of cadence c's systems in run order. Empty before Freeze.
func (s *Systems[W]) Order(c Cadence) []string {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if c >= cadenceCount {
		return nil
	}
	return slices.Clone(s.order[c])
}

// Run runs every system of cadence c in order, settling after each, and stops at the first error.
// It fails before Freeze.
func (s *Systems[W]) Run(w W, c Cadence) error {
	s.mu.RLock()
	if !s.frozen {
		s.mu.RUnlock()
		return errors.New("timeline: run systems before freeze")
	}
	if c >= cadenceCount {
		s.mu.RUnlock()
		return fmt.Errorf("timeline: invalid cadence %d", c)
	}
	// After Freeze nothing changes, so the order is safe to use unlocked.
	order := s.order[c]
	systems := s.systems
	s.mu.RUnlock()

	for _, name := range order {
		if err := systems[name].Run(w); err != nil {
			return fmt.Errorf("timeline: system %q: %w", name, err)
		}
		if err := s.settle(w); err != nil {
			return fmt.Errorf("timeline: after system %q: %w", name, err)
		}
	}
	return nil
}

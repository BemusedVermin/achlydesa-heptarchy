package timeline

import (
	"slices"
	"sort"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// Calendar maps ticks onto the phases and days content declares. It holds no time itself.
type Calendar struct {
	phases []registry.Phase
	// starts[i] is the tick within a day at which phase i begins.
	starts   []Tick
	dayTicks Tick
}

// NewCalendar returns the calendar of cal, which must be valid (the registry checks it).
func NewCalendar(cal registry.Calendar) *Calendar {
	c := &Calendar{phases: slices.Clone(cal.Phases), starts: make([]Tick, len(cal.Phases))}
	for i, phase := range cal.Phases {
		c.starts[i] = c.dayTicks
		c.dayTicks += Tick(phase.Ticks)
	}
	return c
}

// Phases lists the day's phases in order.
func (c *Calendar) Phases() []registry.Phase { return c.phases }

// Day is the day number at tick at, counting from 1.
func (c *Calendar) Day(at Tick) int { return int(at/c.dayTicks) + 1 }

// Phase is the index into Phases of the phase at tick at.
func (c *Calendar) Phase(at Tick) int {
	inDay := at % c.dayTicks
	return sort.Search(len(c.starts), func(i int) bool { return c.starts[i] > inDay }) - 1
}

// TickInPhase is how many ticks into its phase tick at is.
func (c *Calendar) TickInPhase(at Tick) Tick { return at%c.dayTicks - c.starts[c.Phase(at)] }

// PhaseTicks is how long the phase at index phase lasts.
func (c *Calendar) PhaseTicks(phase int) Tick { return Tick(c.phases[phase].Ticks) }

// NextPhase is the tick at which the phase after the one at tick at starts.
func (c *Calendar) NextPhase(at Tick) Tick { return at - c.TickInPhase(at) + c.PhaseTicks(c.Phase(at)) }

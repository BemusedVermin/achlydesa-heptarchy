package timeline

import (
	"errors"
	"fmt"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// Tick is the unit of time.
type Tick int64

// Agents is what the timeline asks of whoever decides for the agents.
type Agents interface {
	// IsAgent reports whether the entity exists and may be on the timeline.
	IsAgent(id kernel.UID) bool
	// ReadyTick is the earliest tick the agent can decide at, never before Now.
	ReadyTick(id kernel.UID) Tick
}

// Entities is what the timeline reads of the entities to find their channels.
type Entities interface {
	// Sources lists, in UID order, the entities whose relation points at target.
	Sources(target kernel.UID, relation registry.RelationID) []kernel.UID
	// Tags lists the entity's own tags, such as a part's slot.
	Tags(id kernel.UID) []string
	// Grants lists the kinds of what the entity grants, in order.
	Grants(id kernel.UID) []string
}

// Boundary is a cadence boundary that Advance crosses.
type Boundary struct {
	At      Tick
	Cadence Cadence
	Day     int
	// Phase is the index into the calendar's phases of the phase starting.
	Phase int
}

// Timeline is the world's time. Only the world's one writer uses it.
type Timeline struct {
	now      Tick
	calendar *Calendar
	channels registry.ChannelsDef
	// relation is channels.Relation, resolved against the content's schema.
	relation registry.RelationID
	agents   Agents
	entities Entities
	busy     map[kernel.UID]busy
	pending  map[PendingID]Pending
	// seq is the last sequence number handed out.
	seq    uint64
	parked map[kernel.UID]bool
	line   queue
	// queued is the tick of each agent's one live entry.
	queued map[kernel.UID]Tick
	// sleeping holds the agents whose last decision only waited.
	sleeping   map[kernel.UID]bool
	current    kernel.UID
	hasCurrent bool
	stepDue    bool
	changes    int64
}

// New returns a timeline at tick 0 with no calendar; set one before advancing.
func New() *Timeline {
	return &Timeline{
		busy:     map[kernel.UID]busy{},
		pending:  map[PendingID]Pending{},
		parked:   map[kernel.UID]bool{},
		queued:   map[kernel.UID]Tick{},
		sleeping: map[kernel.UID]bool{},
	}
}

// Attach tells the timeline how to read the agents and the entities. Call it before scheduling.
func (t *Timeline) Attach(agents Agents, entities Entities) { t.agents, t.entities = agents, entities }

// SetContent replaces the calendar and the channels declaration, resolving its relation against the
// schema, as when content is swapped. Ticks keep their meaning, but a new day length moves where
// days and phases fall. It fails, changing nothing, when the schema declares no such relation.
func (t *Timeline) SetContent(cal registry.Calendar, channels registry.ChannelsDef, schema *registry.Schema) error {
	relation, ok := schema.RelationID(channels.Relation)
	if !ok {
		return fmt.Errorf("timeline: channels.relation %q is no relation the schema declares", channels.Relation)
	}
	t.calendar, t.channels, t.relation = NewCalendar(cal), channels, relation
	return nil
}

// Now is the current tick.
func (t *Timeline) Now() Tick { return t.now }

// Calendar is the calendar the content declares.
func (t *Timeline) Calendar() *Calendar { return t.calendar }

// Advance moves time forward by ticks. At each boundary crossed, in order, it sets Now to the
// boundary and calls cross for the phase starting, then for the day when the phase starts one.
func (t *Timeline) Advance(ticks Tick, cross func(Boundary) error) error {
	if ticks < 0 {
		return fmt.Errorf("timeline: cannot advance by %d ticks", ticks)
	}
	if t.calendar == nil {
		return errors.New("timeline: advance with no calendar")
	}
	end := t.now + ticks
	phase := t.calendar.Phase(t.now)
	for boundary := t.calendar.NextPhase(t.now); boundary <= end; boundary += t.calendar.PhaseTicks(phase) {
		phase = (phase + 1) % len(t.calendar.phases)
		t.now = boundary
		day := t.calendar.Day(boundary)
		if err := cross(Boundary{At: boundary, Cadence: EachPhase, Day: day, Phase: phase}); err != nil {
			return err
		}
		if phase != 0 {
			continue
		}
		if err := cross(Boundary{At: boundary, Cadence: EachDay, Day: day, Phase: phase}); err != nil {
			return err
		}
	}
	t.now = end
	return nil
}

// Warp sets Now without crossing any boundary between, so no cadence fires: for loading a saved
// world and for tests.
func (t *Timeline) Warp(now Tick) { t.now = now }

// Changes counts what agents did to the timeline: channels occupied, extended or released, waits
// and parking. A controller that leaves it unchanged did nothing.
func (t *Timeline) Changes() int64 { return t.changes }

// StepDue reports that the last step has not had its EachStep systems run yet.
func (t *Timeline) StepDue() bool { return t.stepDue }

// SetStepDue records whether the last step's EachStep systems are still to run.
func (t *Timeline) SetStepDue(due bool) { t.stepDue = due }

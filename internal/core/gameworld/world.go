package gameworld

import (
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/hexmap"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// System is one unit of simulation work run on one of the timeline's cadences.
type System = timeline.System[*World]

// World is the whole simulation: the kernel's world handle, the timeline, the Ark ECS world, and
// the registries every package plugs into.
type World struct {
	*kernel.World
	ECS      *ecs.World
	Bus      *kernel.Bus[*World]
	Time     *timeline.Timeline
	Systems  *timeline.Systems[*World]
	Commands *Commands
	Views    *Views
	Codec    *api.Codec
	// Map is the world's cells: nil until explore builds it from content.
	Map *hexmap.Map
	// Content is the loaded content; game.New sets it.
	Content *content.Registry
	// ExportCount is how many exports have begun, and NextExportDay the day of the next one (0
	// until the first is scheduled). Only explore writes them.
	ExportCount   int
	NextExportDay int
	// Spawning state belongs to the world's one writer, like the ECS.
	maps     *mappers
	spawners []Spawner
	byUID    map[api.UID]ecs.Entity
}

// NewWorld returns an empty world whose random streams derive from seed.
func NewWorld(seed uint64) *World {
	w := &World{
		World:    kernel.NewWorld(seed),
		ECS:      ecs.NewWorld(),
		Bus:      kernel.NewBus[*World](),
		Time:     timeline.New(),
		Systems:  timeline.NewSystems(drain),
		Commands: NewCommands(),
		Views:    NewViews(),
		Codec:    api.NewCodec(),
	}
	comp.Register(w.ECS)
	w.maps = newMappers(w.ECS)
	w.byUID = map[api.UID]ecs.Entity{}
	w.registerCoreSpawners()
	return w
}

func drain(w *World) error {
	_, err := w.Bus.Drain(w)
	return err
}

// Now is the timeline's current tick.
func (w *World) Now() int64 { return int64(w.Time.Now()) }

// Warp sets the tick without crossing any boundary between, so no cadence fires: for tests.
func (w *World) Warp(now int64) { w.Time.Warp(timeline.Tick(now)) }

// Advance moves time forward by ticks. At each phase the calendar starts it publishes PhaseStarted
// and runs the EachPhase systems; when that phase also starts a day, it then publishes DayStarted
// and runs the EachDay systems.
func (w *World) Advance(ticks int64) error {
	return w.Time.Advance(timeline.Tick(ticks), func(b timeline.Boundary) error {
		if b.Cadence == timeline.EachDay {
			w.Bus.Publish(api.DayStarted{Day: b.Day})
			if err := drain(w); err != nil {
				return fmt.Errorf("gameworld: day %d: %w", b.Day, err)
			}
		} else {
			phase := w.Time.Calendar().Phases()[b.Phase].ID
			w.Bus.Publish(api.PhaseStarted{Day: b.Day, Phase: phase})
			if err := drain(w); err != nil {
				return fmt.Errorf("gameworld: phase %q: %w", phase, err)
			}
		}
		if err := w.Systems.Run(w, b.Cadence); err != nil {
			return fmt.Errorf("gameworld: cadence systems: %w", err)
		}
		return nil
	})
}

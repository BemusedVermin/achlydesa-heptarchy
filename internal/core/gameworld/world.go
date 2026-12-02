package gameworld

import (
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/observe"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// System is one unit of simulation work run on one of the timeline's cadences.
type System = timeline.System[*World]

// World is the whole simulation: the kernel's world handle, the timeline, the Ark ECS world, and
// the registries every package plugs into.
type World struct {
	*kernel.World
	ECS       *ecs.World
	Bus       *kernel.Bus[*World]
	Time      *timeline.Timeline
	Systems   *timeline.Systems[*World]
	Commands  *Commands
	Views     *Views
	Codec     *api.Codec
	generated *gen.Source
	// space is the world's cells and positions. It has no cells until BuildSpace.
	space   *space.Space
	observe *observe.Observe
	// Content is the loaded content; game.New sets it.
	Content *content.Registry
	// Epoch is how many exports have begun, and NextExportDay the day of the next one (0
	// until the first is scheduled). Only explore writes them.
	Epoch         int
	NextExportDay int
	// Spawning state belongs to the world's one writer, like the ECS.
	maps     *mappers
	spawners []Spawner
	// store holds the declared state, laid out by lib's content: use Store and Lib.
	store *store.Store
	lib   Lib
	// byUID and uids link UIDs and Ark entities both ways; uids is indexed by the entity's ID.
	byUID map[api.UID]ecs.Entity
	uids  []api.UID
}

// Space returns the world's cells and positions. Before BuildSpace it has positions but no cells
// ([space.Space.HasCells]). Every change to a cell or a position goes through its methods.
func (w *World) Space() *space.Space { return w.space }

// BuildSpace replaces the world's cells with ones loaded from src on first use, keeping every
// position. The space resolves terrain, move and sight profile IDs through the world's content.
func (w *World) BuildSpace(src space.Source, topo space.Topology) *space.Space {
	w.space.Reset(src, topo)
	return w.space
}

// Position is the cell the entity is in.
func (w *World) Position(e ecs.Entity) (api.Cell, bool) {
	return w.space.Position(w.UIDOf(e))
}

// Place puts the entity at a cell through the space, which fails for an entity with no UID.
func (w *World) Place(e ecs.Entity, at api.Cell) error {
	return w.space.Place(w.UIDOf(e), at)
}

// Unplace takes the entity out of space.
func (w *World) Unplace(e ecs.Entity) {
	w.space.Remove(w.UIDOf(e))
}

// catalog resolves the space's IDs through the world's content as it is at each call, so a content
// reload reaches the space.
type catalog struct{ w *World }

func (c catalog) TerrainOf(id api.ContentID) (space.Terrain, bool) {
	t, ok := c.w.Content.Terrain(id)
	if !ok {
		return space.Terrain{}, false
	}
	return space.Terrain{ID: id, Solid: t.Solid, Opaque: t.Opaque}, true
}

func (c catalog) MoveOf(id api.ContentID) (space.MoveProfile, bool) { return c.w.Content.Move(id) }

func (c catalog) SightOf(id api.ContentID) (space.SightProfile, bool) { return c.w.Content.Sight(id) }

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
	w.space = space.New(nil, space.Prisms{}, catalog{w})
	w.observe = observe.New(observeSource{w})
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

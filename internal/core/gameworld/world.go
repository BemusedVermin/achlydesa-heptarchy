package gameworld

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// World is the whole simulation: the kernel's world handle, the Ark ECS world, and the registries
// every package plugs into.
type World struct {
	*kernel.World
	ECS      *ecs.World
	Bus      *kernel.Bus[*World]
	Systems  *Scheduler
	Commands *Commands
	Views    *Views
	Codec    *api.Codec
	// space is the world's cells: nil until BuildSpace.
	space *space.Space
	// Content is the loaded content; game.New sets it.
	Content *content.Registry
	// Now is the current tick; only clock writes it.
	Now int64
	// ExportCount is how many exports have begun, and NextExportDay the day of the next one (0
	// until the clock schedules the first). Only clock writes them.
	ExportCount   int
	NextExportDay int
	// Spawning state belongs to the world's one writer, like the ECS.
	maps     *mappers
	spawners []Spawner
	byUID    map[api.UID]ecs.Entity
}

// Space returns the world's cells, or nil when content has built none. Every change to a cell goes
// through its methods.
func (w *World) Space() *space.Space { return w.space }

// BuildSpace replaces the world's cells with a space that loads chunks from src on first use and
// resolves terrain and move profile IDs through the world's content.
func (w *World) BuildSpace(src space.Source, topo space.Topology) *space.Space {
	w.space = space.New(src, topo, catalog{w})
	return w.space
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

// NewWorld returns an empty world whose random streams derive from seed.
func NewWorld(seed uint64) *World {
	w := &World{
		World:    kernel.NewWorld(seed),
		ECS:      ecs.NewWorld(),
		Bus:      kernel.NewBus[*World](),
		Systems:  NewScheduler(),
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

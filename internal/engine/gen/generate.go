package gen

import (
	"fmt"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// EngineStages returns a registry of every stage the engine supplies.
func EngineStages() (*Stages, error) {
	stages := NewStages()
	for _, register := range []func(*Stages) error{RegisterCaves, RegisterJoin, RegisterSinks, RegisterVerify} {
		if err := register(stages); err != nil {
			return nil, err
		}
	}
	return stages, nil
}

// NewSource generates the content's world at the seed and epoch: the [World] of places, settlements
// and landmarks, with the pocket laid over it, and the world's geography's stages run around them.
// With no geography the fixed layer is the whole world. Content with no world has none: NewSource
// returns nil.
func NewSource(reg *registry.Registry, seed uint64, epoch int, pocket Pocket) (*Source, error) {
	if reg.World() == (registry.WorldDef{}) {
		return nil, nil
	}
	world, err := NewWorld(reg, seed)
	if err != nil {
		return nil, fmt.Errorf("gen: world: %w", err)
	}
	return newSource(reg, world, seed, epoch, pocket)
}

// Regenerate returns the source of the same world at another epoch, with the pocket laid over it.
func (s *Source) Regenerate(reg *registry.Registry, epoch int, pocket Pocket) (*Source, error) {
	return newSource(reg, s.world, s.seed, epoch, pocket)
}

func newSource(reg *registry.Registry, world *World, seed uint64, epoch int, pocket Pocket) (*Source, error) {
	var fixed Fixed = world
	var kept *Kept
	if len(pocket.Chunks) > 0 {
		var err error
		if kept, err = pocket.keep(reg, world); err != nil {
			return nil, fmt.Errorf("gen: world: %w", err)
		}
		fixed = kept
	}
	def := reg.World()
	if def.Geography == "" {
		return &Source{seed: seed, bounds: world.Bounds(), fixed: fixed, world: world, kept: kept}, nil
	}
	stages, err := EngineStages()
	if err != nil {
		return nil, err
	}
	if err := stages.Validate(reg); err != nil {
		return nil, fmt.Errorf("gen: world: %w", err)
	}
	geography, ok := reg.Geography(def.Geography)
	if !ok {
		return nil, fmt.Errorf("gen: world: unknown geography %q", def.Geography)
	}
	open, err := Terrain(reg, def.Open)
	if err != nil {
		return nil, fmt.Errorf("gen: world: open: %w", err)
	}
	at := uint64(max(epoch, 0))
	decay, err := NewDecay(reg, def.Geography, at, world.Bounds())
	if err != nil {
		return nil, fmt.Errorf("gen: world: %w", err)
	}
	src, err := Compose(Config{
		Seed:      seed,
		Epoch:     at,
		Decay:     decay,
		Bounds:    world.Bounds(),
		Geography: geography,
		Stages:    stages,
		Fixed:     fixed,
		Open:      open,
	})
	if err != nil {
		return nil, fmt.Errorf("gen: world: %w", err)
	}
	src.world, src.kept = world, kept
	return src, nil
}

// World is the fixed layer the source was built on: its marks, place spawns, landmarks, bounds and
// edge. It is nil for a composed source.
func (s *Source) World() *World { return s.world }

// Covers reports whether the cell is fixed ground: a place's, a stamped piece's, or the pocket's.
func (s *Source) Covers(cell kernel.Cell) bool { return s.fixed.Covers(cell) }

// InPocket reports whether the cell's chunk is one the pocket kept.
func (s *Source) InPocket(cell kernel.Cell) bool { return s.kept != nil && s.kept.Holds(cell) }

// Pocket returns the pocket the source was built with: the zero Pocket for none, or for a nil source.
func (s *Source) Pocket() Pocket {
	if s == nil || s.kept == nil {
		return Pocket{}
	}
	return s.kept.Pocket()
}

// PocketKeys lists the pocket's chunks, sorted by [space.CompareKeys].
func (s *Source) PocketKeys() []space.ChunkKey {
	if s.kept == nil {
		return nil
	}
	return s.kept.Keys()
}

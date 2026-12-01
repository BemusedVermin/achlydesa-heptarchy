package gen

import (
	"errors"
	"fmt"
	"runtime"
	"slices"
	"sync"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// Spawn is a body a place or a chunk starts with: a template and the cell it stands in.
type Spawn struct {
	Cell     kernel.Cell
	Template kernel.ContentID
	// Planner names the planner the generator picked for this individual, or is empty for the template's own.
	Planner string
}

// Epoch is how many times the source's ground has been regenerated: the epoch it generates for.
func (s *Source) Epoch() uint64 { return s.epoch }

// Spawns lists the bodies the chunk starts with, in depth, R, Q order. A cell holds one at most, and only
// an open cell with solid ground below, outside every fixed place.
//
// Each such cell draws once. Of the geography's spawn entries whose depth band holds the cell, an entry with
// weight w and density d takes the share w*d/W of the draw, where W is the sum of those entries' weights;
// what the entries leave of it is no body. It is a pure function of the seed, epoch and chunk key.
func (s *Source) Spawns(key space.ChunkKey) ([]Spawn, error) {
	if len(s.spawns) == 0 || !s.touchesBounds(key) {
		return nil, nil
	}
	ground := &groundReader{source: s, chunks: map[space.ChunkKey]*space.Chunk{}}
	gen := s.streams.Derived("procgen", s.salt(key, len(s.stages), PopulateName))
	origin := key.Origin()
	var spawns []Spawn
	for depth := range space.ChunkSize {
		for r := range space.ChunkSize {
			for q := range space.ChunkSize {
				cell := kernel.Cell{
					Hex:   kernel.Hex{Q: origin.Hex.Q + q, R: origin.Hex.R + r},
					Depth: origin.Depth + depth,
				}
				if !s.bounds.Contains(cell) || s.fixed.Covers(cell) {
					continue
				}
				entries, total := s.spawnsAt(cell.Depth)
				if len(entries) == 0 {
					continue
				}
				standable, err := ground.standable(cell)
				if err != nil {
					return nil, err
				}
				if !standable {
					continue
				}
				pick := gen.Float64() * total
				for _, entry := range entries {
					share := entry.Weight * entry.Density
					if pick < share {
						spawn := Spawn{Cell: cell, Template: entry.Template}
						if entry.Mind != nil && gen.Float64() < entry.Mind.Chance {
							spawn.Planner = entry.Mind.Planner
						}
						spawns = append(spawns, spawn)
						break
					}
					pick -= share
				}
			}
		}
	}
	return spawns, nil
}

// AllSpawns lists the bodies of every chunk in the bounds, in chunk key order. Chunks are populated on
// several goroutines and each is a pure function of its key, so the number of workers never changes the result.
func (s *Source) AllSpawns(workers int) ([]Spawn, error) {
	if len(s.spawns) == 0 {
		return nil, nil
	}
	keys := boundsChunks(s.bounds)
	if workers <= 0 {
		workers = runtime.GOMAXPROCS(0)
	}
	workers = max(1, min(workers, len(keys)))
	results := make([][]Spawn, len(keys))
	errs := make([]error, workers)
	var wg sync.WaitGroup
	for i := range workers {
		from, to := i*len(keys)/workers, (i+1)*len(keys)/workers
		wg.Go(func() {
			for j, key := range keys[from:to] {
				spawns, err := s.Spawns(key)
				if err != nil {
					errs[i] = err
					return
				}
				results[from+j] = spawns
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return nil, err
	}
	return slices.Concat(results...), nil
}

// PopulateName names the stream a chunk's spawns are drawn from.
const PopulateName = "populate"

// spawnsAt lists the entries that apply at the depth and the sum of their weights.
func (s *Source) spawnsAt(depth int) ([]registry.GeographySpawn, float64) {
	var entries []registry.GeographySpawn
	var total float64
	for _, entry := range s.spawns {
		if depth >= entry.MinDepth && depth <= entry.MaxDepth {
			entries = append(entries, entry)
			total += entry.Weight
		}
	}
	return entries, total
}

type groundReader struct {
	source *Source
	chunks map[space.ChunkKey]*space.Chunk
}

func (g *groundReader) terrain(cell kernel.Cell) (space.Terrain, error) {
	key := space.KeyOf(cell)
	chunk, ok := g.chunks[key]
	if !ok {
		var err error
		if chunk, err = g.source.Chunk(key); err != nil {
			return space.Terrain{}, fmt.Errorf("gen: populate: %w", err)
		}
		g.chunks[key] = chunk
	}
	origin := key.Origin()
	return chunk.Get(cell.Hex.Q-origin.Hex.Q, cell.Hex.R-origin.Hex.R, cell.Depth-origin.Depth), nil
}

// standable reports whether the cell is open and the cell below is solid, as the map defines it; ground
// below the bounds counts as solid, like the edge.
func (g *groundReader) standable(cell kernel.Cell) (bool, error) {
	here, err := g.terrain(cell)
	if err != nil || here.Solid {
		return false, err
	}
	below := space.Prisms{}.Below(cell).Cell
	if !g.source.bounds.Contains(below) {
		return true, nil
	}
	floor, err := g.terrain(below)
	return floor.Solid, err
}

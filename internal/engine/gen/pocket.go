package gen

import (
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// pocketPlace names the pocket's footprint among the fixed places.
const pocketPlace kernel.ContentID = "pocket"

// Kept is a fixed layer with a pocket added: whole chunks kept as they were before the ground was
// regenerated, joined to the new ground through a few openings.
type Kept struct {
	Fixed
	chunks    map[space.ChunkKey]*space.Chunk
	footprint space.Footprint
}

// Chunk implements [space.Source]. A pocket chunk is shared and must only be read.
func (k *Kept) Chunk(key space.ChunkKey) (*space.Chunk, error) {
	if chunk, ok := k.chunks[key]; ok {
		return chunk, nil
	}
	return k.Fixed.Chunk(key)
}

// Covers implements [Fixed].
func (k *Kept) Covers(cell kernel.Cell) bool {
	return k.Holds(cell) || k.Fixed.Covers(cell)
}

// Holds reports whether the cell's chunk is one of the pocket's.
func (k *Kept) Holds(cell kernel.Cell) bool {
	_, ok := k.chunks[space.KeyOf(cell)]
	return ok
}

// Places implements [Fixed]. A place's opening walled in by the pocket is left out: the pocket
// keeps the ground that joined it, and the pocket's own openings join that ground to the new deep.
func (k *Kept) Places() []space.Footprint {
	places := k.Fixed.Places()
	out := make([]space.Footprint, 0, len(places)+1)
	for _, place := range places {
		place.Openings = slices.DeleteFunc(slices.Clone(place.Openings), k.walledIn)
		out = append(out, place)
	}
	return append(out, k.footprint)
}

// walledIn reports whether every neighbour of the cell is the pocket's or a place's.
func (k *Kept) walledIn(cell kernel.Cell) bool {
	for dir := range kernel.Dir(kernel.DirCount) {
		if !k.Covers(space.Prisms{}.Neighbor(cell, dir).Cell) {
			return false
		}
	}
	return true
}

// Keys lists the pocket's chunks, sorted by [space.CompareKeys].
func (k *Kept) Keys() []space.ChunkKey {
	keys := slices.Collect(maps.Keys(k.chunks))
	slices.SortFunc(keys, space.CompareKeys)
	return keys
}

// Openings lists the pocket's ways out to the new ground, in cell order.
func (k *Kept) Openings() []kernel.Cell { return slices.Clone(k.footprint.Openings) }

// Pocket is the pocket of a [Kept] layer as plain data, so a save can keep it. The zero Pocket keeps
// nothing.
type Pocket struct {
	Chunks   []PocketChunk
	Openings []kernel.Cell
}

// PocketChunk is one pocket chunk: its terrain in slot order as runs.
type PocketChunk struct {
	Key  space.ChunkKey
	Runs []PocketRun
}

// PocketRun is Count consecutive slots of one terrain.
type PocketRun struct {
	Terrain kernel.ContentID
	Count   int
}

// slotCoords is the local coordinates of a slot, the inverse of the chunk's own indexing.
func slotCoords(slot int) (q, r, depth int) {
	return slot % space.ChunkSize, slot / space.ChunkSize % space.ChunkSize, slot / (space.ChunkSize * space.ChunkSize)
}

// Pocket returns the pocket as plain data, chunks in key order.
func (k *Kept) Pocket() Pocket {
	out := Pocket{Openings: slices.Clone(k.footprint.Openings)}
	for _, key := range k.Keys() {
		chunk := k.chunks[key]
		saved := PocketChunk{Key: key}
		for slot := range space.ChunkCells {
			q, r, depth := slotCoords(slot)
			id := chunk.Get(q, r, depth).ID
			if last := len(saved.Runs) - 1; last >= 0 && saved.Runs[last].Terrain == id {
				saved.Runs[last].Count++
			} else {
				saved.Runs = append(saved.Runs, PocketRun{Terrain: id, Count: 1})
			}
		}
		out.Chunks = append(out.Chunks, saved)
	}
	return out
}

// keep lays the pocket over base, resolving terrain from content.
func (p Pocket) keep(reg *registry.Registry, base Fixed) (*Kept, error) {
	kept := &Kept{
		Fixed:     base,
		chunks:    make(map[space.ChunkKey]*space.Chunk, len(p.Chunks)),
		footprint: space.Footprint{Place: pocketPlace, Openings: slices.Clone(p.Openings)},
	}
	for _, saved := range p.Chunks {
		if len(saved.Runs) == 0 {
			return nil, fmt.Errorf("pocket chunk %v has no cells", saved.Key)
		}
		fill, err := Terrain(reg, saved.Runs[0].Terrain)
		if err != nil {
			return nil, fmt.Errorf("pocket chunk %v: %w", saved.Key, err)
		}
		chunk := space.NewChunk(fill)
		slot := 0
		for _, run := range saved.Runs {
			t, err := Terrain(reg, run.Terrain)
			if err != nil {
				return nil, fmt.Errorf("pocket chunk %v: %w", saved.Key, err)
			}
			for range run.Count {
				if slot >= space.ChunkCells {
					return nil, fmt.Errorf("pocket chunk %v has more than %d cells", saved.Key, space.ChunkCells)
				}
				q, r, depth := slotCoords(slot)
				chunk.Set(q, r, depth, t)
				slot++
			}
		}
		if slot != space.ChunkCells {
			return nil, fmt.Errorf("pocket chunk %v has %d cells, want %d", saved.Key, slot, space.ChunkCells)
		}
		kept.chunks[saved.Key] = chunk
	}
	return kept, nil
}

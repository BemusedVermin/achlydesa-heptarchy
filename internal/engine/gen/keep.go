package gen

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// KeepAround lays over base a pocket of the chunks of sp within radius chunks of any cell of around,
// as sp shows them now, edits included. Its openings are up to exits of the cells that border new
// ground and that a body stepping by move reaches from around without leaving the pocket, spread
// evenly along them in cell order. It also returns every cell so reached, in cell order. It only
// reads sp.
func KeepAround(
	sp *space.Space, base *World, around []kernel.Cell, move kernel.ContentID, radius, exits int,
) (*Kept, []kernel.Cell, error) {
	pocket := pocketKeys(around, radius)
	kept := &Kept{Fixed: base, chunks: make(map[space.ChunkKey]*space.Chunk, len(pocket))}
	for _, key := range pocket {
		chunk, err := snapshot(sp, key)
		if err != nil {
			return nil, nil, err
		}
		kept.chunks[key] = chunk
	}
	openings, reached, err := pocketExits(sp, kept, base.Bounds(), around, move, exits)
	if err != nil {
		return nil, nil, err
	}
	kept.footprint = space.Footprint{Place: pocketPlace, Openings: openings}
	return kept, reached, nil
}

// Tunnel finds the shortest line of cells on one level from reached to a cell bordering new ground,
// over cells with solid ground below. It returns the cells to open, from the far end back, and the
// terrain to open them with: that of the first reached cell. It only reads sp.
func Tunnel(
	sp *space.Space,
	kept *Kept,
	bounds space.Bounds,
	reached []kernel.Cell,
) ([]kernel.Cell, kernel.ContentID, error) {
	if len(reached) == 0 {
		return nil, "", errors.New("no ground to cut a tunnel from")
	}
	topo := space.Prisms{}
	open, err := sp.TerrainAt(reached[0])
	if err != nil {
		return nil, "", err
	}
	parent := make(map[kernel.Cell]kernel.Cell, len(reached))
	for _, at := range reached {
		parent[at] = at
	}
	frontier := slices.Clone(reached)
	for len(frontier) > 0 {
		cell := frontier[0]
		frontier = frontier[1:]
		for dir := range kernel.Dir(kernel.DirCount) {
			next := topo.Neighbor(cell, dir).Cell
			if !bounds.Contains(next) {
				continue
			}
			if !kept.Covers(next) {
				if parent[cell] == cell {
					continue
				}
				var line []kernel.Cell
				for at := cell; parent[at] != at; at = parent[at] {
					line = append(line, at)
				}
				return line, open.ID, nil
			}
			if _, seen := parent[next]; seen {
				continue
			}
			floor, err := sp.TerrainAt(topo.Below(next).Cell)
			if err != nil {
				return nil, "", err
			}
			if floor.Solid {
				parent[next] = cell
				frontier = append(frontier, next)
			}
		}
	}
	return nil, "", fmt.Errorf("no tunnel from %v reaches new ground", reached[0])
}

// pocketKeys lists the chunks within radius chunks of any cell, sorted.
func pocketKeys(around []kernel.Cell, radius int) []space.ChunkKey {
	set := map[space.ChunkKey]bool{}
	for _, at := range around {
		home := space.KeyOf(at)
		for depth := -radius; depth <= radius; depth++ {
			for r := -radius; r <= radius; r++ {
				for q := -radius; q <= radius; q++ {
					key := space.ChunkKey{Q: home.Q + q, R: home.R + r, Depth: home.Depth + depth}
					if space.ChunkDistance(key, home) <= radius {
						set[key] = true
					}
				}
			}
		}
	}
	keys := slices.Collect(maps.Keys(set))
	slices.SortFunc(keys, space.CompareKeys)
	return keys
}

// snapshot copies a chunk as the space shows it now, edits included.
func snapshot(sp *space.Space, key space.ChunkKey) (*space.Chunk, error) {
	first, err := sp.TerrainAt(key.Cell(0))
	if err != nil {
		return nil, err
	}
	chunk := space.NewChunk(first)
	origin := key.Origin()
	for slot := range space.ChunkCells {
		cell := key.Cell(slot)
		t, err := sp.TerrainAt(cell)
		if err != nil {
			return nil, err
		}
		chunk.Set(cell.Hex.Q-origin.Hex.Q, cell.Hex.R-origin.Hex.R, cell.Depth-origin.Depth, t)
	}
	return chunk, nil
}

// pocketExits walks from around over the old ground, inside the pocket, and picks up to most of the
// standable cells that border new ground, spread evenly along the sorted list.
func pocketExits(
	sp *space.Space, kept *Kept, bounds space.Bounds, around []kernel.Cell, move kernel.ContentID, most int,
) (exits, reached []kernel.Cell, err error) {
	topo := space.Prisms{}
	seen := map[kernel.Cell]bool{}
	var frontier []kernel.Cell
	for _, at := range around {
		if !seen[at] {
			seen[at] = true
			frontier = append(frontier, at)
		}
	}
	var edge []kernel.Cell
	for len(frontier) > 0 {
		cell := frontier[0]
		frontier = frontier[1:]
		borders := false
		for dir := range kernel.Dir(kernel.DirCount) {
			if next := topo.Neighbor(cell, dir).Cell; bounds.Contains(next) && !kept.Covers(next) {
				borders = true
			}
			step, refusal, err := sp.Step(cell, dir, move)
			if err != nil {
				return nil, nil, err
			}
			if to := step.To.Cell; !refusal.Refused() && kept.Covers(to) && !seen[to] {
				seen[to] = true
				frontier = append(frontier, to)
			}
		}
		if borders {
			edge = append(edge, cell)
		}
	}
	slices.SortFunc(edge, space.CompareCells)
	reached = slices.Collect(maps.Keys(seen))
	slices.SortFunc(reached, space.CompareCells)
	if len(edge) <= most {
		return edge, reached, nil
	}
	exits = make([]kernel.Cell, most)
	for i := range exits {
		exits[i] = edge[i*len(edge)/most]
	}
	return exits, reached, nil
}

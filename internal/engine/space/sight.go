package space

import (
	"errors"
	"fmt"
	"slices"

	hex "github.com/gravitton/hexagon"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// SightProfile is how far a body sees. Content declares profiles, and a space's [Catalog] resolves
// them by ID.
type SightProfile = registry.SightProfile

// ErrUnknownSight is returned by [Space.Sight], [Space.Visible] and [Space.Sees] for a sight
// profile the catalog does not know.
var ErrUnknownSight = errors.New("space: unknown sight profile")

// Sight resolves a sight profile through the catalog.
func (m *Space) Sight(id registry.SightID) (SightProfile, error) {
	sight, ok := m.catalog.SightOf(id)
	if !ok {
		return SightProfile{}, fmt.Errorf("%q: %w", id, ErrUnknownSight)
	}
	return sight, nil
}

// Visible returns every cell within the sight profile's radius and depth of from that a straight
// line from from's center reaches, sorted by Depth, R, Q. from itself is included.
//
// A cell is visible when the line crosses no opaque cell other than the target, so walls are visible and what is
// behind them is not. Depth is interpolated linearly along the hex line; where it is fractional, the line is clear
// if either the sequence of cells above or the sequence below is clear.
//
// Results are remembered until an edit in a chunk the profile's reach touches.
func (m *Space) Visible(from kernel.Cell, id registry.SightID) ([]kernel.Cell, error) {
	sight, err := m.Sight(id)
	if err != nil {
		return nil, err
	}
	key := sightKey{from: from, radius: sight.Radius, depthRange: sight.Depth}
	if entry, ok := m.sights[key]; ok {
		if m.current(entry.stamps) {
			return slices.Clone(entry.cells), nil
		}
		delete(m.sights, key)
	}
	cells, err := m.computeVisible(from, sight.Radius, sight.Depth)
	if err != nil {
		return nil, err
	}
	if m.sights == nil || len(m.sights) >= maxSights {
		m.sights = map[sightKey]sightEntry{}
	}
	m.sights[key] = sightEntry{cells: slices.Clone(cells), stamps: m.stamps(key)}
	return cells, nil
}

// Sees reports whether to is in [Space.Visible] from from, without working out every visible cell: it is
// cheaper when only a few cells are asked about, as when an agent looks at the bodies around it.
func (m *Space) Sees(from, to kernel.Cell, id registry.SightID) (bool, error) {
	sight, err := m.Sight(id)
	if err != nil {
		return false, err
	}
	if Distance(from.Hex, to.Hex) > sight.Radius || abs(from.Depth-to.Depth) > sight.Depth {
		return false, nil
	}
	return m.clearLine(from, to)
}

// sightKey is what a Visible result depends on, besides the terrain.
type sightKey struct {
	from               kernel.Cell
	radius, depthRange int
}

// sightEntry is a remembered Visible result, stamped with the edit version of every chunk its reach
// touches when it was worked out.
type sightEntry struct {
	cells  []kernel.Cell
	stamps []chunkStamp
}

type chunkStamp struct {
	key     ChunkKey
	version uint64
}

// maxSights bounds the Visible results a space remembers; past it the memory starts over.
const maxSights = 4096

// stamps lists the chunks a sight line from key's cell may cross, with their edit versions now.
func (m *Space) stamps(key sightKey) []chunkStamp {
	low := KeyOf(kernel.Cell{
		Hex:   kernel.Hex{Q: key.from.Hex.Q - key.radius, R: key.from.Hex.R - key.radius},
		Depth: key.from.Depth - key.depthRange,
	})
	high := KeyOf(kernel.Cell{
		Hex:   kernel.Hex{Q: key.from.Hex.Q + key.radius, R: key.from.Hex.R + key.radius},
		Depth: key.from.Depth + key.depthRange,
	})
	var out []chunkStamp
	for depth := low.Depth; depth <= high.Depth; depth++ {
		for r := low.R; r <= high.R; r++ {
			for q := low.Q; q <= high.Q; q++ {
				chunk := ChunkKey{Q: q, R: r, Depth: depth}
				out = append(out, chunkStamp{key: chunk, version: m.versions[chunk]})
			}
		}
	}
	return out
}

func (m *Space) current(stamps []chunkStamp) bool {
	for _, stamp := range stamps {
		if m.versions[stamp.key] != stamp.version {
			return false
		}
	}
	return true
}

func (m *Space) computeVisible(from kernel.Cell, radius, depthRange int) ([]kernel.Cell, error) {
	candidates := m.CellsIn(from.Hex, radius, from.Depth-depthRange, from.Depth+depthRange)
	out := make([]kernel.Cell, 0, len(candidates))
	for _, target := range candidates {
		visible, err := m.clearLine(from, target)
		if err != nil {
			return nil, err
		}
		if visible {
			out = append(out, target)
		}
	}
	return out, nil
}

// clearLine reports whether no opaque cell lies strictly between from and to along the sight line.
func (m *Space) clearLine(from, to kernel.Cell) (bool, error) {
	line := hex.Pt(from.Hex.Q, from.Hex.R).LineTo(hex.Pt(to.Hex.Q, to.Hex.R))
	steps := len(line) - 1
	dd := to.Depth - from.Depth
	if steps == 0 {
		return m.clearColumn(from, to)
	}
	// Cells at the floor / ceiling of the interpolated depth
	lowClear, highClear := true, true
	for i := 1; i < steps; i++ {
		num := from.Depth*steps + dd*i
		low := floorDiv(num, steps)
		high := low
		if num%steps != 0 {
			high = low + 1
		}
		at := kernel.Hex{Q: line[i].Q, R: line[i].R}
		lowOpaque, err := m.opaque(kernel.Cell{Hex: at, Depth: low})
		if err != nil {
			return false, err
		}
		highOpaque := lowOpaque
		if high != low {
			if highOpaque, err = m.opaque(kernel.Cell{Hex: at, Depth: high}); err != nil {
				return false, err
			}
		}
		lowClear = lowClear && !lowOpaque
		highClear = highClear && !highOpaque
		if !lowClear && !highClear {
			return false, nil
		}
	}
	return lowClear || highClear, nil
}

// clearColumn checks the cells strictly between two cells sharing a hex.
func (m *Space) clearColumn(from, to kernel.Cell) (bool, error) {
	lo, hi := min(from.Depth, to.Depth), max(from.Depth, to.Depth)
	for depth := lo + 1; depth < hi; depth++ {
		opaque, err := m.opaque(kernel.Cell{Hex: from.Hex, Depth: depth})
		if err != nil || opaque {
			return false, err
		}
	}
	return true, nil
}

func (m *Space) opaque(c kernel.Cell) (bool, error) {
	t, err := m.TerrainAt(c)
	return t.Opaque, err
}

// Distance is the number of hex steps between two cells of a layer, ignoring depth.
func Distance(a, b kernel.Hex) int { return kernel.Distance(a, b) }

// CellDistance is the hex distance between two cells plus their difference in depth.
func CellDistance(a, b kernel.Cell) int {
	return Distance(a.Hex, b.Hex) + max(a.Depth-b.Depth, b.Depth-a.Depth)
}

package space

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// Edit is one cell changed from what the source supplied.
type Edit struct {
	Cell    kernel.Cell
	Terrain Terrain
}

// Catalog resolves the content IDs a space is given. A space reads it on every call that takes an
// ID, so a catalog that reads the current content follows a content reload.
type Catalog interface {
	TerrainOf(id registry.TerrainID) (Terrain, bool)
	MoveOf(id registry.MoveID) (MoveProfile, bool)
	SightOf(id registry.SightID) (SightProfile, bool)
}

// Fixed is a [Catalog] of fixed tables, for spaces built without content, such as generation's
// own and tests'.
type Fixed struct {
	Terrains map[registry.TerrainID]Terrain
	Moves    map[registry.MoveID]MoveProfile
	Sights   map[registry.SightID]SightProfile
}

// TerrainOf implements [Catalog].
func (f Fixed) TerrainOf(id registry.TerrainID) (Terrain, bool) {
	t, ok := f.Terrains[id]
	return t, ok
}

// MoveOf implements [Catalog].
func (f Fixed) MoveOf(id registry.MoveID) (MoveProfile, bool) {
	move, ok := f.Moves[id]
	return move, ok
}

// SightOf implements [Catalog].
func (f Fixed) SightOf(id registry.SightID) (SightProfile, bool) {
	sight, ok := f.Sights[id]
	return sight, ok
}

// ErrUnknownTerrain is returned by [Space.Edit] for a terrain the catalog does not know.
var ErrUnknownTerrain = errors.New("space: unknown terrain")

// ErrUnknownMove is returned by the calls that take a move profile, for one the catalog does not know.
var ErrUnknownMove = errors.New("space: unknown move profile")

// Space is the world's cells and who stands in them: a chunk source, a topology, an overlay of
// edits, the entities' positions and the chunk graph. It is not safe for concurrent use.
type Space struct {
	src     Source
	topo    Topology
	catalog Catalog
	chunks  map[ChunkKey]*Chunk
	edits   map[kernel.Cell]Terrain
	// bounded is false for an endless space, which ignores bounds and edge.
	bounded bool
	bounds  Bounds
	edge    Terrain
	// versions counts the edits in each chunk, so a remembered Visible result can tell whether an
	// edit could have changed it.
	versions map[ChunkKey]uint64
	// sights remembers Visible results. It is derived, never saved or hashed.
	sights map[sightKey]sightEntry
	// positions and occupants are each other's index: where every placed entity is, and who is in
	// each occupied cell, in UID order.
	positions map[kernel.UID]kernel.Cell
	occupants map[kernel.Cell][]kernel.UID
	// placed is every key of positions in UID order, or nil when it must be worked out again.
	placed []kernel.UID
	// graph is nil until SetChunkGraph.
	graph *ChunkGraph
}

// New returns a space that loads chunks from src on first use and resolves IDs through catalog. A
// nil src gives a space with positions but no cells yet: every read of a cell fails until [Space.Reset].
func New(src Source, topo Topology, catalog Catalog) *Space {
	return &Space{
		src: src, topo: topo, catalog: catalog,
		chunks:    map[ChunkKey]*Chunk{},
		edits:     map[kernel.Cell]Terrain{},
		versions:  map[ChunkKey]uint64{},
		positions: map[kernel.UID]kernel.Cell{},
		occupants: map[kernel.Cell][]kernel.UID{},
	}
}

// Reset replaces every cell: the source, the topology, and nothing loaded, edited, bounded or
// graphed. Positions stay.
func (m *Space) Reset(src Source, topo Topology) {
	m.src, m.topo = src, topo
	clear(m.chunks)
	clear(m.edits)
	clear(m.versions)
	clear(m.sights)
	m.bounded, m.bounds, m.edge = false, Bounds{}, Terrain{}
	m.graph = nil
}

// HasCells reports whether the space has a source of cells.
func (m *Space) HasCells() bool { return m.src != nil }

// ErrNoCells is returned by reads of a cell in a space with no source.
var ErrNoCells = errors.New("space: no cells")

// ErrOutOfBounds is returned by [Space.Edit] for a cell outside the space's bounds.
var ErrOutOfBounds = errors.New("space: cell outside the bounds")

// SetBounds limits the space to b. Every cell outside it reads as edge, which should be solid and opaque so that
// nothing stands on, walks into or sees through it, and no chunk outside is ever loaded.
func (m *Space) SetBounds(b Bounds, edge Terrain) {
	m.bounded, m.bounds, m.edge = true, b, edge
	clear(m.sights)
}

// TerrainAt returns the terrain of c, loading its chunk on first use and caching it. Outside the space's bounds it is the
// edge terrain.
func (m *Space) TerrainAt(c kernel.Cell) (Terrain, error) {
	if m.bounded && !m.bounds.Contains(c) {
		return m.edge, nil
	}
	if t, ok := m.edits[c]; ok {
		return t, nil
	}
	chunk, err := m.load(KeyOf(c))
	if err != nil {
		return Terrain{}, err
	}
	return chunk.Get(floorMod(c.Hex.Q), floorMod(c.Hex.R), floorMod(c.Depth)), nil
}

func (m *Space) load(key ChunkKey) (*Chunk, error) {
	if chunk, ok := m.chunks[key]; ok {
		return chunk, nil
	}
	if m.src == nil {
		return nil, ErrNoCells
	}
	chunk, err := m.src.Chunk(key)
	if err != nil {
		return nil, fmt.Errorf("space: load chunk %v: %w", key, err)
	}
	if chunk == nil {
		return nil, fmt.Errorf("space: source returned no chunk for %v", key)
	}
	m.chunks[key] = chunk
	return chunk, nil
}

// Prepare loads the chunks with the given keys that are not in memory yet, in the order given, so
// that later reads of their cells load nothing.
func (m *Space) Prepare(keys []ChunkKey) error {
	for _, key := range keys {
		if _, err := m.load(key); err != nil {
			return err
		}
	}
	return nil
}

// IsLoaded reports whether the chunk is in memory.
func (m *Space) IsLoaded(key ChunkKey) bool {
	_, ok := m.chunks[key]
	return ok
}

// Loaded lists the chunks in memory, sorted by Depth, R, Q.
func (m *Space) Loaded() []ChunkKey {
	keys := slices.Collect(maps.Keys(m.chunks))
	slices.SortFunc(keys, CompareKeys)
	return keys
}

// Unload drops every loaded chunk that keep rejects. Edits stay, and a dropped chunk is loaded from the source
// again on its next use.
func (m *Space) Unload(keep func(ChunkKey) bool) {
	dropped := false
	for key := range m.chunks {
		if !keep(key) {
			delete(m.chunks, key)
			dropped = true
		}
	}
	if dropped {
		clear(m.sights)
	}
}

// Regenerate swaps the space's source for src and drops every loaded chunk. Edits stay only where keepEdit
// returns true.
func (m *Space) Regenerate(src Source, keepEdit func(kernel.Cell) bool) {
	m.src = src
	clear(m.chunks)
	for cell := range m.edits {
		if !keepEdit(cell) {
			delete(m.edits, cell)
		}
	}
	clear(m.sights)
}

// CompareKeys orders chunk keys by Depth, then R, then Q.
func CompareKeys(a, b ChunkKey) int {
	return cmp.Or(cmp.Compare(a.Depth, b.Depth), cmp.Compare(a.R, b.R), cmp.Compare(a.Q, b.Q))
}

// Terrain returns the ID of c's terrain, loading its chunk on first use. Outside the bounds it is
// the edge terrain.
func (m *Space) Terrain(c kernel.Cell) (registry.TerrainID, error) {
	t, err := m.TerrainAt(c)
	return t.ID, err
}

// Edit changes c's terrain. The edit lives in an overlay, so it can be saved and survives reloading
// the chunk.
func (m *Space) Edit(c kernel.Cell, id registry.TerrainID) error {
	if m.bounded && !m.bounds.Contains(c) {
		return fmt.Errorf("edit %v: %w", c, ErrOutOfBounds)
	}
	t, ok := m.catalog.TerrainOf(id)
	if !ok {
		return fmt.Errorf("edit %v to %q: %w", c, id, ErrUnknownTerrain)
	}
	m.edits[c] = t
	m.versions[KeyOf(c)]++
	return nil
}

func (m *Space) move(id registry.MoveID) (MoveProfile, error) {
	move, ok := m.catalog.MoveOf(id)
	if !ok {
		return MoveProfile{}, fmt.Errorf("%q: %w", id, ErrUnknownMove)
	}
	return move, nil
}

// Edits lists every edit, sorted by Depth, R, Q.
func (m *Space) Edits() []Edit {
	out := make([]Edit, 0, len(m.edits))
	for cell, t := range m.edits {
		out = append(out, Edit{Cell: cell, Terrain: t})
	}
	slices.SortFunc(out, func(a, b Edit) int { return CompareCells(a.Cell, b.Cell) })
	return out
}

// CompareCells orders cells by Depth, then R, then Q.
func CompareCells(a, b kernel.Cell) int {
	return cmp.Or(cmp.Compare(a.Depth, b.Depth), cmp.Compare(a.Hex.R, b.Hex.R), cmp.Compare(a.Hex.Q, b.Hex.Q))
}

// CellsIn lists the cells within radius hexes of center and between depthFrom and depthTo inclusive, sorted by
// Depth, R, Q.
func (m *Space) CellsIn(center kernel.Hex, radius, depthFrom, depthTo int) []kernel.Cell {
	if radius < 0 || depthFrom > depthTo {
		return nil
	}
	var out []kernel.Cell
	for depth := depthFrom; depth <= depthTo; depth++ {
		for dr := -radius; dr <= radius; dr++ {
			for dq := max(-radius, -dr-radius); dq <= min(radius, -dr+radius); dq++ {
				out = append(out, kernel.Cell{Hex: kernel.Hex{Q: center.Q + dq, R: center.R + dr}, Depth: depth})
			}
		}
	}
	return out
}

func (m *Space) solid(l Link) (bool, error) {
	t, err := m.TerrainAt(l.Cell)
	return t.Solid, err
}

// Standable reports whether c is open and the cell below it is solid.
func (m *Space) Standable(c kernel.Cell) (bool, error) {
	t, err := m.TerrainAt(c)
	if err != nil || t.Solid {
		return false, err
	}
	return m.solid(m.topo.Below(c))
}

// Topology returns how the space's cells connect, for callers that need neighbors.
func (m *Space) Topology() Topology { return m.topo }

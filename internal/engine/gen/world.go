package gen

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// ErrOverlap is returned by [World.Stamp] when the piece would cover a cell that a place or an
// earlier piece already covers.
var ErrOverlap = errors.New("gen: the piece overlaps what is already stamped")

// ErrOutside is returned by [World.Stamp] when the piece would cover a cell outside the world.
var ErrOutside = errors.New("gen: the piece reaches outside the world")

// World is a [space.Source] for the one world: every place's layers at its position, and every
// stamped piece, set in the world's fill. A [space.Space] over it takes [World.Bounds] and
// [World.Edge].
type World struct {
	fill, edge, open space.Terrain
	bounds           space.Bounds
	authored         map[space.ChunkKey][]placed
	covered          map[kernel.Cell]bool
	// ground holds the unauthored cells right below an open authored cell. They keep the fill, so the
	// generated deep never carves the floor out from under a place or a piece.
	ground    map[kernel.Cell]bool
	places    []space.Footprint
	marks     map[placeMark]kernel.Cell
	spawns    []Spawn
	landmarks []Landmark
}

type placeMark struct {
	place kernel.ContentID
	name  string
}

// Stamped is where a stamped piece's marks fell in the world.
type Stamped struct {
	// Marks maps each mark name that is not a spawn, landmark or door to its cell.
	Marks map[string]kernel.Cell
	// Doors lists the door cells, layers as authored, then rows and columns.
	Doors []kernel.Cell
}

// NewWorld builds the world of the content's world, places, settlements and the landmarks of its
// geography. Marked cells hold the world's Open terrain. Each settlement is laid out from the world seed
// alone and stamped after the places, in ID order; the landmarks follow, in the geography's order.
func NewWorld(reg *registry.Registry, seed uint64) (*World, error) {
	world := reg.World()
	src := &World{
		bounds: space.Bounds{
			MaxCol: world.Cols - 1, MaxRow: world.Rows - 1,
			MinDepth: world.MinDepth, MaxDepth: world.MaxDepth,
		},
		authored: map[space.ChunkKey][]placed{},
		marks:    map[placeMark]kernel.Cell{},
		covered:  map[kernel.Cell]bool{},
		ground:   map[kernel.Cell]bool{},
	}
	var err error
	if src.fill, err = Terrain(reg, world.Fill); err != nil {
		return nil, fmt.Errorf("world fill: %w", err)
	}
	if src.edge, err = Terrain(reg, world.Edge); err != nil {
		return nil, fmt.Errorf("world edge: %w", err)
	}
	if src.open, err = Terrain(reg, world.Open); err != nil {
		return nil, fmt.Errorf("world open: %w", err)
	}
	for _, id := range reg.PlaceIDs() {
		def, _ := reg.Place(id)
		at := def.At
		drawn, err := draw(reg, def.Layout(), src.open, func(col, row, depth int) kernel.Cell {
			return kernel.Cell{Hex: space.FromOffsetOddR(at.Col+col, at.Row+row), Depth: at.Depth + depth}
		})
		if err != nil {
			return nil, fmt.Errorf("place %q: %w", id, err)
		}
		src.add(id, drawn)
		for name, cell := range drawn.marks {
			src.marks[placeMark{place: id, name: name}] = cell
		}
		slices.SortFunc(drawn.openings, space.CompareCells)
		src.places = append(src.places, space.Footprint{Place: id, Openings: drawn.openings})
	}
	for _, id := range reg.SettlementIDs() {
		if err := src.stampSettlement(reg, id, seed); err != nil {
			return nil, err
		}
	}
	if geography, ok := reg.Geography(world.Geography); ok {
		for i := range geography.Landmarks {
			if err := src.stampLandmark(reg, world.Geography, i, seed); err != nil {
				return nil, err
			}
		}
	}
	return src, nil
}

// stampLandmark places and stamps one of the geography's landmarks; its doors are the openings of its
// footprint.
func (s *World) stampLandmark(reg *registry.Registry, geography kernel.ContentID, index int, seed uint64) error {
	placement, err := PlaceLandmark(reg, geography, index, seed, s.Covers)
	if err != nil {
		return err
	}
	stamped, err := s.Stamp(reg, placement.Piece, placement.At, placement.Rotation)
	if err != nil {
		return fmt.Errorf("landmark %d of %q: %w", index, geography, err)
	}
	doors := slices.Clone(stamped.Doors)
	slices.SortFunc(doors, space.CompareCells)
	s.places = append(s.places, space.Footprint{Place: placement.Piece, Openings: doors})
	return nil
}

// stampSettlement lays out and stamps a settlement; its exits are the openings of its footprint. A mark
// of its pieces is the settlement's too, at the first piece stamped with it.
func (s *World) stampSettlement(reg *registry.Registry, id kernel.ContentID, seed uint64) error {
	layout, err := LaySettlement(reg, id, seed)
	if err != nil {
		return err
	}
	for _, placement := range layout.Placements {
		stamped, err := s.Stamp(reg, placement.Piece, placement.At, placement.Rotation)
		if err != nil {
			return fmt.Errorf("settlement %q: %w", id, err)
		}
		for name, cell := range stamped.Marks {
			key := placeMark{place: id, name: name}
			if _, taken := s.marks[key]; !taken {
				s.marks[key] = cell
			}
		}
	}
	s.places = append(s.places, space.Footprint{Place: id, Openings: layout.Exits})
	return nil
}

// Stamp sets a piece into the world with its column 0, row 0 and depth 0 at the cell at, turned about
// that cell as [space.Rotate] turns a hex. Its spawns and landmarks follow everything stamped before
// it, so callers stamp in a fixed order. A refused piece changes nothing. Stamp before a map loads any
// chunk from the source, since a loaded chunk keeps what it was loaded with.
func (s *World) Stamp(
	reg *registry.Registry,
	piece kernel.ContentID,
	at kernel.Cell,
	rotation kernel.Dir,
) (Stamped, error) {
	def, ok := reg.Piece(piece)
	if !ok {
		return Stamped{}, fmt.Errorf("gen: stamp: unknown piece %q", piece)
	}
	if !rotation.Valid() {
		return Stamped{}, fmt.Errorf("gen: stamp %q: rotation %d is not a direction", piece, rotation)
	}
	drawn, err := draw(reg, def.Layout(), s.open, func(col, row, depth int) kernel.Cell {
		turned := space.Rotate(space.FromOffsetOddR(col, row), rotation)
		return kernel.Cell{Hex: kernel.Hex{Q: at.Hex.Q + turned.Q, R: at.Hex.R + turned.R}, Depth: at.Depth + depth}
	})
	if err != nil {
		return Stamped{}, fmt.Errorf("gen: stamp %q: %w", piece, err)
	}
	for _, p := range drawn.cells {
		if !s.bounds.Contains(p.cell) {
			return Stamped{}, fmt.Errorf("gen: stamp %q at %v: %w", piece, p.cell, ErrOutside)
		}
		if s.covered[p.cell] {
			return Stamped{}, fmt.Errorf("gen: stamp %q at %v: %w", piece, p.cell, ErrOverlap)
		}
	}
	s.add(piece, drawn)
	return Stamped{Marks: drawn.marks, Doors: drawn.doors}, nil
}

// add sets a drawing's cells into the world and keeps its spawns and landmarks as those of id.
func (s *World) add(id kernel.ContentID, drawn drawing) {
	for _, p := range drawn.cells {
		key := space.KeyOf(p.cell)
		s.authored[key] = append(s.authored[key], p)
		s.covered[p.cell] = true
	}
	for _, p := range drawn.cells {
		below := kernel.Cell{Hex: p.cell.Hex, Depth: p.cell.Depth + 1}
		if !p.terrain.Solid && s.bounds.Contains(below) && !s.covered[below] {
			s.ground[below] = true
		}
	}
	s.spawns = append(s.spawns, drawn.spawns...)
	for _, landmark := range drawn.landmarks {
		landmark.Place = id
		s.landmarks = append(s.landmarks, landmark)
	}
}

// Covers reports whether a place or a stamped piece authors the cell, or the cell is the fill right
// below an open authored cell. It makes World the fixed layer of
func (s *World) Covers(cell kernel.Cell) bool { return s.covered[cell] || s.ground[cell] }

// Places lists the openings of every place, settlement and landmark: places in ID order, then
// settlements, then landmarks.
func (s *World) Places() []space.Footprint { return slices.Clone(s.places) }

// Chunk implements [space.Source].
func (s *World) Chunk(key space.ChunkKey) (*space.Chunk, error) {
	return filledChunk(key, s.fill, s.authored[key]), nil
}

// Bounds is the box of cells the world holds.
func (s *World) Bounds() space.Bounds { return s.bounds }

// Edge is the terrain beyond the bounds.
func (s *World) Edge() space.Terrain { return s.edge }

// Mark returns the world cell of the named mark of a place.
func (s *World) Mark(place kernel.ContentID, name string) (kernel.Cell, bool) {
	cell, ok := s.marks[placeMark{place: place, name: name}]
	return cell, ok
}

// Spawns lists every spawn mark: places in ID order, then pieces in the order stamped, and within each,
// layers as authored, rows and columns.
func (s *World) Spawns() []Spawn { return slices.Clone(s.spawns) }

// Landmarks lists every landmark mark, in the order of [World.Spawns].
func (s *World) Landmarks() []Landmark { return slices.Clone(s.landmarks) }

// ChunkKeys lists the chunks any place or stamped piece covers, sorted by [space.CompareKeys].
func (s *World) ChunkKeys() []space.ChunkKey {
	keys := slices.Collect(maps.Keys(s.authored))
	slices.SortFunc(keys, space.CompareKeys)
	return keys
}

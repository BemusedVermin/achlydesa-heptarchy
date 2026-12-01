package space

import (
	"errors"
	"iter"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// ErrNoUID is returned by [Space.Place] for UID 0, which no entity has.
var ErrNoUID = errors.New("space: place: UID 0")

// Place puts the entity at a cell, moving it there if it was elsewhere. A position is independent of
// the cells: the cell need not be loaded, open or inside the bounds.
func (m *Space) Place(id kernel.UID, at kernel.Cell) error {
	if id == 0 {
		return ErrNoUID
	}
	if was, ok := m.positions[id]; ok {
		if was == at {
			return nil
		}
		m.leave(id, was)
	} else {
		m.placed = nil
	}
	m.positions[id] = at
	here := m.occupants[at]
	i, _ := slices.BinarySearch(here, id)
	m.occupants[at] = slices.Insert(here, i, id)
	return nil
}

// Remove takes the entity out of space. Removing one with no position does nothing.
func (m *Space) Remove(id kernel.UID) {
	if was, ok := m.positions[id]; ok {
		m.leave(id, was)
		delete(m.positions, id)
		m.placed = nil
	}
}

func (m *Space) leave(id kernel.UID, at kernel.Cell) {
	here := m.occupants[at]
	if i, found := slices.BinarySearch(here, id); found {
		here = slices.Delete(here, i, i+1)
	}
	if len(here) == 0 {
		delete(m.occupants, at)
		return
	}
	m.occupants[at] = here
}

// Position is the cell the entity is in.
func (m *Space) Position(id kernel.UID) (kernel.Cell, bool) {
	at, ok := m.positions[id]
	return at, ok
}

// At lists the entities in a cell, in UID order. The slice is the caller's own.
func (m *Space) At(c kernel.Cell) []kernel.UID {
	return slices.Clone(m.occupants[c])
}

// Within yields, in UID order, every entity within radius hexes and depths depths of center. What it
// yields is collected first, so the caller may move entities while it ranges.
func (m *Space) Within(center kernel.Cell, radius, depths int) iter.Seq[kernel.UID] {
	var found []kernel.UID
	if radius >= 0 && depths >= 0 {
		area := (3*radius*(radius+1) + 1) * (2*depths + 1)
		if area < len(m.occupants) {
			for _, c := range m.CellsIn(center.Hex, radius, center.Depth-depths, center.Depth+depths) {
				found = append(found, m.occupants[c]...)
			}
		} else {
			for at, here := range m.occupants {
				if Distance(at.Hex, center.Hex) <= radius && abs(at.Depth-center.Depth) <= depths {
					found = append(found, here...)
				}
			}
		}
		slices.Sort(found)
	}
	return slices.Values(found)
}

// Placed lists every entity with a position, in UID order. The slice is the space's own until the
// next Place or Remove: a caller must not change it.
func (m *Space) Placed() []kernel.UID {
	if m.placed == nil {
		m.placed = slices.Sorted(maps.Keys(m.positions))
	}
	return m.placed
}

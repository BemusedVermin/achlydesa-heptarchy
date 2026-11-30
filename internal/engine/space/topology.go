package space

import "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"

// Link is where a move leads.
type Link struct {
	Cell kernel.Cell
}

// Topology says which cells connect. Everything in space asks it for neighbors, so impossible geometry is a new
// Topology rather than an edit.
type Topology interface {
	// Neighbor is the cell one horizontal step from at in direction dir.
	Neighbor(at kernel.Cell, dir kernel.Dir) Link
	// Above is the cell one step toward the surface (smaller depth).
	Above(at kernel.Cell) Link
	// Below is the cell one step deeper (larger depth).
	Below(at kernel.Cell) Link
}

// Prisms is the default topology: hex neighbors at the same depth, and depth ± 1 straight up and down.
type Prisms struct{}

// prismDirs are the axial offsets of each kernel.Dir, indexed by Dir.
var prismDirs = [kernel.DirCount]kernel.Hex{
	kernel.DirE:  {Q: 1, R: 0},
	kernel.DirNE: {Q: 1, R: -1},
	kernel.DirNW: {Q: 0, R: -1},
	kernel.DirW:  {Q: -1, R: 0},
	kernel.DirSW: {Q: -1, R: 1},
	kernel.DirSE: {Q: 0, R: 1},
}

// Neighbor implements [Topology]. An invalid dir yields a link to at itself.
func (Prisms) Neighbor(at kernel.Cell, dir kernel.Dir) Link {
	if !dir.Valid() {
		return Link{Cell: at}
	}
	off := prismDirs[dir]
	return Link{Cell: kernel.Cell{Hex: kernel.Hex{Q: at.Hex.Q + off.Q, R: at.Hex.R + off.R}, Depth: at.Depth}}
}

// Above implements [Topology].
func (Prisms) Above(at kernel.Cell) Link {
	return Link{Cell: kernel.Cell{Hex: at.Hex, Depth: at.Depth - 1}}
}

// Below implements [Topology].
func (Prisms) Below(at kernel.Cell) Link {
	return Link{Cell: kernel.Cell{Hex: at.Hex, Depth: at.Depth + 1}}
}

package api

import "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"

// Dir is one of the six horizontal directions, pointy-top, counter-clockwise from east.
type Dir = kernel.Dir

// The six horizontal directions.
const (
	DirE  = kernel.DirE
	DirNE = kernel.DirNE
	DirNW = kernel.DirNW
	DirW  = kernel.DirW
	DirSW = kernel.DirSW
	DirSE = kernel.DirSE
)

// DirCount is the number of horizontal directions.
const DirCount = kernel.DirCount

// Cell is one hex-prism cell of the world.
type Cell = kernel.Cell

// Position is where an entity stands.
type Position struct {
	At Cell `json:"at"`
}

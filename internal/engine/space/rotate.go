package space

import "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"

// Rotate turns h about the origin hex by whole sixths of a turn, so that what pointed [kernel.DirE] points
// to dir. The directions run anticlockwise, so each step past DirE is a sixth of a turn anticlockwise.
// An invalid dir leaves h as it is.
func Rotate(h kernel.Hex, dir kernel.Dir) kernel.Hex {
	if !dir.Valid() {
		return h
	}
	for range dir {
		h = kernel.Hex{Q: h.Q + h.R, R: -h.Q}
	}
	return h
}

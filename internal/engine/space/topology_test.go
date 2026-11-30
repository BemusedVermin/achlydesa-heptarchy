package space

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

func cell(q, r, depth int) kernel.Cell {
	return kernel.Cell{Hex: kernel.Hex{Q: q, R: r}, Depth: depth}
}

func TestPrismsNeighbors(t *testing.T) {
	origin := cell(2, 3, 5)
	tests := []struct {
		dir  kernel.Dir
		want kernel.Cell
	}{
		{kernel.DirE, cell(3, 3, 5)},
		{kernel.DirNE, cell(3, 2, 5)},
		{kernel.DirNW, cell(2, 2, 5)},
		{kernel.DirW, cell(1, 3, 5)},
		{kernel.DirSW, cell(1, 4, 5)},
		{kernel.DirSE, cell(2, 4, 5)},
	}
	var topo Prisms
	for _, tt := range tests {
		got := topo.Neighbor(origin, tt.dir)
		if got.Cell != tt.want {
			t.Errorf("Neighbor(%v) = %+v, want %v on the same map", tt.dir, got, tt.want)
		}
	}
	if got := topo.Above(origin); got.Cell != cell(2, 3, 4) {
		t.Errorf("Above = %+v", got)
	}
	if got := topo.Below(origin); got.Cell != cell(2, 3, 6) {
		t.Errorf("Below = %+v", got)
	}
}

func TestPrismsOppositeDirectionsCancel(t *testing.T) {
	var topo Prisms
	origin := cell(-4, 7, 2)
	for dir := kernel.DirE; dir.Valid(); dir++ {
		opposite := (dir + 3) % kernel.DirCount
		there := topo.Neighbor(origin, dir).Cell
		if back := topo.Neighbor(there, opposite).Cell; back != origin {
			t.Errorf("dir %d then %d returned to %v, want %v", dir, opposite, back, origin)
		}
	}
}

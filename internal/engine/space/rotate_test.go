package space_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

func TestRotateTurnsEastToEachDirectionAndBack(t *testing.T) {
	origin := kernel.Cell{}
	east := space.Prisms{}.Neighbor(origin, kernel.DirE).Cell.Hex
	far := kernel.Hex{Q: 3, R: -1}
	for dir := range kernel.Dir(kernel.DirCount) {
		want := space.Prisms{}.Neighbor(origin, dir).Cell.Hex
		if got := space.Rotate(east, dir); got != want {
			t.Errorf("Rotate(east, %d) = %v, want %v", dir, got, want)
		}
		turned := space.Rotate(far, dir)
		if space.Distance(kernel.Hex{}, turned) != space.Distance(kernel.Hex{}, far) {
			t.Errorf("Rotate(%v, %d) = %v, which is not as far from the origin", far, dir, turned)
		}
		if back := space.Rotate(turned, (kernel.DirCount-dir)%kernel.DirCount); back != far {
			t.Errorf("turning %v by %d and back gives %v", far, dir, back)
		}
	}
}

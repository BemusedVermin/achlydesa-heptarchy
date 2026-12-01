package gen

import (
	"encoding/binary"
	"fmt"
	"hash/fnv"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// PlaceLandmark picks where the geography's landmark at index stands: at a drawn distance from its
// settlement's centre, depth and rotation, with every cell inside the world, outside the settlement's
// radius, and neither on nor beside a covered cell, so it keeps clear of every exit. It is a pure function
// of the world seed, the content and covered: the epoch never enters it.
func PlaceLandmark(
	reg *registry.Registry,
	geography kernel.ContentID,
	index int,
	seed uint64,
	covered func(kernel.Cell) bool,
) (Placement, error) {
	def, ok := reg.Geography(geography)
	if !ok || index < 0 || index >= len(def.Landmarks) {
		return Placement{}, fmt.Errorf("gen: landmark: %q has no landmark %d", geography, index)
	}
	landmark := def.Landmarks[index]
	town, ok := reg.Settlement(landmark.Near)
	if !ok {
		return Placement{}, fmt.Errorf("gen: landmark %d of %q: unknown settlement %q",
			index, geography, landmark.Near)
	}
	piece, ok := reg.Piece(landmark.Piece)
	if !ok {
		return Placement{}, fmt.Errorf("gen: landmark %d of %q: unknown piece %q",
			index, geography, landmark.Piece)
	}
	world := reg.World()
	bounds := space.Bounds{
		MaxCol: world.Cols - 1, MaxRow: world.Rows - 1, MinDepth: world.MinDepth, MaxDepth: world.MaxDepth,
	}
	center := space.FromOffsetOddR(town.At.Col, town.At.Row)
	shape := shapeOf(reg, piece)
	hash := fnv.New64a()
	_, _ = hash.Write(binary.LittleEndian.AppendUint64([]byte(geography), uint64(index)))
	gen := kernel.NewStreams(seed).Derived(SettlementStream, hash.Sum64())
	roomy := func(cell kernel.Cell) bool {
		if !bounds.Contains(cell) || covered(cell) || space.Distance(cell.Hex, center) <= town.Radius {
			return false
		}
		for dir := range kernel.Dir(kernel.DirCount) {
			beside := space.Prisms{}.Neighbor(cell, dir).Cell
			if !bounds.Contains(beside) || covered(beside) {
				return false
			}
		}
		return true
	}
	for range world.LandmarkTries {
		distance := landmark.MinDistance + gen.IntN(landmark.MaxDistance-landmark.MinDistance+1)
		placement := Placement{
			Piece: landmark.Piece,
			At: kernel.Cell{
				Hex:   onRing(center, distance, gen.IntN(kernel.DirCount*distance)),
				Depth: landmark.MinDepth + gen.IntN(landmark.MaxDepth-landmark.MinDepth+1),
			},
			Rotation: kernel.Dir(gen.IntN(kernel.DirCount)),
		}
		fits := true
		for _, cell := range shape.cells {
			if !roomy(cell.at(placement.At, placement.Rotation)) {
				fits = false
				break
			}
		}
		if fits {
			return placement, nil
		}
	}
	return Placement{}, fmt.Errorf("gen: landmark %d of %q: no room for %q near %q in %d tries",
		index, geography, landmark.Piece, landmark.Near, world.LandmarkTries)
}

// onRing returns the hex at step along the ring of hexes at distance from center, counting from the hex
// distance steps east of it; step is below 6 x distance.
func onRing(center kernel.Hex, distance, step int) kernel.Hex {
	if distance == 0 {
		return center
	}
	corner := space.Rotate(kernel.Hex{Q: distance}, kernel.Dir(step/distance))
	next := space.Rotate(kernel.Hex{Q: distance}, kernel.Dir((step/distance+1)%kernel.DirCount))
	along := step % distance
	return kernel.Hex{
		Q: center.Q + corner.Q + (next.Q-corner.Q)*along/distance,
		R: center.R + corner.R + (next.R-corner.R)*along/distance,
	}
}

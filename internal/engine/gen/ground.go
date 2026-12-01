package gen

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// walking is the ID a space generation builds for its own reading knows its one move profile by.
// It names no content record: generation's profiles come from its parameters.
const walking kernel.ContentID = "walking"

// groundSpace returns a space over src for generation's own reading, stepping by move. Its edits
// may use only the terrains in terrains, which the caller may add to.
func groundSpace(src space.Source, move space.MoveProfile, terrains map[kernel.ContentID]space.Terrain) *space.Space {
	return space.New(src, space.Prisms{}, space.Fixed{
		Terrains: terrains,
		Moves:    map[kernel.ContentID]space.MoveProfile{walking: move},
	})
}

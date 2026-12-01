package test

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

world: content.#WorldDef

// A few chunks holding the three test places side by side, with no generated deep. A test that needs the
// deep sets world.geography and grows the world.
world: {
	cols:           70
	rows:           30
	min_depth:      0
	max_depth:      7
	fill:           "terrain.packed_clay"
	edge:           "terrain.packed_clay"
	open:           "terrain.air"
	keep_around:    "member_of"
	chunk_budget:   256
	near_chunks:    2
	pocket_chunks:  1
	pocket_exits:   4
	pocket_reach:   2
	lay_attempts:   20
	landmark_tries: 256
}

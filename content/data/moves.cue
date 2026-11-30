package data

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

moves: [string]: content.#MoveProfile

// How far a body climbs or falls in one step, in cells. A fall past max_step_down and up to
// max_drop is a drop.
moves: "move.walk": {
	max_step_up:   1
	max_step_down: 1
	max_drop:      8
}

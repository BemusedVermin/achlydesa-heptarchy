package test

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

sights: [string]: content.#SightProfile

// How far a body sees: radius hexes across, and depth depths up and down.
sights: {
	// The party's own view of the world.
	"sight.party": {radius: 6, depth: 6}
	// A party member looking for hostiles, and the bodies view.
	"sight.combat": {radius: 6, depth: 6}
	// What agents notice.
	"sight.agents": {radius: 8, depth: 6}
	// The body selectors (allies, enemies, witnesses), the same as the party's for every viewer.
	"sight.selectors": {radius: 6, depth: 6}
}

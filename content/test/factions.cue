package test

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

factions: [string]: content.#Faction

factions: {
	"faction.party": {name: "text.faction.party", hostile_to: ["faction.wild", "faction.crawling", "faction.clay"]}
	"faction.wild": {name: "text.faction.wild", hostile_to: ["faction.party", "faction.crawling", "faction.clay"]}
	// Moving clay: it fights the beasts and the party alike.
	"faction.clay": {
		name: "text.faction.clay"
		hostile_to: ["faction.party", "faction.wild", "faction.crawling"]
	}
	// The people of a town. They have no enemies yet: fighting and fleeing are not theirs.
	"faction.town": {name: "text.faction.town", hostile_to: []}
	// People who left a party: hostile to no one, and no one to them. Grudges are the memory's.
	"faction.deserters": {name: "text.faction.deserters", hostile_to: []}
	// A severed part that crawls off: hostile to everyone, itself included.
	"faction.crawling": {
		name: "text.faction.crawling"
		hostile_to: ["faction.party", "faction.wild", "faction.crawling", "faction.clay"]
	}
}

text: {
	"text.faction.clay":      "the moving clay"
	"text.faction.crawling":  "the crawling"
	"text.faction.deserters": "the deserters"
	"text.faction.party":     "the party"
	"text.faction.town":      "the townsfolk"
	"text.faction.wild":      "the wild"
}

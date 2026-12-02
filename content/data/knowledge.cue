package data

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

claims: [string]:    content.#Claim
origins: [string]:   content.#Origin
languages: [string]: content.#Language
knowledge: content.#KnowledgeConfig
agents:    content.#AgentsConfig

claims: {
	"claim.material": {name: "text.claim.material", value: "material"}
	"claim.name": name: "text.claim.name"
	// A thing is at a cell, written "q,r,depth". It moves, so a newer sighting replaces it.
	"claim.at": name:   "text.claim.at"
	"claim.dead": name: "text.claim.dead"
	// What a landmark gives: its affordance IDs, joined by commas.
	"claim.gives": name: "text.claim.gives"
	// How decayed the ground is at a cell: the geography's decay level there.
	"claim.ground": name: "text.claim.ground"
}

origins: {
	"origin.sweep": name: "text.origin.sweep"
	"origin.rumor": name: "text.origin.rumor"
	"origin.seen": name:  "text.origin.seen"
	"origin.told": name:  "text.origin.told"
}

languages: {
	"language.common": name: "text.language.common"
}

// First values, for tuning.
knowledge: {
	// A knower outside the party forgets the least sure, then the oldest, past this many facts.
	cap: 64
	// What the player's party and its members carry: they keep every fact.
	never_forgets: "never_forgets"
}

// First values, for tuning.
agents: {
	sight: "sight.agents"
	// What an agent records of a body it sees.
	at_claim:        "claim.at"
	dead_claim:      "claim.dead"
	seen_origin:     "origin.seen"
	seen_confidence: 1
	// What an agent records of a landmark it sees, and of the ground.
	gives_claim:  "claim.gives"
	ground_claim: "claim.ground"
	// A landmark believed this many cells away or fewer counts as near, for planning.
	near_radius: 1
	// A body seen this long ago, and not seen dead, is still believed near.
	hostile_ticks: 12
	// What an agent does to pass a fact on, and how much of its confidence the fact keeps when told.
	chat_goal:       "goal.chat"
	chat_action:     "action.chat"
	told_origin:     "origin.told"
	told_confidence: 0.6
	// Telling needs a language both know. A told fact keeps this share of its confidence at the lower
	// of the two levels, 1 to 3.
	language_shares: [0.4, 0.7, 1]
	// The goap planner's search caps and how many plans it remembers. Set trace_plans to log plans.
	goap_nodes: 400
	goap_depth: 8
	goap_cache: 256
}

text: {
	"text.claim.material":  "material"
	"text.claim.name":      "name"
	"text.claim.at":        "whereabouts"
	"text.claim.dead":      "death"
	"text.claim.gives":     "what it gives"
	"text.claim.ground":    "how decayed the ground is"
	"text.origin.sweep":    "a sweep"
	"text.origin.rumor":    "a rumor"
	"text.origin.seen":     "sight"
	"text.origin.told":     "being told"
	"text.language.common": "the common tongue"
}

package data

import (
	"github.com/bemusedvermin/achlydesa-heptarchy/content/lib"
	"github.com/bemusedvermin/achlydesa-heptarchy/internal/content"
)

steps: [string]: content.#StepDef
steps: lib.steps
steps: {
	// Rest in the nearest bed giving the affordance within reach hexes: rules/rest.star.
	rest: {
		rule:       "rest.rest"
		check:      "rest.no_bed"
		impossible: "rest.no_bed"
		params: {who: "entities", affordance: "text", reach: "int"}
	}
}

pickers: [string]: content.#PickerDef
pickers: {
	// Step away from the hostiles believed near, by the move profile, or hand the body to the
	// fighter controller when no step gets it farther: content/lib/pickers.star.
	flee: {
		pick:     "pickers.flee"
		finished: "pickers.flee_finished"
		params: {move: "move.walk", fighter: "hunt"}
	}
}

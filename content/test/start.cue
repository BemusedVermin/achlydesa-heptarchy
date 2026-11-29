package test

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

start: content.#Start

// The party starts in the test hall. Tests that start elsewhere set start.place.
start: {
	place: "place.test.hall"
	mark:  "party_start"
	party: "template.party.main"
}

package data

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

actions: [string]: content.#ActionDef

actions: {
	// A step: one body channel, lands at once, then the body recovers for a step's worth of ticks.
	"action.step": {
		name: "text.action.step"
		key:  "step"
		uses: [{tag: "body", count: 1}]
		target:   "direction"
		windup:   "0"
		recovery: "rule.slowed ? step_ticks * 2 : step_ticks"
		on_land: [{do: "step", params: {}}]
		tags: ["movement"]
	}
	// Tell a near body one thing the speaker knows. The tell effect picks the fact when it lands.
	"action.chat": {
		name: "text.action.chat"
		key:  "chat"
		uses: [{tag: "body", count: 1}]
		target:   "body"
		range:    2
		sight:    true
		windup:   "0"
		recovery: "step_ticks"
		on_land: [{do: "tell", params: {}}]
		tags: ["speech"]
	}
	// Take, put and consume are open to anyone next to what they act on, agent or party alike.
	"action.take": {
		name: "text.action.take"
		key:  "take"
		uses: [{tag: "grant:action", count: 1}]
		target: "body"
		targets: {thing: true, tags: ["stock"]}
		range: 1
		choices: ["ware"]
		windup:   "0"
		recovery: "2"
		on_land: [{do: "take", params: {choice: "ware", count: "1"}}]
	}
	"action.put": {
		name: "text.action.put"
		key:  "put"
		uses: [{tag: "grant:action", count: 1}]
		target: "body"
		targets: {thing: true, tags: ["stock"]}
		range: 1
		choices: ["carried"]
		windup:   "0"
		recovery: "2"
		on_land: [{do: "put", params: {choice: "carried", count: "1"}}]
	}
	// A hauler's put into a store, which meets some of its want to haul.
	"action.stow_water": {
		name: "text.action.stow_water"
		key:  "stow_water"
		uses: [{tag: "grant:action", count: 1}]
		target: "body"
		targets: {thing: true, tags: ["stock"]}
		range: 1
		choices: ["carried"]
		windup:   "0"
		recovery: "2"
		on_land: [
			{do: "put", params: {choice: "carried", count: "1"}},
			{do: "satisfy", params: {bodies: "self", drive: "drive.haul_water", amount: "1"}},
		]
	}
	"action.stow_food": {
		name: "text.action.stow_food"
		key:  "stow_food"
		uses: [{tag: "grant:action", count: 1}]
		target: "body"
		targets: {thing: true, tags: ["stock"]}
		range: 1
		choices: ["carried"]
		windup:   "0"
		recovery: "2"
		on_land: [
			{do: "put", params: {choice: "carried", count: "1"}},
			{do: "satisfy", params: {bodies: "self", drive: "drive.haul_food", amount: "1"}},
		]
	}
	"action.consume": {
		name: "text.action.consume"
		key:  "consume"
		uses: [{tag: "grant:action", count: 1}]
		target: "self"
		choices: ["carried"]
		windup:   "0"
		recovery: "2"
		on_land: [{do: "consume", params: {choice: "carried"}}]
	}
	// Sleep where there is a place to rest: the long recovery is the sleep. First values, for tuning.
	"action.sleep": {
		name: "text.action.sleep"
		key:  "sleep"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "0"
		recovery: "12"
		on_land: [{do: "satisfy", params: {bodies: "self", drive: "drive.rest", amount: "100"}}]
	}
	// Rest a day in a bed: it mends damaged parts a little, never a severed one, rests the body and
	// makes the bed where the party wakes after a wipe. First values, for tuning.
	"action.rest": {
		name: "text.action.rest"
		key:  "rest"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "0"
		recovery: "240"
		on_land: [
			{do: "set_rest_place", params: {affordance: "affordance.rest", range: "2"}},
			{do: "heal", params: {parts: "self:all", amount: "1"}},
			{do: "satisfy", params: {bodies: "self", drive: "drive.rest", amount: "100"}},
		]
		tags: ["rest"]
	}
	// Pray at a shrine. First values, for tuning.
	"action.worship": {
		name: "text.action.worship"
		key:  "worship"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "0"
		recovery: "6"
		on_land: [{do: "satisfy", params: {bodies: "self", drive: "drive.faith", amount: "100"}}]
	}
	// Work a stretch at a place of work. What it makes is not modelled yet.
	"action.work": {
		name: "text.action.work"
		key:  "work"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "0"
		recovery: "12"
		on_land: []
	}
	// Consume a corpse next to the body: it leaves the world and satisfies the want of the dead and
	// hunger. A drive the body lacks is left alone.
	"action.consume_corpse": {
		name: "text.action.consume_corpse"
		key:  "consume_corpse"
		uses: [{tag: "body", count: 1}]
		target: "body"
		targets: {corpse: true}
		range:    1
		windup:   "0"
		recovery: "6"
		on_land: [
			{do: "satisfy", params: {bodies: "self", drive: "drive.the_dead", amount: "100"}},
			{do: "satisfy", params: {bodies: "self", drive: "drive.food", amount: "100"}},
			{do: "remove_corpse", params: {}},
		]
	}
}

text: {
	"text.action.chat":           "Chat"
	"text.action.step":           "Step"
	"text.action.take":           "Take"
	"text.action.put":            "Put"
	"text.action.stow_water":     "Stow water"
	"text.action.stow_food":      "Stow food"
	"text.action.consume":        "Consume"
	"text.action.sleep":          "Sleep"
	"text.action.rest":           "Rest"
	"text.action.worship":        "Worship"
	"text.action.work":           "Work"
	"text.action.consume_corpse": "Consume a corpse"
}

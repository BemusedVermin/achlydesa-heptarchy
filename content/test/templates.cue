package test

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

templates: [string]: content.#Template

// A drop of two cells or more hurts the legs, by a cell less than it fell. Placeholder numbers.
_fallInjury: {
	on:   "explore.fell"
	role: "target"
	if:   "cells >= 2"
	do: [{do: "damage", params: {parts: "target:legs", amount: "cells - 1"}}]
}

// A body that dies gives the dead from that tick, which moving clay needs.
_corpseGivesDead: {
	on:   "combat.body_died"
	if:   ""
	role: "target"
	do: [{do: "afford", params: {bodies: "target", affordance: "affordance.the_dead"}}]
}

// Being hit raises safety, which is terror. A template whose bodies carry drive.safety lists it.
_terrorOnHit: {
	on:   "combat.part_damaged"
	if:   ""
	role: "target"
	do: [{do: "satisfy", params: {bodies: "target", drive: "drive.safety", amount: "-2"}}]
}

// Seeing a neighbour die raises safety in those who see it. The template of the body that dies lists
// it. Placeholder amount.
_terrorOnDeath: {
	on:   "combat.body_died"
	if:   ""
	role: "target"
	do: [{do: "satisfy", params: {bodies: "witnesses", drive: "drive.safety", amount: "-3"}}]
}

// A body takes a part it severed as its own, gaining that part's action.
_clayTakesPart: {
	on:   "combat.part_severed"
	if:   ""
	role: "source"
	do: [{do: "attach_part", params: {from: "severed", to: "source"}}]
}

// What a person knows: the seven forms (tagged form in forms.cue), a step, and the types innate to a
// body. The design gives everyone Cut and Name, and the Reaper Press (the thrukk grip). Relic is
// innate to grafts: the type choice offers it to a body that carries one.
_actions: [
	"action.step", "action.strike", "action.sweep", "action.sever", "action.pin", "action.stand",
	"action.give", "action.graft", "action.take", "action.put", "action.consume", "action.rest",
	"action.hire", "action.pay",
]
_innateTypes: ["type.cut", "type.name", "type.press"]

_#Person: {
	actions:   _actions
	body:      "body.human"
	protected: true
	faction:   "faction.party"
	tags: ["graftable"]
	lists: types: _innateTypes
	triggers: [_fallInjury, _corpseGivesDead, _terrorOnDeath]
	...
}

_#Hunter: {
	actor: controller: string | *"hunt"
	actions: [...string] | *["action.step", "action.strike"]
	lists: types: ["type.cut"]
	faction: string | *"faction.wild"
	...
}

// A creature with a mind: it fights through goal.fight, weighed against its drives.
_#Minded: _#Hunter & {
	actor: controller: "mind"
	mind: planner:     "htn"
}

// A resident of a town, on the mind controller and the HTN planner. A role is a template with
// drive weights: what a body carries decides which goals apply to it. Weights are first values, for
// tuning; a role's work weighs less than the needs once they press.
_#Resident: {
	actor: controller: "mind"
	mind: {
		planner: "htn"
		languages: [{language: "language.common", level: 3}]
	}
	body:    "body.human"
	faction: "faction.town"
	actions: [...string] | *[
		"action.step", "action.take", "action.put", "action.stow_water", "action.stow_food", "action.consume",
		"action.sleep", "action.worship", "action.work", "action.chat",
	]
	triggers: [_corpseGivesDead, _terrorOnHit, _terrorOnDeath]
	...
}

// A person the party can hire. The party feeds a recruit it hires, so it carries no needs but pay and
// work, and it fights for the party once hired.
_#Recruit: _#Resident & {
	tags: ["hirable", "graftable"]
	actions: [
		"action.step", "action.strike", "action.work", "action.chat", "action.grumble", "action.rob", "action.quit",
	]
	lists: types: ["type.cut"]
	...
}

_residentNeeds: {
	"drive.water":  1
	"drive.food":   1
	"drive.rest":   1
	"drive.faith":  1
	"drive.safety": 1
}

_partyNeeds: {
	"drive.water": 1
	"drive.food":  1
	"drive.rest":  1
}

templates: {
	"template.person.resident": _#Resident & {
		name: "text.template.person.resident"
		appearance: {glyph: "p", color: "white"}
		drives: _residentNeeds & {"drive.work": 0.3}
	}
	"template.person.hauler": _#Resident & {
		name: "text.template.person.hauler"
		appearance: {glyph: "h", color: "cyan"}
		drives: _residentNeeds & {"drive.haul_water": 0.3}
	}
	"template.person.farmer": _#Resident & {
		name: "text.template.person.farmer"
		appearance: {glyph: "f", color: "green"}
		drives: _residentNeeds & {"drive.haul_food": 0.3}
	}
	// The people the party can hire: what each wants, and how many payments a hire asks. First values,
	// for tuning.
	"template.person.guard": _#Recruit & {
		name: "text.template.person.guard"
		appearance: {glyph: "g", color: "red"}
		drives: {"drive.pay": 1, "drive.work": 0.3, "drive.greed": 0.4, "drive.loyalty": 0.8}
		recruit: {wants: [{tag: "lees", count: 1}], worth: 2}
	}
	"template.person.miner": _#Recruit & {
		name: "text.template.person.miner"
		appearance: {glyph: "m", color: "yellow"}
		drives: {"drive.pay": 1, "drive.work": 0.3, "drive.greed": 1, "drive.loyalty": 0.4}
		recruit: {wants: [{tag: "fuel", count: 1}], worth: 3}
	}
	"template.person.field_hand": _#Recruit & {
		name: "text.template.person.field_hand"
		appearance: {glyph: "h", color: "green"}
		drives: {"drive.pay": 1, "drive.work": 0.3, "drive.greed": 0.3, "drive.loyalty": 1}
		recruit: {wants: [{tag: "edible", count: 1}], worth: 2}
	}
	"template.person.reaper": _#Person & {
		drives: _partyNeeds
		name:   "text.template.person.reaper"
		appearance: {glyph: "@", color: "red"}
		actor: controller: "player"
	}
	"template.person.salken": _#Person & {
		drives: _partyNeeds
		name:   "text.template.person.salken"
		appearance: {glyph: "@", color: "cyan"}
		actor: controller: "follow"
	}
	// A creature of the soop, all clay.
	"template.creature.moving_clay": _#Minded & {
		actions: ["action.step", "action.strike", "action.consume_corpse"]
		faction: "faction.clay"
		drives: {"drive.the_dead": 1, "drive.safety": 0.5}
		name: "text.template.creature.moving_clay"
		appearance: {glyph: "c", color: "yellow"}
		body: "body.moving_clay"
		triggers: [_corpseGivesDead, _terrorOnHit, _terrorOnDeath]
	}
	// An exotic recruit: moving clay tamed to the party. It wants bone, hungers for the dead, and takes
	// a part it severs as its own. It has no graftable tag. First values.
	"template.creature.tamed_clay": _#Minded & {
		faction: "faction.town"
		name:    "text.template.creature.tamed_clay"
		appearance: {glyph: "c", color: "yellow"}
		body: "body.moving_clay"
		tags: ["hirable"]
		actions: [
			"action.step", "action.strike", "action.sever", "action.consume_corpse", "action.work",
			"action.grumble", "action.quit",
		]
		lists: types: ["type.cut"]
		drives: {"drive.pay": 1, "drive.the_dead": 1, "drive.work": 0.3, "drive.loyalty": 0.8}
		recruit: {wants: [{tag: "bone", count: 1}], worth: 3}
		triggers: [_clayTakesPart, _corpseGivesDead, _terrorOnHit, _terrorOnDeath]
	}
	// A thing of the deep that has never died. A part cut off it sometimes crawls away and fights.
	// The 0.3 is a placeholder.
	"template.creature.remnant": _#Minded & {
		drives: {"drive.old_ground": 1, "drive.safety": 0.5}
		name: "text.template.creature.remnant"
		appearance: {glyph: "r", color: "magenta"}
		body: "body.remnant"
		triggers: [{
			on:   "combat.part_severed"
			role: "target"
			if:   "roll < 0.3"
			do: [{do: "spawn_from_part", params: {faction: "faction.crawling", controller: "hunt"}}]
		}, _corpseGivesDead, _terrorOnHit, _terrorOnDeath]
	}
	// A flesh creature with a skull and an eye: Press cracks the bone, Light blinds the eye.
	"template.creature.beast": _#Minded & {
		actions: ["action.step", "action.strike", "action.consume_corpse"]
		drives: {"drive.food": 1, "drive.safety": 1}
		name: "text.template.creature.beast"
		appearance: {glyph: "b", color: "red"}
		body: "body.beast"
		triggers: [_corpseGivesDead, _terrorOnHit, _terrorOnDeath]
	}
	// What a remnant's arm fights as once it crawls off (its part's crawls_as): the arm is its whole
	// body, so it has none of its own, and spawn_from_part gives its faction and controller. It knows
	// every form its one action grant can pay for (Strike, Sever, Pin), swung with Cut, and has no
	// crawls tag, so Stand does not freeze it.
	"template.crawling.remnant_arm": {
		name: "text.template.crawling.remnant_arm"
		appearance: {glyph: "a", color: "magenta"}
		actions: ["action.strike", "action.sever", "action.pin"]
		lists: types: ["type.cut"]
	}
	// A human body with no controller of its own, for tests to swing at.
	"template.test.dummy": {
		name: "text.template.test.dummy"
		appearance: {glyph: "d", color: "white"}
		actor: controller: "idle"
		body: "body.human"
		tags: ["graftable"]
	}
	// A body that crawls, for Stand to freeze.
	"template.test.crawler": {
		name: "text.template.test.crawler"
		appearance: {glyph: "c", color: "white"}
		actor: controller: "idle"
		body: "body.human"
		tags: ["crawls"]
	}
	// A well refills on its own. A cistern and a larder are containers: what is in them is what
	// someone carried there, so the cistern starts empty. The numbers are placeholders.
	"template.source.well": {
		name: "text.template.source.well"
		appearance: {glyph: "o", color: "blue"}
		source: {item: "item.water", max: 20, refill: "2"}
		affordances: ["affordance.water"]
		tags: ["stock"]
	}
	"template.container.cistern": {
		name: "text.template.container.cistern"
		appearance: {glyph: "u", color: "blue"}
		container: true
		capacity:  30
		affordances: ["affordance.water", "affordance.store", "affordance.water_store"]
		tags: ["stock"]
	}
	"template.source.lake": {
		name: "text.template.source.lake"
		appearance: {glyph: "~", color: "blue"}
		source: {item: "item.water", max: 200, refill: "10"}
		affordances: ["affordance.water", "affordance.water_source"]
		tags: ["stock"]
	}
	"template.source.field": {
		name: "text.template.source.field"
		appearance: {glyph: "\"", color: "green"}
		source: {item: "item.ration", max: 30, refill: "1"}
		affordances: ["affordance.food", "affordance.food_source", "affordance.work"]
		tags: ["stock"]
	}
	"template.container.coal_pile": {
		name: "text.template.container.coal_pile"
		appearance: {glyph: "^", color: "white"}
		container: true
		affordances: ["affordance.store", "affordance.work"]
		tags: ["stock"]
		inventory: [{item: "item.coal", count: 20}]
	}
	"template.container.larder": {
		name: "text.template.container.larder"
		appearance: {glyph: "u", color: "yellow"}
		container: true
		capacity:  30
		affordances: ["affordance.food", "affordance.store", "affordance.food_store"]
		tags: ["stock"]
		inventory: [{item: "item.ration", count: 5}]
	}
	"template.party.main": {
		party: members: ["template.person.reaper", "template.person.salken"]
		// A few of each consumable to start with.
		inventory: [
			{item: "item.coal", count: 3},
			{item: "item.salk_dust", count: 3},
			{item: "item.lake_water", count: 3},
			{item: "item.ration", count: 6},
			{item: "item.daylight_jar", count: 3},
			{item: "item.violet_blood", count: 3},
			{item: "item.lees", count: 3},
		]
	}
}

text: {
	"text.template.creature.remnant":     "The remnant"
	"text.template.creature.beast":       "The beast"
	"text.template.crawling.remnant_arm": "A crawling arm"
	"text.template.test.dummy":           "Dummy"
	"text.template.creature.moving_clay": "Moving clay"
	"text.template.creature.tamed_clay":  "A tamed moving clay"
	"text.template.test.crawler":         "Crawler"
	"text.template.person.reaper":        "The Reaper"
	"text.template.person.salken":        "Salken"
	"text.template.unknown":              "Someone"
	"text.template.person.resident":      "A resident"
	"text.template.person.hauler":        "A hauler"
	"text.template.person.farmer":        "A farmer"
	"text.template.person.guard":         "A guard"
	"text.template.person.miner":         "A miner"
	"text.template.person.field_hand":    "A field hand"
	"text.template.source.well":          "A well"
	"text.template.container.cistern":    "A cistern"
	"text.template.container.larder":     "A larder"
	"text.template.source.lake":          "A lake"
	"text.template.source.field":         "A field"
	"text.template.container.coal_pile":  "A coal pile"
}

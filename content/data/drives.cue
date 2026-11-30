package data

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

drives: [string]: content.#Drive

// A level counts roughly the phases a drive has gone unmet; a day is four phases. First values, for
// tuning. A need's thresholds harm the vital torso every phase they hold, so going without kills,
// slowly.
drives: {
	"drive.water": {
		name: "text.drive.water"
		kind: "need"
		rise: "1"
		urge: "min(level / 12, 1)"
		thresholds: [{at: 8, do: [{do: "add_status", params: {bodies: "self", status: "status.slowed", ticks: "120"}}]}, {at: 12, do: [{do: "damage", params: {parts: "self:torso", amount: "1"}}]}]
	}
	"drive.food": {
		name: "text.drive.food"
		kind: "need"
		rise: "1"
		urge: "min(level / 40, 1)"
		thresholds: [{at: 20, do: [{do: "add_status", params: {bodies: "self", status: "status.slowed", ticks: "120"}}]}, {at: 40, do: [{do: "damage", params: {parts: "self:torso", amount: "1"}}]}]
	}
	"drive.rest": {
		name: "text.drive.rest"
		kind: "need"
		rise: "1"
		urge: "min(level / 8, 1)"
		thresholds: [{at: 12, do: [{do: "add_status", params: {bodies: "self", status: "status.slowed", ticks: "120"}}]}, {at: 24, do: [{do: "damage", params: {parts: "self:torso", amount: "1"}}]}]
	}
	// Terror. Raised by events (being hit), and it fades by one a phase.
	"drive.safety": {
		name: "text.drive.safety"
		kind: "need"
		rise: "-1"
		urge: "min(level / 4, 1)"
	}
	// Moving clay's want of the dead: met by consuming a corpse.
	"drive.the_dead": {
		name: "text.drive.the_dead"
		kind: "need"
		rise: "1"
		urge: "min(level / 8, 1)"
	}
	// A remnant's want of undecayed ground: it rises a phase at a time in decayed ground and falls
	// in undecayed ground.
	"drive.old_ground": {
		name: "text.drive.old_ground"
		kind: "need"
		rise: "decay > 0 ? 1 : -1"
		urge: "min(level / 4, 1)"
	}
	// Faith, met at a shrine. First values, for tuning.
	"drive.faith": {
		name: "text.drive.faith"
		kind: "need"
		rise: "0.25"
		urge: "min(level / 20, 1)"
	}
	// A hauler's want of stock in a store. It rises while the hauler has not stowed lately, up to a
	// cap, and each stowing meets some of it, so hauling stops when the want is met or the store has
	// no room. First values, for tuning.
	"drive.haul_water": {
		name: "text.drive.haul_water"
		kind: "desire"
		rise: "level < 8 ? 4 : 0"
		urge: "min(level / 8, 1)"
	}
	"drive.haul_food": {
		name: "text.drive.haul_food"
		kind: "desire"
		rise: "level < 8 ? 4 : 0"
		urge: "min(level / 8, 1)"
	}
	"drive.work": {
		name: "text.drive.work"
		kind: "desire"
		urge: "1"
	}
	// Rises a phase at a time since the last payment, and is met by being paid.
	"drive.pay": {
		name: "text.drive.pay"
		kind: "desire"
		rise: "1"
		urge: "min(level / 10, 1)"
	}
	// Temperaments: they do not move, and a recruit's weight on each decides how it acts as pay goes
	// unmet. Greed takes from the party on the way out; loyalty puts the leaving off.
	"drive.greed": {
		name: "text.drive.greed"
		kind: "desire"
		urge: "1"
	}
	"drive.loyalty": {
		name: "text.drive.loyalty"
		kind: "desire"
		urge: "1"
	}
}

// An individual's weight lies between half and one and a half times its template's.
agents: weight: "typical * (0.5 + roll)"

// A planner counts a drive as met while its level is under one phase's rise.
agents: met: "level < 1"

text: {
	"text.drive.water":      "water"
	"text.drive.food":       "food"
	"text.drive.rest":       "rest"
	"text.drive.safety":     "safety"
	"text.drive.the_dead":   "the dead"
	"text.drive.old_ground": "old ground"
	"text.drive.pay":        "pay"
	"text.drive.faith":      "faith"
	"text.drive.haul_water": "hauling water"
	"text.drive.haul_food":  "hauling food"
	"text.drive.work":       "work"
	"text.drive.greed":      "greed"
	"text.drive.loyalty":    "loyalty"
}

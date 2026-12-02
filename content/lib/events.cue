package lib

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

// events declares every kind of event the game and its rules emit, by kind, with the parameters
// each carries. A rule's emit names one of these, and a trigger's on names one of these or one of
// the engine's own. A content set takes them as its own.
events: [string]: content.#EventDef
events: {
	"actions.started": params: {
		source:     "entity", action: "id", target: "entity", tick: "int", lands: "int"
		autonomous: "flag", line:     "text"
	}
	"actions.missed": params: {
		source: "entity", action: "id", target: "entity", tick: "int", line: "text", reason: "text"
	}
	"agents.plan_made": params: {agent: "entity", goal: "id", steps: "ids", tick: "int"}
	"core.rejected": params: {command: "string", reason: "text"}
	"clock.phase_started": params: {day: "int", phase: "id"}
	"clock.day_started": params: {day: "int"}
	"clock.export_began": params: {day: "int", count: "int"}
	"combat.part_damaged": params: {
		body:   "entity", part: "entity", amount: "int", integrity: "int", choices: "choices"
		source: "entity", tick: "int", line:      "text"
	}
	"combat.part_severed": params: {
		body: "entity", part: "entity", cause: "string", source: "entity", tick: "int", line: "text"
	}
	"combat.part_attached": params: {
		body: "entity", part: "entity", from: "string", source: "entity", tick: "int"
	}
	"combat.status_added": params: {
		body: "entity", status: "id", until: "int", source: "entity", tick: "int", line: "text"
	}
	"combat.alert_started": params: {party: "entity", hostile: "entity", name: "string", tick: "int"}
	"combat.alert_ended": params: {party: "entity", tick: "int"}
	"combat.body_died": params: {body: "entity", name: "string", tick: "int"}
	"combat.body_downed": params: {body: "entity", name: "string", tick: "int"}
	"combat.party_wiped": params: {party: "entity", tick: "int"}
	"effects.channels_locked": params: {channels: "entities", ticks: "int", tick: "int"}
	"effects.actions_interrupted": params: {actors: "entities", tick: "int"}
	"effects.channels_delayed": params: {channels: "entities", ticks: "int", tick: "int"}
	"effects.channels_readied": params: {channels: "entities", tick: "int"}
	"explore.control_changed": params: {party: "entity", mode: "string", by: "string"}
	"explore.leader_changed": params: {party: "entity", leader: "entity", name: "string"}
	"explore.party_woke": params: {party: "entity", at: "cell", tick: "int"}
	"explore.moved": params: {source: "entity", from: "cell", to: "cell", kind: "string"}
	"explore.fell": params: {body: "entity", cells: "int"}
	"knowledge.fact_learned": params: {knower: "entity", fact: "fact"}
	"knowledge.fact_noticed": params: {fact: "fact", shown: "string"}
	"timeline.ready": params: {source: "entity", tick: "int"}
	"timeline.action_landed": params: {kind: "string", source: "entity", target: "entity", tick: "int"}
	"timeline.action_canceled": params: {
		kind: "string", source: "entity", target: "entity", tick: "int", reason: "text", line: "text"
	}
	// The engine's store emits these four. A trigger on one sees the entity as its target.
	"store.spawned": params: {entity: "entity", template: "id"}
	"store.despawned": params: {entity: "entity"}
	"store.tag_expired": params: {entity: "entity", tag: "string"}
	"store.changed": params: {entity: "entity", field: "string"}
}

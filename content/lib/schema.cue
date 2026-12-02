// Package lib is the content library: the mechanics both content sets share, with no tuning numbers.
package lib

import (
	"github.com/bemusedvermin/achlydesa-heptarchy/content/lib/observe"
	"github.com/bemusedvermin/achlydesa-heptarchy/internal/content"
)

// schema is the state the library's mechanics read and write. A content set takes it as its own.
schema: content.#SchemaDef & {
	// Entities spawn from templates, from body part templates (a part is an entity of its own) and
	// from places (a landmark is the entity of its place).
	templates: ["templates", "parts", "places"]
	fields: {
		// How an entity is drawn: one grapheme for the terminal, a color, and a sprite.
		glyph: {kind: "string", from: "appearance.glyph"}
		color: {kind: "string", from: "appearance.color"}
		sprite: {kind: "string", from: "appearance.sprite"}
		// The side ("faction." ID) a body fights for.
		faction: {kind: "id", from: "faction"}
		// What a part gives its body, by grant kind: the ability to act, to aim, or speed.
		grants: {kind: "counter", from: "grants", key: "kind", count: "value"}
	}
	tags: [
		// A knower that keeps every fact it learns and has what it learns told to the player.
		observe.neverForgets,
	]
	relations: [
		// From a body part to the body it is attached to: the timeline's channel relation.
		"part_of",
		// From a party member to its party.
		"member_of",
	]
}

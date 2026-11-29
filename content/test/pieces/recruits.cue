package test

// A house with a person the party can hire standing in it.
pieces: {
	"piece.house_guard": _#Piece & {
		name: "text.piece.house_guard"
		marks: {"b": "bed", "g": "guard"}
		affordances: "b": ["affordance.rest"]
		spawns: "g": "template.person.guard"
		layers: [{
			depth: 0
			rows: [
				"#####",
				"#.bg#",
				"#...#",
				"##+##",
			]
		}]
	}
	"piece.house_miner": _#Piece & {
		name: "text.piece.house_miner"
		marks: {"b": "bed", "m": "miner"}
		affordances: "b": ["affordance.rest"]
		spawns: "m": "template.person.miner"
		layers: [{
			depth: 0
			rows: [
				"#####",
				"#.bm#",
				"#...#",
				"##+##",
			]
		}]
	}
	"piece.house_field_hand": _#Piece & {
		name: "text.piece.house_field_hand"
		marks: {"b": "bed", "h": "field_hand"}
		affordances: "b": ["affordance.rest"]
		spawns: "h": "template.person.field_hand"
		layers: [{
			depth: 0
			rows: [
				"#####",
				"#.bh#",
				"#...#",
				"##+##",
			]
		}]
	}
	"piece.house_tamed_clay": _#Piece & {
		name: "text.piece.house_tamed_clay"
		marks: {"b": "bed", "c": "clay"}
		affordances: "b": ["affordance.rest"]
		spawns: "c": "template.creature.tamed_clay"
		layers: [{
			depth: 0
			rows: [
				"#####",
				"#.bc#",
				"#...#",
				"##+##",
			]
		}]
	}
}

text: {
	"text.piece.house_tamed_clay": "A tamed clay's house"
	"text.piece.house_guard":      "A guard's house"
	"text.piece.house_miner":      "A miner's house"
	"text.piece.house_field_hand": "A field hand's house"
}

package test

import "github.com/bemusedvermin/achlydesa-heptarchy/internal/content"

affordances: [string]: content.#Affordance

// What a landmark gives: a template's affordances, a place's marked cells, or an afford effect name
// them, and agents remember what they see giving each. A source or container sensed giving an
// affordance that names an item tag gives it only while it holds such an item.
affordances: {
	"affordance.water": {name: "text.affordance.water", item: "drinkable"}
	"affordance.food": {name: "text.affordance.food", item: "edible"}
	"affordance.store": name:    "text.affordance.store"
	"affordance.rest": name:     "text.affordance.rest"
	"affordance.worship": name:  "text.affordance.worship"
	"affordance.the_dead": name: "text.affordance.the_dead"
	"affordance.work": name:     "text.affordance.work"
	"affordance.water_source": {name: "text.affordance.water_source", item: "drinkable"}
	"affordance.water_store": {name: "text.affordance.water_store", room: true}
	"affordance.food_source": {name: "text.affordance.food_source", item: "edible"}
	"affordance.food_store": {name: "text.affordance.food_store", room: true}
}

text: {
	"text.affordance.water":        "water"
	"text.affordance.food":         "food"
	"text.affordance.store":        "storage"
	"text.affordance.rest":         "rest"
	"text.affordance.worship":      "worship"
	"text.affordance.the_dead":     "the dead"
	"text.affordance.work":         "work"
	"text.affordance.water_source": "a source of water"
	"text.affordance.water_store":  "a store of water"
	"text.affordance.food_source":  "a source of food"
	"text.affordance.food_store":   "a store of food"
}

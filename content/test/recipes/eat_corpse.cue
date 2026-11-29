package test

// A beast's hunger. These IDs sort before recipe.eat, so they are tried first.
recipes: {
	"recipe.beast_eat": {
		goal: "goal.eat"
		when: "known[\"affordance.the_dead\"] && !near[\"affordance.the_dead\"]"
		steps: [{operator: "operator.go_to_dead"}, {recipe: "recipe.beast_eat_near"}]
	}
	"recipe.beast_eat_near": {
		goal: "goal.eat"
		when: "near[\"affordance.the_dead\"]"
		steps: [{operator: "operator.eat_corpse"}]
	}
	"recipe.beast_eat_search": {
		goal: "goal.eat"
		when: "!known[\"affordance.the_dead\"]"
		steps: [{operator: "operator.wander_dead"}]
	}
}

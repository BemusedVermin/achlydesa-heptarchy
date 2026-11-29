package data

recipes: {
	"recipe.work": {
		goal: "goal.work"
		when: "known[\"affordance.work\"] && !near[\"affordance.work\"]"
		steps: [{operator: "operator.go_to_work"}, {recipe: "recipe.work_at_work"}]
	}
	"recipe.work_at_work": {
		goal: "goal.work"
		when: "near[\"affordance.work\"]"
		steps: [{operator: "operator.work"}]
	}
	"recipe.worship": {
		goal: "goal.worship"
		when: "known[\"affordance.worship\"] && !near[\"affordance.worship\"]"
		steps: [{operator: "operator.go_to_worship"}, {recipe: "recipe.worship_at_shrine"}]
	}
	"recipe.worship_at_shrine": {
		goal: "goal.worship"
		when: "near[\"affordance.worship\"]"
		steps: [{operator: "operator.worship"}]
	}
	"recipe.worship_search": {
		goal: "goal.worship"
		when: "!known[\"affordance.worship\"]"
		steps: [{operator: "operator.wander_worship"}]
	}
}

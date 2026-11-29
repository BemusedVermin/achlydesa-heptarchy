package test

recipes: {
	// Not carrying any: walk to the nearest believed source, take some, and walk it to a store.
	"recipe.haul_water": {
		goal: "goal.haul_water"
		when: "has[\"drinkable\"] == 0 && known[\"affordance.water_source\"] && known[\"affordance.water_store\"] && !near[\"affordance.water_source\"]"
		steps: [
			{operator: "operator.go_to_water_source"}, {recipe: "recipe.haul_water_at_source"},
		]
	}
	"recipe.haul_water_at_source": {
		goal: "goal.haul_water"
		when: "has[\"drinkable\"] == 0 && known[\"affordance.water_store\"] && near[\"affordance.water_source\"]"
		steps: [{operator: "operator.take_water_source"}, {recipe: "recipe.haul_water_carried"}]
	}
	"recipe.haul_water_carried": {
		goal: "goal.haul_water"
		when: "has[\"drinkable\"] > 0 && known[\"affordance.water_store\"] && !near[\"affordance.water_store\"]"
		steps: [{operator: "operator.go_to_water_store"}, {operator: "operator.stow_water"}]
	}
	"recipe.haul_water_at_store": {
		goal: "goal.haul_water"
		when: "has[\"drinkable\"] > 0 && near[\"affordance.water_store\"]"
		steps: [{operator: "operator.stow_water"}]
	}
	"recipe.haul_water_search": {
		goal: "goal.haul_water"
		when: "!known[\"affordance.water_source\"] && has[\"drinkable\"] == 0"
		steps: [{operator: "operator.wander_water_source"}]
	}
	// Not carrying any: walk to the nearest believed source, take some, and walk it to a store.
	"recipe.haul_food": {
		goal: "goal.haul_food"
		when: "has[\"edible\"] == 0 && known[\"affordance.food_source\"] && known[\"affordance.food_store\"] && !near[\"affordance.food_source\"]"
		steps: [
			{operator: "operator.go_to_food_source"}, {recipe: "recipe.haul_food_at_source"},
		]
	}
	"recipe.haul_food_at_source": {
		goal: "goal.haul_food"
		when: "has[\"edible\"] == 0 && known[\"affordance.food_store\"] && near[\"affordance.food_source\"]"
		steps: [{operator: "operator.take_food_source"}, {recipe: "recipe.haul_food_carried"}]
	}
	"recipe.haul_food_carried": {
		goal: "goal.haul_food"
		when: "has[\"edible\"] > 0 && known[\"affordance.food_store\"] && !near[\"affordance.food_store\"]"
		steps: [{operator: "operator.go_to_food_store"}, {operator: "operator.stow_food"}]
	}
	"recipe.haul_food_at_store": {
		goal: "goal.haul_food"
		when: "has[\"edible\"] > 0 && near[\"affordance.food_store\"]"
		steps: [{operator: "operator.stow_food"}]
	}
	"recipe.haul_food_search": {
		goal: "goal.haul_food"
		when: "!known[\"affordance.food_source\"] && has[\"edible\"] == 0"
		steps: [{operator: "operator.wander_food_source"}]
	}
}

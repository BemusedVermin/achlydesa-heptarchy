package data

recipes: "recipe.fight": {
	goal: "goal.fight"
	steps: [{operator: "operator.engage"}]
}

// Run: one step away from the hostiles believed near. The plan is made again at the next decision,
// so a body keeps running while its terror lasts.
recipes: "recipe.flee": {
	goal: "goal.flee"
	steps: [{operator: "operator.flee"}]
}

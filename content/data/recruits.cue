package data

// Hiring a person, paying them, and their pay going unmet. A hire takes a bundle of what the person
// wants from the party's inventory and a payment hands over one payment of it. Grumbling and quitting
// are a recruit's own acts, chosen through the planner like anyone's. First values, for tuning.

actions: {
	"action.hire": {
		name: "text.action.hire"
		key:  "hire"
		uses: [{tag: "body", count: 1}]
		target: "body"
		targets: {tags: ["hirable"]}
		range:    1
		sight:    true
		windup:   "0"
		recovery: "6"
		on_land: [{do: "hire", params: {drive: "drive.pay"}}]
	}
	"action.pay": {
		name: "text.action.pay"
		key:  "pay"
		uses: [{tag: "body", count: 1}]
		target: "ally"
		targets: {tags: ["hirable"]}
		range:    1
		sight:    true
		windup:   "0"
		recovery: "6"
		on_land: [{do: "pay", params: {drive: "drive.pay"}}]
	}
	"action.grumble": {
		name: "text.action.grumble"
		key:  "grumble"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "1"
		recovery: "60"
		on_land: [{do: "unprompted"}]
	}
	"action.rob": {
		name: "text.action.rob"
		key:  "rob"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "1"
		recovery: "6"
		on_land: [{do: "rob", params: {amount: "6"}}]
	}
	"action.quit": {
		name: "text.action.quit"
		key:  "quit"
		uses: [{tag: "body", count: 1}]
		target:   "self"
		windup:   "1"
		recovery: "6"
		on_land: [{do: "quit", params: {faction: "faction.deserters"}}]
	}
}

// A recruit grumbles once a day has gone unpaid and quits once two have; the individual's weight on
// pay moves both.
goals: {
	"goal.grumble": {
		drive: "drive.pay"
		want: [{fact: "drive_met", tag: "drive.pay"}]
		when:   "party && !met[\"drive.pay\"]"
		weight: "level >= 4 ? urge * weight : 0"
	}
	"goal.quit": {
		drive: "drive.pay"
		want: [{fact: "drive_met", tag: "drive.pay"}]
		when:   "party && !met[\"drive.pay\"]"
		weight: "level >= rule.pay_patience ? urge * weight * 1.5 : 0"
	}
	// A greedy recruit whose pay goes unmet takes from the party and then leaves.
	"goal.rob": {
		drive: "drive.pay"
		want: [{fact: "drive_met", tag: "drive.pay"}]
		when:   "party && !met[\"drive.pay\"]"
		weight: "level >= rule.pay_patience ? urge * weights[\"drive.greed\"] * 1.8 : 0"
	}
}

operators: {
	"operator.rob": {
		eff: [{fact: "drive_met", tag: "drive.pay"}]
		cost: 1
		does: {action: "action.rob", target: "self"}
		kind: "work"
	}
	"operator.grumble": {
		eff: [{fact: "drive_met", tag: "drive.pay"}]
		cost: 1
		does: {action: "action.grumble", target: "self"}
		kind: "work"
	}
	"operator.quit": {
		eff: [{fact: "drive_met", tag: "drive.pay"}]
		cost: 1
		does: {action: "action.quit", target: "self"}
		kind: "work"
	}
}

recipes: {
	"recipe.grumble": {
		goal: "goal.grumble"
		steps: [{operator: "operator.grumble"}]
	}
	"recipe.leave_robbing": {
		goal: "goal.rob"
		steps: [{operator: "operator.rob"}, {operator: "operator.quit"}]
	}
	"recipe.quit": {
		goal: "goal.quit"
		steps: [{operator: "operator.quit"}]
	}
}

text: {
	"text.action.hire":         "Hire"
	"text.action.pay":          "Pay"
	"text.action.grumble":      "Grumble"
	"text.action.quit":         "Quit"
	"text.action.rob":          "Rob the party"
	"text.agents.not_in_party": "Only a member of the party can do that."
	"text.agents.party_full":   "The party has no free place."
	"text.agents.cannot_pay":   "The party lacks {{.price}}."
	"text.agents.cannot_quit":  "A leader cannot leave the party."
	"text.agents.price":        "for {{.price}}"
}

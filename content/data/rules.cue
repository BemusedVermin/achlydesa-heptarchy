package data

rules: [string]: string

// Named formulas any formula may use as rule.<name>. The compiler inlines them.
rules: {
	// A body under a need's lower threshold takes twice as long to step.
	slowed: "\"status.slowed\" in source.statuses"
	weak:   "chosen.type.id in target.material.lists.weak_to"
	// A name or a keepsake works only on the body it is bound to. Not held for this body, it is not
	// refused: the swing lands and does nothing, as an immunity does.
	unheld: "(chosen.type.id == \"type.name\" && inventory[\"item.name\"] == 0) || (chosen.type.id == \"type.keepsake\" && inventory[\"item.keepsake\"] == 0)"
	immune: "(chosen.type.id in target.material.lists.immune_to) || rule.unheld"
	// What a Strike takes off, provisional. Strike never severs; it hits harder: 3 on an ordinary
	// hit, 6 on a weakness. An immunity does nothing, and is not refused, so the menu never tells a
	// party what a part is made of before it has learned it.
	hit: "rule.immune ? 0 : (rule.weak ? 6 : 3)"
	// What a Sweep takes from each part it passes over.
	graze: "rule.immune ? 0 : (rule.weak ? 2 : 1)"
	// The unmet-pay level at which a recruit quits or robs: 8 phases, and 12 more for each point of
	// its weight on loyalty. First values, for tuning.
	pay_patience: "8 + 12 * weights[\"drive.loyalty\"]"
	// How decayed generated ground is: one level per export, less one for every 4 depths down, so the
	// upper deep decays first and each export reaches a little deeper. First values, for tuning.
	decay_level: "max(0, exports - int(depth / 4))"
}

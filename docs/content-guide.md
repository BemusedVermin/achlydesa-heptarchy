# Content guide

How to add and change the game's content: what goes where, how records refer to each other, and how to check your work. The terms are the ones in [glossary.md](glossary.md). Why content is data at all is in [go-technical-design.md](go-technical-design.md).

Content is everything a designer would tune: numbers, names, text, glyphs and formulas. It lives in `content/data` as [CUE](https://cuelang.org), and the engine never names a record, a tag or a rule. If a change needs new Go, it is an engine change, not a content change.

The tests play content of their own, in `content/test`; see "Test content and production content" below.

## The layout of `content/data`

Every file is in `package data`, and CUE merges them all into one bundle, so a record may be split across files and any file may add to `text:`. Each collection is a map from ID to record, and a file states its schema once, such as `types: [string]: content.#Type`.

| File | Holds |
| --- | --- |
| `materials.cue` | `materials`: what parts are made of, their weaknesses and immunities |
| `terrains.cue` | `terrains`: what one cell of the world is made of |
| `moves.cue` | `moves`: move profiles, how far a body climbs (`max_step_up`), steps down (`max_step_down`) and drops (`max_drop`) in one step, in cells; `party.move` names the one the party steps by |
| `sights.cue` | `sights`: sight profiles, how far a body sees, in hexes (`radius`) and depths up and down (`depth`); `party.sight`, `combat.sight` (looking for hostiles, and the bodies view), `combat.selector_sight` (the body selectors) and `agents.sight` name the one each reads |
| `templates.cue` | `templates`: people, creatures, crawling parts, test bodies, the party, and sources and containers. A container is any template with an `inventory` and a place to stand; `container: true` makes one that has an inventory from the moment it spawns, even with nothing in it, and `capacity` (at least 1, only on a container) caps the items it holds across stacks, so a put into a full one is refused as no room; a `source` (`item`, `max`, and a `refill` formula over `stock` and `max`) starts full and gets back `refill` of its item at each phase boundary, never above `max`. A template's `affordances` (`affordance.` IDs) make each entity of it a landmark from the moment it spawns, as a well gives water; a body's `combat.body_died` trigger with the `afford` effect makes its corpse one. A template with `recruit` (`wants`: item tags with the count one payment asks, and `worth`, the scale a hire asks) can be hired by `action.hire` and paid by `action.pay`; goals read `party` in their `when` to tell a party member from a resident |
| `affordances.cue` | `affordances`: what a landmark can give (water, rest, worship, the dead). Agents record what each landmark they see gives. An affordance with an `item` (an item tag) is seen to be given by a source or container only while it holds such an item, so an empty cistern stops giving water; with `room: true` it is seen only while the thing has room, so a full store stops giving it and a hauler stops believing in it; the hauled ones are `water_source`, `water_store`, `food_source` and `food_store` |
| `bodies.cue` | `parts` (part templates) and `bodies` (body plans) |
| `forms.cue` | the seven forms, as `actions` tagged `form` |
| `actions.cue` | the other `actions`, such as `action.step` |
| `types.cue` | `types`, and the `#Consumable` helper |
| `items.cue` | `items`: what the inventory carries |
| `factions.cue` | `factions`: the sides, and who is hostile to whom |
| `statuses.cue` | `statuses`: conditions a body is under for a while |
| `drives.cue` | `drives`: needs and desires (see Drives below), and `agents`: the numbers every agent shares, such as `met`, when a planner counts a drive as met |
| `knowledge.cue` | `claims` (kinds of fact) and `origins` (where a fact came from); the `knowledge` config (how many facts a knower outside the party keeps) and the `agents` config (how far an agent sees, and which claims it records of what it sees: where bodies and landmarks are, which are dead, what each landmark gives, how near a landmark must be to count as `near` (`near_radius`), and how decayed the ground is (`ground_claim`, from the world geography's decay level, for the cell an agent stands in and the nearest open cell it sees at each other level)) |
| `world.cue` | `world`: the one world's size in columns, rows and depths, the `fill` of every cell no place covers, the `edge` beyond the bounds (solid and opaque), the `open` terrain of a marked cell and the `geography` that generates the cells no place covers. `keep_around` names the declared relation (`member_of`) whose holders the world is kept around: their near chunks stay loaded under `chunk_budget`, and an export keeps the `pocket_chunks` around them as they were, joined to the new deep by up to `pocket_exits` openings; a body left in the new deep moves to open ground at most `pocket_reach` chunks away. `lay_attempts` and `landmark_tries` bound how many layouts a settlement and positions a landmark draw before generation fails |
| `geography.cue` | `geographies`: kinds of generated ground. A geography lists its `stages` in order, each a registered stage's name (`stage`) and its numbers (`params`). `gen` checks that every stage is registered and takes its params; the engine's stages need every param they read, their limits too (`join`'s `weight_floor`, `verify`'s `repair_rounds`). Fixed cells always keep what their place authors. Its `spawns` list what starts on the generated ground: each entry names a `template`, a `weight`, a depth band (`min_depth`, `max_depth`) and a `density`. A cell that is open with solid ground below, inside the band and outside every place, draws once: an entry takes the share weight x density / (sum of the applying weights), and the rest of the draw is no body. A chunk is populated once, the first time it loads for an epoch (the export count). Its `landmarks` set pieces into the deep near a settlement (see "A landmark in the deep") |
| `places/` | `places`: hand-made pieces of the world (towns, set pieces), one file each, with the schema in `places.cue`. A place has `layers`, `legend`, `marks`, `spawns`, `openings` and `affordances`, and an `at`: the world cell of its column 0, row 0 and depth 0. `at.row` must be even, and no two places may author the same cell. Its mark names are its own: another place may reuse them |
| `pieces/` | `pieces`: the building blocks towns are laid out from (a house, a well, a street), with the schema and `_#Piece` in `pieces.cue`. A piece is drawn like a place but has no `at`; its `doors` are where it joins a street or another piece |
| `start.cue` | `start`: the place or settlement and the mark a new game begins at (a settlement's mark is the first piece laid with it), and the party template |
| `rules.cue` | `rules`: named formulas |
| `steps.cue` | `steps`, the effect steps run by a rule (the library's `damage`, and `rest`), and `pickers`, the target pickers run by one (`flee`); see "Rules in Starlark" |
| `rules/` | the content set's Starlark rule modules, such as `rules/rest.star` |
| `choices.cue` | `choices`: what an action can ask the player to pick |
| `vocabulary.cue` | `vocabulary`: which tags, grant kinds and list values are allowed |
| `party.cue`, `combat.cue`, `timeline.cue`, `calendar.cue` | one config record each: the numbers every party shares, alert, sight and how creatures hunt, the timeline (with `channels`: which relation the schema declares ties a body's channels to it, `part_of` for its parts, and the tags of a body, a part and a part's grants), the day's phases |
| `schema.cue` | `schema`: the state entities hold, taken from the content library (`content/lib/schema.cue`, which both sets import). It names the collections whose records are templates (`templates`, `parts`, `places`), the declared `fields` (each a `kind`, optional `min` and `max`, and `from`, the path in a template record its spawn value is read from, such as `appearance.glyph`; a counter map read from a list also names the entry's `key` and `count`), and the `relations` (`part_of`, `member_of`) |
| `text.cue` | only the schema of `text` |
| `text/` | engine messages, one file per core package (`text/combat.cue`, `text/actions.cue`, ...) |

The schemas themselves (`content.#Type` and the rest) are generated from the Go structs in `internal/engine/registry` into the `*_go_gen.cue` files. Never edit those by hand; a field the schema lacks needs an engine change.

A field with a fixed set of values, such as an action's `target`, takes a named Go type, and the schema accepts only its constants. To add a value, add a constant of that type in `internal/engine/registry` and run `go tool task schema`.

## IDs

An ID is lower-case words joined by dots, such as `material.clay` or `template.creature.beast`: letters, digits and `_`, each word starting with a letter. The first word says the collection, and the loader rejects a record whose ID has the wrong prefix.

| Collection | Prefix | Example |
| --- | --- | --- |
| `materials` | `material.` | `material.clay` |
| `terrains` | `terrain.` | `terrain.packed_clay` |
| `text` | `text.` | `text.material.clay` |
| `templates` | `template.` | `template.creature.beast` |
| `actions` | `action.` | `action.strike` |
| `places` | `place.` | `place.test.hall` |
| `pieces` | `piece.` | `piece.house` |
| `geographies` | `geography.` | `geography.deep` |
| `parts` | `part.` | `part.human_arm` |
| `claims` | `claim.` | `claim.material` |
| `origins` | `origin.` | `origin.sweep` |
| `bodies` | `body.` | `body.human` |
| `types` | `type.` | `type.soak` |
| `items` | `item.` | `item.lake_water` |
| `factions` | `faction.` | `faction.wild` |
| `statuses` | `status.` | `status.standing` |
| `affordances` | `affordance.` | `affordance.water` |
| `operators` | `operator.` | `operator.go_to` |
| `goals` | `goal.` | `goal.drink` |
| `recipes` | `recipe.` | `recipe.drink` |

The day's phases in `calendar.cue` have IDs too (`phase.dawn`), and are named `text.<phase id>` like any record.

Records refer to each other by ID, never by nesting one inside another. References in records are checked when content loads, and references inside effect params (such as an `add_status` effect's `status`) when a game starts, so a typo is an error that names the field, not a crash in a fight. Renaming an ID needs no save migration: saves are disposable until v1.0.0.

`test.` after the prefix (`template.test.dummy`, `part.test.crawler_maw`, `place.test.den`) marks a record that only tests use. Such records live in the test content alone, never in the production content.

## Text IDs

Every word the player sees is a text ID that names an entry in `text:`. Records hold the ID, never the string.

- **A record's name** is `text.<record id>` and sits in a `text:` block in the same file as the record: `material.clay` is named `text.material.clay`. The loader rejects any other name. Parts are the exception: several part templates may share one name, so `part.human_legs`, `part.beast_legs` and `part.moving_clay_legs` are all `text.part.legs`.
- **An engine message** is `text.<package>.<event>` and goes in that package's file under `text/`: `text.combat.body_died` is in `text/combat.cue`.
- **A claim** also needs `text.knowledge.<claim name>` in `text/knowledge.cue`, the line that reports it in the log (`claim.material` needs `text.knowledge.material`).
- **Placeholders** such as `{{.name}}` are filled from the message's arguments: `"text.combat.body_died": "{{.name}} dies."`.

A text ID with no entry renders as `[missing text: <id>]`. Look for that whenever you play after a change.

## Records carry data; formulas read it

Most records embed `Data`: free `tags`, named numbers in `props` and named `lists`. Code never names a tag, prop or list; formulas, selectors and target filters do. `material.clay` lists `weak_to: ["type.soak", "type.relic"]`, and `rule.weak` reads it as `target.material.lists.weak_to`.

Formulas are [Expr](https://expr-lang.org) strings, such as an action's `windup`, a trigger's `if`, or an effect's `amount`. What each formula can see is a struct in `internal/engine/registry/env.go`: `source` and `target` (a `BodyEnv` each), `chosen.<x>.id` (the records the player picked), `inventory`, `roll`, and a trigger event's params such as `cells`. An effect param that holds text is a literal, or a formula when it starts with `=`, as in `value: "= target.material.id"`.

### `rules.cue` and `rule.<name>`

A condition used in more than one place is a named formula in `rules.cue`. Any formula uses it as `rule.<name>`, and the compiler inlines it, so rules may use each other:

```cue
rules: {
	weak:   "chosen.type.id in target.material.lists.weak_to"
	immune: "(chosen.type.id in target.material.lists.immune_to) || rule.unheld"
	hit:    "rule.immune ? 0 : (rule.weak ? 6 : 3)"
}
```

Strike's damage is then just `amount: "rule.hit"` in `forms.cue`. A formula that names an unknown variable or rule is not caught by `cue vet`: an action's `windup`, `recovery` and `requires`, a mod, an offer and a trigger's `if` fail when content loads, and an effect's params fail when a game starts.

### Choices and mods

A form can ask the player to pick a record as well as a target. `choices.cue` defines each choice: the collection it draws from (`from`) and an `offer` formula that says which records to offer. The `type` choice offers the types a body knows innately (its template's `lists.types`), Relic to a body with a graft, and any type whose item the inventory holds. An action lists the choices it asks for, as Strike does with `choices: ["type"]`.

The record picked then changes the action through its **mods**, the fields a type or an item shares with an action: `requires` (with a `refusal` text), extra `windup` and `recovery`, and more effects `on_start` and `on_land`. `type.soak` adds `recovery: "2"`; `type.press` adds a `cancel_actions` on landing. The action's formulas read the pick as `chosen.type.id`.

### What an action may target

A `body`, `ally` or `part` action aims at any living body in reach unless its `targets` narrows that:

```cue
targets: {
	tags: ["crawls"]
	not: ["innate"]
	corpse: true
}
```

- `tags`: the target's template must carry every one.
- `not`: the target's template must carry none of them.
- `corpse: true` lets the action aim at a dead body as well as a living one. Without it a corpse is never offered and an intent naming one is refused as a bad target.
- `thing: true` lets the action aim at a source or container, which has a cell and no body. Take and put use it with a template tag.

### `vocabulary.cue`

The vocabulary closes what would otherwise be open words. Anything it does not declare stays open.

- `tags: items: [...]`: the only tags an item may carry. Add a tag here before you use it on an item.
- `grants: [...]`: the grant kinds a part may give (`action`, `targeting`, `speed`).
- `lists: {"materials.weak_to": "types", ...}`: every value of that list must be an ID in that collection, so `weak_to: ["type.sok"]` fails on load.

## Triggers

A trigger says "when this event happens to me, if this holds, do these effects". It sits on a template, a material, a status or an item, and the entities that carry that thing run it: a body spawned from the template, a part made of the material, a body under the status, a body whose inventory holds the item (or a graft made from the item).

```cue
triggers: [{
	on:   "combat.part_severed"
	role: "target"
	if:   "roll < 0.3"
	do: [{do: "spawn_from_part", params: {faction: "faction.crawling", controller: "hunt"}}]
}]
```

- `on` is an event kind, `<package>.<event>`, such as `combat.part_damaged`, `explore.fell` or `timeline.ready`. `content/lib/events.cue` declares every kind and its params, and each has an `api` struct with the same fields; an unknown one fails when a game starts. The engine's store emits four of its own: `store.spawned` (with `chosen.template.id`), `store.despawned`, `store.tag_expired` and `store.changed`, the last for a schema field marked `watched: true` whenever a write changes it. Each has its entity as the target, and their triggers run once the effects that made the writes are done, in the order of the writes.
- `role` says which subject of the event the carrier must be: `source` (the acting body), `target` (the body acted on), `part` (the part acted on) or `any`. The remnant's trigger above runs when the remnant is the target of a severing; clay's trigger in `materials.cue` uses `part`, because it is the part that is clay.
- `if` is a formula; empty means always. It sees the event's subjects as `source` and `target`, its params as `chosen.<name>.id` (`chosen.type.id` on `combat.part_damaged`, as clay's trigger reads), and a fall's drop as `cells`.
- `do` is a list of effects, the same as an action's `on_land`.

Several triggers that match one event fire in UID order of their carriers, then in the order content lists them.

A top-level `triggers:` list in a content set holds world triggers: `on`, an optional `if` and `do`, with no carrier and no role. They fire for every event of that kind, before the carried ones, and see the event's params as `chosen`. The deep's exports are one, on `clock.day_started`, calling the `export_if_due` step (`content/lib/export.star`).

## Effects

An effect is `{do: "<primitive>", params: {...}}`. The engine's verbs work on time: `occupy` (`channels`, `ticks`, optional `locked`) cancels what the channels were winding up and keeps them busy that much longer, held by a lock when `locked` is true; `extend` (`channels`, `ticks`) pushes their busy time back; `release` (`channels`, `count`) frees up to `count` busy channels that aren't winding anything up; and `cancel_actions` (`bodies` or `channels`, optional `when`) cancels pending actions. The game's own primitives, still in Go, are `sever`, `add_status`, `attach_part`, `raise_max_integrity`, `reveal`, `consume`, `act_alone`, `spawn_from_part`, `remove_corpse`, `step`, `satisfy`, `hire`, `pay`, `quit`, `rob` and `unprompted`. `hire` (`drive`) takes the target's `recruit` bundle (each want's `count` times `worth`, rounded up, of items carrying the want's tag) from the party's inventory into the target's, makes it the last party member and meets its pay drive; `pay` (`drive`) hands over one payment (the wants' counts) and meets the drive; `quit` (`faction`) takes the actor out of its party into the faction; `rob` (`amount`) moves up to that many of the party's unbound items into the actor's inventory while an unhostile member is next to it; `hire` and `pay` also add their price to the option label. `unprompted` does nothing and hides an act from a player who controls the actor, for acts that are only a person's own choice. The steps `steps.cue` declares are effects too: `damage` (`parts`, `amount`, worked out for each part) takes integrity off each selected attached part and severs one it wears out; `rest` (`who`, `affordance`, `reach`) makes the nearest landmark giving the affordance within `reach` the cell the resting body's party wakes at after a wipe, and mends each attached part by one, and an action with it is not offered where there is none. `remove_corpse` takes no params and removes a dead target body from the world. `attach_part` takes `to: "source"` to fit the event's severed part onto the trigger's source instead of its target, as an exotic recruit such as the tamed moving clay does for a part it cuts off. A new primitive is an engine change. An unknown primitive, a missing param or a bad selector fails when a game starts.

Params that pick bodies or parts are selectors:

- bodies: `self`, `target`, `allies`, `enemies`, `others`, `everyone` or `witnesses`, optionally narrowed to a template tag, as in `others[crawls]`. `allies`, `enemies`, `others` and `everyone` are the bodies in sight of the source; `witnesses` are those in sight of the target, not the target, which reaches the bodies that see a `combat.body_died` (an event with no source);
- channels and parts: `used`, `target_part`, or `<bodies>:<tag>`, as in `target:all`, `target:legs` or `self:all`.

## Rules in Starlark

Behavior with more than one step is a rule: a function in a Starlark module (Python's syntax, without `while`, recursion or any state of its own). CUE says what exists and which rule runs; the rule says what happens.

- **Where.** The library's modules are `content/lib/*.star` (`body.star`, `move.star`, `pickers.star`); a content set's own are under its `rules/` folder. A module loads another by its path from the repository root: `load("//content/lib/body.star", "heal")`.
- **Names.** A rule is a top-level function whose name doesn't start with `_`, named `<module>.<function>` after its file: `body.damage`, `rest.no_bed`. No two modules a content set reaches may share a file name.
- **What a rule may call.** Only the engine vocabulary, listed in [engine-vocabulary.md](engine-vocabulary.md) (`get`, `add`, `emit`, `position`, `step_to`, `nearest` and the rest), Starlark's own builtins such as `min` and `range`, and the few mechanics still in Go (`sever`, `sense`, `believed_hostiles`, `held_cells`, `has_cells`, and the export schedule's `day`, `export_schedule`, `next_export_day`, `set_next_export_day`, `begin_export`). Randomness comes only from `random` and `random_int`, each from a named stream.
- **Checked at load.** A name that doesn't exist, a vocabulary call with the wrong number of arguments or a literal of the wrong kind (`get(e, 3)`), a function that assigns to a global's name, and a string shaped like a content ID that nothing in the content has (`"text.explore.no_rset"`) all fail when a game starts, naming the file and line. An event's name, the first argument of `emit`, is not checked at load; at run time it must be declared in `events.cue`, and its params must be the declared ones. Globals are frozen, so a rule can't keep state between calls. A call that runs past the step cap stops with an error naming its line.
- **A step.** `steps: <name>: {rule, check?, impossible?, params}` declares an effect content names in a `do:` like any primitive. `params` gives each parameter's kind: `channels` and `entities` (selectors, passed as lists of entities), `text`, `id` (a content ID, which must name a record, text, move or sight profile), `int` (a formula worked out once) and `int_each` (a formula worked out for each entity the step's one `channels` parameter selects, passed as a function of it). The rule is called with every parameter by name. `check` and `impossible` name rules with the same parameters that return a text ID to refuse (the action offered disabled, or not at all) or `None`; they may call no verb.
- **A picker.** `pickers: <name>: {pick, finished?, params}` declares a target picker operators name in `does.target`. `pick` is called with the agent and the `params` by name, and returns `None` when there is nothing to aim at or a dict such as `{"dir": 2}`. A param shaped like a content ID must name one; `finished`, when set, makes the step repeat until it returns true.

## Drives

A drive is a need or a desire. A body carries the drives its template lists in `drives`, each with a typical weight; when the body spawns, its own weight on each is drawn once by `agents.weight`, a formula over `typical` and a fresh `roll` in [0, 1), and kept for good. That set of weights is its personality.

```cue
"drive.water": {
	name: "text.drive.water"
	kind: "need"
	rise: "1"
	urge: "min(level / 12, 1)"
	thresholds: [{at: 12, do: [{do: "damage", params: {parts: "self:torso", amount: "1"}}]}]
}
```

- A level is 0 when the drive is met and never goes below it. Once a phase, every living body's levels rise by `rise`, a formula over `level`, `weight` and `decay` (the decay level of the ground the body stands in, 0 with no geography). A need requires a rise; a desire without one keeps its level until something changes it.
- `urge` says how pressing the drive is at its level, from 0 to 1; anything outside that is a content bug.
- After the rise, each threshold whose `at` the level has reached applies its effects, with the body as both `self` and `target`. Only a need has thresholds: a desire never kills.
- The `satisfy` effect lowers a drive's level by `amount` for the `bodies` it selects (`drive` names the drive); a negative amount raises it.

## Operators, goals and recipes

Planners plan over a small state of symbolic facts, built from what the agent carries and believes, never from the truth. A condition names a `fact` and a `tag`:

| Fact | Tag | Holds when |
| --- | --- | --- |
| `has` | an item tag, one of `vocabulary.tags.items` | the agent carries at least `n` items in all with that tag |
| `known` | an `affordance.` ID | it remembers a landmark giving it, and where |
| `near` | an `affordance.` ID | the nearest such landmark it remembers is within `agents.near_radius` cells |
| `drive_met` | a `drive.` ID | `agents.met`, a formula over `level` and `weight`, is true for that drive |

`not: true` turns a condition around.

An item's `on_consume` effects run on the body that consumes one with the `consume` effect, as `item.water` lowers `drive.water` by `satisfy`. `take`, `put` and `consume` read which item from the action's choice, named by their `choice` param. A take of an item the thing neither holds nor is a source of, or a put into a source of another item, is not offered at all; one the thing could allow later, such as a take from an empty well, is offered disabled with its reason.

```cue
"operator.consume": {
	pre: [{fact: "has", tag: "drinkable", n: 1}]
	eff: [{fact: "has", tag: "drinkable", n: -1}, {fact: "drive_met", tag: "drive.water"}]
	cost: 1
	does: {action: "action.consume", target: "consume"}
	kind: "work"
}
```

- An operator's `eff` makes each fact true, or false with `not`; a `has` effect adds `n` (negative to take away) instead. `cost` is above 0. `does` names the action a step starts and the target picker that aims it; the game refuses to start when no picker of that name is registered. The `self` picker aims the action at the agent itself; `go_to` steps along a route (around standing bodies) to the cell the plan step names, and repeats until the agent is there or, for a landmark, near it; `wander` steps in a random open direction, not back into the cell it just left; `corpse` aims an action at the nearest remembered landmark that is a corpse, and makes the agent forget a landmark it finds gone; `seek_ground` steps toward the least decayed ground the agent remembers when that is less decayed than where it stands, else wanders, and repeats until it stands in undecayed ground. A picker `steps.cue` declares under `pickers` is run by a rule: `flee` steps to the open neighbouring cell farthest from the hostiles the agent believes near, by its `move` profile, and hands the agent to the `fighter` controller when no step gets it farther. `kind` is a free word that sorts operators.
- A template whose bodies decide by goal and plan sets `actor: controller: "mind"` and `mind: planner: "<name>"`, naming a registered planner. The `mind` controller starts a plan's steps one at a time, and drops the plan and makes another when a step's action can't start, a belief a step needs no longer holds, a claim is lost, the goal changes, or an export begins.
- A goal names the `drive` it serves and the conditions it `want`s. A goal's `weight` formula sees `level`, `weight` and `urge` of its drive, and `weights`, the individual's weight on each drive it carries (0 for one it lacks), so a temperament such as greed or loyalty can steer a goal of another drive.
- A recipe names a `goal`, an optional `when` (a bool formula over the same beliefs as a goal's `when`) and its `steps` in order; each step names exactly one `operator` or `recipe`. A recipe may not reach itself through sub-recipes. The `htn` planner (`mind: planner: "htn"`) takes the first recipe for the agent's goal, in ID order, whose `when` holds and whose operators each hold in turn from the agent's beliefs; with none, the agent has no plan. Write `when` formulas that exclude each other so the order does not matter. A sub-recipe step ignores its `when`. A step that brings the agent near a landmark goes to the nearest one it believes in.

## How-tos

### A creature, in `templates.cue`

1. Copy a hunter, such as `template.creature.beast`: `_#Hunter & {...}` gives it a step, Strike, Cut, the `hunt` controller and `faction.wild`.
2. Give it an ID under `template.creature.`, a `name` of `text.<its ID>`, an `appearance` (one glyph and a color) and a `body` (a `body.` ID from `bodies.cue`).
3. Add its name to the `text:` block at the bottom of `templates.cue`.
4. To meet it, put it in a place: a mark character in `marks` and the same character in `spawns` (see the place how-to).

Override the hunter's `actions` or `lists.types` to change what it fights with, and add `triggers` for anything it does on an event, as the remnant does.

### A type, in `types.cue` with `#Consumable`

A type that burns an item:

1. Add the item to `items.cue`: `"item.<name>": {name: "text.item.<name>", tags: ["consumable"]}`, and its name to the `text:` block there.
2. Add the type: `"type.<name>": #Consumable & {_item: "item.<name>", name: "text.type.<name>"}`. `#Consumable` lists the item in `lists.consumes` and uses one up when the swing starts. Add mods for anything more: `recovery`, `on_land` effects.
3. Add its name to the `text:` block of `types.cue`.
4. Say what it does to what: add it to a material's `weak_to` or `immune_to` in `materials.cue`. `rules.cue` turns that into damage.
5. To have the party carry some, add a stack to `template.party.main`'s `inventory` in `templates.cue`.

The type choice offers it whenever the inventory holds its item. A type that needs no item (Cut, Press, Name) skips `#Consumable`; it is still defined in `types.cue`, and a body knows it innately when its template lists it in `lists.types`.

### A part, in `bodies.cue`

1. Add the part template under `parts`: a `part.` ID, a `name` (a new `text.part.<name>` or a shared one such as `text.part.legs`), a `slot`, a `material`, an `integrity`, and `grants` from the vocabulary (`action`, `targeting`, `speed`). Mark the parts a body cannot live without `vital: true`: a body with vital parts is out of the fight once none of them is left.
2. Add it to a body plan under `bodies`: `{part: "part.<name>"}`. A plan entry may override the material, as `body.test.crawler` does for its core.
3. Add a new name to the `text:` block of `bodies.cue`.

Give it `crawls_as: "template.crawling.<name>"` to have it fight on as a crawling part once severed, through a `spawn_from_part` trigger on its creature.

### A place, like `place.test.den` in the test content

1. Copy `content/test/places/test_den.cue` to a new file in `content/data/places/`, with a `place.` ID and a `name` of `text.<its ID>`, and `package data` at the top.
2. Set `at` to a free part of the world: the cell of the place's column 0, row 0 and depth 0, on an even row, with every authored cell inside `world.cue`'s bounds and none shared with another place. Grow the world if it does not fit. The test content's world is its own, so this changes no test.
3. Give the `legend`: the test places take `#` as clay and `.` as air from `_#TestPlace`, which only the test content defines. Everything the layers leave is the world's fill, and the cell right below each open cell a place or piece draws keeps the fill whatever the geography generates, so the deep never carves its floor away.
4. Draw one or more `layers`, each a `depth` (relative to `at.depth`) and `rows`: one character per cell, in odd-r offset layout (odd rows are shifted half a hex right). A space leaves the fill.
5. Name the special characters in `marks`; a mark name is unique within its place. Put a mark's character in `spawns` with a template ID to spawn a body of it at every such cell. A mark with no spawn must appear exactly once in the layers; a spawn's character must also be a mark, and may appear any number of times.
   To open the place onto the generated deep, list a mark's character in `openings`: generation carves a tunnel out of every such cell (the `join` stage in `geography.cue`). Like a spawn, it may appear any number of times, and it needs a neighbor outside the places. Nothing else makes a tunnel, so a place with no `openings` stays closed, and a wall-less edge is not an opening.
   To make marked cells landmarks with no body, such as a graveyard's ground, map a mark's character in `affordances` to the `affordance.` IDs each such cell gives. Like a spawn, it may appear any number of times; it must not also be a spawn or an opening.
6. Add the name to the file's `text:` block.

To play it, point `start.place` and `start.mark` in `start.cue` at it for the session, and put them back before you commit unless the change is meant. Nothing joins the places yet, so a party started in one stays there.

### A piece, like `piece.house` in `pieces/pieces.cue`

A piece is a small building block a town is laid out from (a house, a well, a length of street). It is drawn like a place, with `layers`, `legend`, `marks`, `spawns` and `affordances`, but has no `at`: it is stamped into the world at a cell and turned by one of the six directions, and may not cover a cell a place or another piece covers. Its column 0, row 0 and depth 0 land on that cell. Give it a `piece.` ID and a `name` of `text.<its ID>`.

`doors` lists mark characters where the piece joins a street or another piece; a piece needs at least one. Like a spawn, a door may appear any number of times, and it must not also be a spawn or a landmark. `_#Piece` gives `#` as clay, `.` as air and `+` as the door. Two pieces join where a door of one lies beside a door of the other, so a street has doors in its walls as well as at its ends.

### A settlement, in `settlements/`

A settlement is a town the world lays out from pieces, from the world seed alone, when it builds the world: a street grown from the centre with pieces attached at their doors. Give it a `settlement.` ID and a `name` of `text.<its ID>`, and set:

- `at`: the centre, in `col`, `row` and `depth`, and `radius`: how far in hexes any piece may reach. The disc must lie inside the world and touch no place or other settlement.
- `street`: the piece it grows from. It must be one of `pieces`, and its doors left open are the only ways out.
- `pieces`: for each piece, a `weight` (its share when the next piece is picked) and a `count` (the most uses).
- `exits`: how many open street doors become ways out to the deep, where `join` carves a tunnel.
- `landmark_min`: for each `affordance.` ID, the fewest landmark cells giving it, counting the marks that give it and the spawns whose template does. Pieces that give a lacking affordance are laid first. Laying fails with an error when the pieces cannot meet it.

The layout never changes after the world is built; only the town's condition does.

### A landmark in the deep, in `geography.cue`

A geography's `landmarks` set pieces into the deep near a settlement, such as the lake outside the Reaper's crawlspace. Each entry names a `piece`, the settlement it lies `near`, a distance band from the settlement's centre in hexes (`min_distance`, `max_distance`, where `min_distance` must exceed the settlement's radius plus one) and a world depth band (`min_depth`, `max_depth`). The world draws its position, depth and rotation from the world seed alone, after the settlements, so an export never moves it. Every cell must lie inside the world, outside the settlement's radius, and on and beside nothing else fixed; building the world fails with an error when no draw fits. The piece is fixed ground, and each of its doors is an opening where `join` carves a tunnel.

## Test content and production content

There are two content sets, with one schema and the same kinds of record:

- **Production content**, in `content/data` (`package data`), is what the game ships and plays. Tune it freely: no test reads its values, and no golden changes when it does. One test, `TestTheProductionContentLoads` in `internal/content`, loads the embedded copy that ships and runs every check a new game makes (`game.Validate`): it fails only when the content does not load or validate.
- **Test content**, in `content/test` (`package test`), is what every other test and golden plays, through `contenttest.Sample` and `contenttest.SampleBundle`. It stands alone: it imports nothing from `content/data` and takes no values from it. Its world is small, a few chunks with the test places side by side and no generated deep, and `place.test.hall` is its start. `contenttest.Deep` grows a copy to a world with the deep, for tests that need one.

A test that needs a value sets it in `content/test`, or in its own copy from `SampleBundle`, never in `content/data`. A record may keep the same ID in both sets where that reads better, but its values in each set are that set's own. A new kind of content that tests use needs entries in both sets: the production records the game plays, and the test records the tests play. Changing a test record changes the tests and goldens that play it, so run them and look at the golden diffs.

## Checking your work

1. `go tool task content` checks every file of both sets against the schemas (`cue vet`). It catches a wrong field or a value of the wrong kind.
2. `go tool task test -- ./internal/engine/registry ./internal/content` loads both sets: it catches a dangling ID, a name that is not `text.<record id>`, a missing text, a value the vocabulary does not allow, and a formula outside effect params that does not compile.
3. Step 2 also runs, on the production content, the checks a new game makes: it catches an unknown effect, event kind or selector, and a bad formula or ID in an effect's params. `go tool task test -- ./internal/core/game` starts games on the test content, which makes the same checks there.
4. `go tool task run -- play --seed 1` plays the production content, which the binary carries inside it, so a build you copy elsewhere runs without a `content` folder. The binary holds the content as it was when built, so edits show only after a rebuild (`go run` and `go tool task run` rebuild each time). To play a folder as it is on disk, name it: `--content content/data` for your working copy, or `--content content/test` for the test content. With a folder, add `--dev` to reload the content each time you save a file, so a fight can be tuned without restarting. Look for `[missing text:` in what you see.

Before a pull request, `go tool task check` runs all of these and the rest of the tests.

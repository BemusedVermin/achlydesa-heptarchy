# Go technical design

Nov 20, 2026 · @Liam McGuire

## Overview

The game is one Go module: a pure engine core with no UI imports, content held as data, and thin frontends on top. Every subsystem starts from an existing library; custom code is limited to the game rules nothing off the shelf covers.

- **Reuse first.** Before writing a system, pick a maintained library and write only the glue and the game rules.
- **Pure core.** `internal/core` never imports a UI package, and a linter rule enforces it.
- **Content is data.** CUE files hold every material, form, creature, town and candidate; formulas inside them are Expr expressions.
- **Go structs are the source of truth.** CUE schemas are generated from them, so content and code can't drift apart.
- **Deterministic.** Seeded random streams and a single writer to the world make any run replayable. Parallel work is pure computation, applied in a fixed order.

&#91;embedded content: module layout · one core, content in, four consumers\]

Only the frontends know about screens, and content reaches the core already validated.

## Designing for pivots

The game will change once it's played, so every place the game design already expects to grow gets a seam from day one, and nowhere else does. Each seam below costs a few lines now and saves a refactor later.

### Seams cut from day one

| Seam | From day one | Leaves room for |
| --- | --- | --- |
| The world | One world, not maps: a position is a cell, a hex plus a depth step, each 1.5 m. The world is stored in chunks, its size bounded by content, and neighbors come from a topology. Towns and set pieces are places in it, never maps of their own | Soops crossing over and under each other, slopes and ledges, sinks, a larger world, impossible folds |
| Plan view | The core projects the 3D world into one 2D hex view: for each hex, the visible cell nearest the party's depth, marked by a glyph, tint and weight for how far above or below it lies, and flagged when the party cannot reach it. The view never holds a depth or a layer | A seamless deep in the terminal now, and the same view or a richer one for Ebitengine later |
| Entity templates | Content defines templates as bags of optional components, not one Go type per kind; one spawn function builds any of them | A person who becomes a monster, a creature that trades, a recruit who becomes a candidate, with no new content types |
| Parts as entities | Each part is its own entity, tied to its body by `part_of`, a relation content declares | Severed parts that crawl off and fight, a hand that latches onto an ally, moving clay taking a part, grafting and reattaching |
| System scheduler | Each system registers with a cadence (per entry, per phase, per day, or on an event) and the systems it runs after; the order is sorted once, deterministically | The flock, dreams and export effects slot in without touching the tick loop |
| Time | Every body acts on one shared timeline of ticks, and the body and each of its parts is a channel with its own busy-until tick; phases per day, ticks per phase and costs are content | Exploration and fights on one clock, multi-limb actions, wind-ups, dodging, hit-and-run, staggering, retuning the calendar |
| Commands and events | Plain serializable structs with a stable kind name, kept with the view types in the api package; each package registers handlers for its own commands | New verbs without growing `core/game`, JSON replay logs now, protobuf later |
| Choices come from the core | The view lists what the player can do right now (moves, targets, routes) in the order to show it; frontends only render the list | Grafts shaping what's offered, recruits refusing orders, an interface that is quietly the Demiurge's |
| View sections | Each package contributes its own section of the view (map, party, combat, journal) | New screens and a second frontend, without one giant snapshot struct |
| Combat sides | Sides are allegiances to factions with content-defined hostility. There's no fight entity or combat mode: a fight is hostile bodies acting near each other, so anyone joins or leaves by walking in or out | Grafts acting on their own, recruits fleeing, monsters fighting each other, crawling parts, fights spilling into towns |
| Effects anywhere | Effect primitives act on entities through a generic context, not on combat state | Consumables used while exploring, seat prices, dreams with effects, traps |
| Actions | Every action, a step included, is content: which channels it occupies (by tag and count), wind-up and recovery formulas, target and range, and effects on start and on landing. The choices an action asks for, and what a chosen type or item changes about it, are content too; code adds only primitives | Two-handed and lunging actions, new forms, effects that hit several limbs or stop a whole body, alternative combat rules tried in CUE |
| Rules | Content records carry generic tags, numbers and lists. Named formulas (`rules`) and content-defined choices read them, and code names no content record, tag or rule | Reworking what weakness means, partial resistances, types that only work on pinned parts, new kinds of item or grant, all in CUE |
| Triggers | Content triggers on a template (or a graft's piece, a material, a status, an item): on an event, if an Expr condition holds, apply effects. An entity carries its template's, and nothing is stored per entity | Graft autonomy, curdle modes, exotic recruit abilities and material reactions, all as data |
| Behaviors | Agents hold weighted drives; a decision scores them into a goal, and a planner (GOAP for important individuals, HTN recipes for the rest) turns it into steps of content-defined actions over the agent's beliefs. Monsters, people, recruits and candidates share one path | Simulating candidates later (a wish is one more drive), new creature families as pure data |
| Knowledge | One fact store per knower (subject, claim, source, confidence); the piece, rumors, clues and dreams all write facts | New clue sources, false positives, NPCs who know things, the journal as a view over facts |
| Identity | Every individual gets a stable `UID`; content IDs are namespaced strings (`material.violet`); components hold IDs, never pointers into content | Persistent nemeses and deserters, rumors about the dead, hot reload, saves that survive content edits |
| Saves | A save header carries a save version and a content hash; migration functions run in order | Changing components without breaking old saves |
| Text and looks | Player-facing text lives in content by ID; the declared fields `glyph`, `color` and `sprite` hold how an entity is drawn | Rewriting tone, translation, and the Ebitengine frontend reading the same content |
| Procgen stages | Generation is a pipeline of named stages (noise, carve, join the fixed places, place set pieces, populate, verify) declared per geography in content | Crawlspaces with different geographies, new export effects |
| The party | The party is an entity with members; commands name the acting party; the slot count is content | A fifth slot, splitting the party, a second group to control |

### What stays concrete

- **The hex grid.** Hexes are decided, so there's no square-grid option, though the hex library still stays behind `space`.
- **Turn-based, with one writer.** No real-time loop. Only one goroutine changes the world; anything parallel is pure computation applied in a fixed order.
- **Primitives in Go, behavior in Starlark, declarations in CUE.** Effects, triggers, pickers, scripted controllers and multi-step formulas are Starlark modules in content; one-expression formulas stay Expr. A new primitive is a deliberate code change.
- **No mod loader and no networking.** The `core/game` boundary already allows an out-of-process frontend if one is ever built.
- **A seam needs a feature.** No abstraction goes in unless the game design names something that needs it.
- **Outcomes emerge.** Behavior comes from individual agents with needs choosing actions. No system, timer or event exists to make an outcome happen or to announce it (a migration, a desertion, a town emptying, a respawn); a new outcome means new needs, behaviors and content. Events say what an agent did. The harness measures outcomes from state.

### The pivot test

A new feature should mean new components, newly registered primitives, behaviors or systems, and new content. If it means editing `core/game`, the scheduler or another package's internals, a seam is missing: file a task to cut it before building the feature.

## Library choices

Every subsystem below reuses a library; the last column is all that's left to write. Versions are as of the date above.

| Subsystem | Library | Why it fits | Left to write |
| --- | --- | --- | --- |
| Terminal UI | [Bubble Tea v2](https://github.com/charmbracelet/bubbletea), Bubbles, Lip Gloss ([v2 out of beta Feb 2026](https://charm.land/blog/v2/)) | Elm-style update loop suits turn-based play; ready-made lists, tables, viewports and layout | The game's screens |
| Later graphics | [Ebitengine](https://ebitengine.org/) | Pure-Go 2D in a real window; can draw sprites or an ASCII bitmap font | A second frontend, later |
| Entities and events | An own column store, ECS in shape | The shape of what content declares is fixed at run time, which Ark's compile-time components cannot hold. One dense column per declared field, rows recycled through a free list, a UID-to-row map at the boundary, and queries over the rows that have a field or tag. Saves are plain slices. Replaces Ark and ark-serde | The store, its queries and events (about 600 lines) |
| Content and validation | [CUE](https://cuelang.org/docs/integration/go/) | Schemas, defaults, cross-references and validation in one language; loads straight into Go structs | One load-and-decode function |
| Formulas in content | [Expr](https://github.com/expr-lang/expr) | Type-checked, sandboxed expressions that always terminate, compiled to bytecode | The variables each formula can see |
| Behavior in content | [Starlark](https://github.com/google/starlark-go) (`go.starlark.net`) | Deterministic, sandboxed scripts that always terminate, with modules (`load`) and name errors at load with the file and line; CUE declares, Starlark says what happens | The engine vocabulary the scripts call, and a load-time check of their names |
| Hex math | [gravitton/hexagon](https://pkg.go.dev/github.com/gravitton/hexagon) | Axial and offset coordinates, including double-width, which is exactly the ASCII layout | Chunked 3D storage and sight lines with depth |
| Pathfinding | [fzipp/astar](https://github.com/fzipp/astar) | Generic A\*: supply neighbours and costs | Hex neighbour and cost functions |
| Procgen noise | opensimplex-go | Seeded 3D noise for caves, and for depth and material fields | The generation rules |
| Randomness | `math/rand/v2` (PCG) | Seedable, deterministic, in the standard library | A registry of named streams |
| Saves | `encoding/json` over the store's columns | Columns are plain slices, so the store writes and reads itself; ark-serde goes with Ark | RNG states and content IDs |
| Hot reload | fsnotify | Watches the content folder in dev builds | The reload trigger |
| Rumor and dream text | `text/template` | Templates live in content | Nothing |
| CLI | cobra | `play`, `harness` and other subcommands | Nothing |
| Dev commands | [Task](https://taskfile.dev) (go-task), run as a Go tool | Pinned in go.mod and run with `go tool task`, so nothing to install; its built-in shell runs the same commands on Windows and Linux. The CUE CLI is a Go tool the same way | The Taskfile |
| Task front matter | `go.yaml.in/yaml/v3` | Parses the YAML front matter of task files in the agent tools; already in go.sum through Task | Nothing |
| Logs and metrics | `log/slog`, `encoding/csv` | Structured logs; CSV for harness output | Metric definitions |
| Testing | `testing`, rapid, native fuzzing, pprof | Property tests for invariants, fuzzed loaders, profiling | The invariants |
| Architecture checks | golangci-lint with depguard | Fails the build if the core imports a UI package | One rule |

Two notes:

- **Hex library:** gravitton/hexagon covers double-width layout, field of view and line drawing, and needs Go 1.27. [pmcxs/hexgrid](https://github.com/pmcxs/hexgrid/wiki) stays the fallback.
- **CUE** runs as a Go tool (`go tool cue`), pinned in go.mod at the same version as the library; it needs Go 1.25 or later.

## Repository layout

One Go module with two binaries. Engine code lives under `internal/core`, frontends under `internal/frontend`, and content outside the Go tree entirely.

```
achlydesa-heptarchy/
├── go.mod                  # github.com/BemusedVermin/achlydesa-heptarchy
├── cue.mod/                # the CUE module (same path as the Go module)
├── AGENTS.md               # rules for coding agents
├── CLAUDE.md               # one line, @AGENTS.md, so Claude Code loads the same rules
├── cmd/
│   ├── heptarchy/          # the game (cobra: play, new, load)
│   └── harness/            # headless seeded runs, CSV out
├── internal/
│   ├── core/               # pure engine: no UI imports (depguard)
│   │   ├── game/           # public API: command router, view assembly
│   │   ├── api/            # plain-data commands, events and view types
│   │   ├── gameworld/      # the game's world: Ark world, the store, the engine timeline, registries, spawning, building and regenerating the cells
│   │   ├── comp/           # Ark component structs that rules still write
│   │   ├── anatomy/        # body and part queries
│   │   ├── timeline/       # controllers, decisions, landing actions, over the engine timeline
│   │   ├── inventory/      # inventories of item stacks
│   │   ├── actions/        # content-defined actions and the do command; the game's side of rules
│   │   ├── explore/        # party movement, plan-view projection
│   │   ├── combat/         # hostility, alert, actions with reach, death
│   │   ├── agents/         # behavior registry, needs scoring, level of detail
│   │   ├── seats/          # seat state machine, passing, the piece's readings
│   │   ├── cast/           # wounds, relationships, wish generator
│   │   ├── rumor/          # rumor spread and drift (writes facts)
│   │   ├── investigation/  # clues into facts about parts and weaknesses
│   │   └── save/           # versioned snapshots and migrations
│   ├── engine/             # the simulation core: imports nothing of the game
│   │   ├── kernel/         # world handle, UIDs, named math/rand/v2 streams, event bus, plain types
│   │   ├── gen/            # generation: stage pipeline, the fixed world, the pocket, the guarantees; pure
│   │   ├── space/          # the one owner of the cells and positions: 3D hex chunks, edits, topology, move and sight profiles, A*, the chunk graph
│   │   ├── store/          # entities and their declared fields, tags and relations, one column per field
│   │   ├── timeline/       # time: now, cadences, channels, pending actions, the ready queue
│   │   ├── rules/          # the rule language, the engine verbs, selectors and the trigger index
│   │   └── registry/       # Go content structs, generated *_go_gen.cue schemas, loader, state schema, Expr compile, hot reload
│   ├── content/            # the registry at the path the game imports (aliases)
│   └── frontend/
│       ├── tui/            # Bubble Tea screens
│       └── gui/            # Ebitengine, later
├── content/
│   ├── lib/                # the content library both sets import: the state schema, steps, and rule modules (body, move, pickers)
│   ├── data/               # templates, materials, forms, places, text..., and rules/ in Starlark
│   └── test/               # the test content, on the same schema
├── docs/                   # game design, this technical design, story system
├── tasks/                  # task specs for agents (start at tasks/README.md)
├── Taskfile.yml            # dev commands: go tool task check, run, schema...
└── .golangci.yml           # depguard rules: core is pure, layers hold
```

- **One API boundary.** Frontends and the harness talk only to `core/game`: they send commands and receive events plus a read-only view.
- **No package reaches sideways into another's internals.** Packages communicate through components and Ark events.
- **Two layers.** Foundation packages (`api`, `gameworld`, `comp`, `anatomy`, `timeline`, `inventory`, `actions`) can be imported by anyone. Feature packages (`explore`, `procgen`, `combat`, `agents`, `seats`, `cast`, `rumor`, `investigation`) import only foundation packages, never each other; `game` and `save` sit on top. depguard enforces it. Below them all sits the engine (`internal/engine`: `kernel`, `registry`, `space`, `gen`, `store`, `timeline`, `observe`, `rules`), which anything may import and which imports nothing of the game; `internal/engine/imports_test.go` enforces that.

## Core packages

Each package owns one part of the rules and leans on a library for everything else. The world itself is one Ark ECS world: towns, creatures, people, parts and seats are all entities.

| Package | Owns | Reuses |
| --- | --- | --- |
| `game` | The public API: `Apply(cmd) []Event`, `View() Snapshot`, new game, load, save. Routes each command to the handler its package registered, and assembles the view from each package's section | `gameworld` and everything below |
| `api` | Plain-data commands, events and view types: the boundary that frontends, the harness and replay logs share | The standard library only |
| `gameworld` | The game's world: the kernel's handle plus the Ark world, the store, the engine timeline and its systems, the command and view registries, spawning, and building, populating, regenerating and unloading the cells from a `gen` source. Each entity is a UID in the store and an Ark entity for the components rules still write, linked both ways; `Lib` resolves the library's fields and relations once per content | Ark, `kernel`, engine `timeline`, `store`, `gen` |
| `store` (`internal/engine/store`) | Entities and the state content declares for them: a UID and template per entity, one dense column per declared field (number, integer, flag, ID, string, counter map), tags with an optional end tick, and relations kept both ways. Rows are recycled through a free list; queries come back in UID order. It emits `spawned`, `despawned`, `tag_expired` and, for a field content marks `watched`, `changed` into the kernel world's event queue, in the order the writes happen; the queue keeps nothing until it is turned on. The game (`actions`) keeps it on while content has a trigger on one of them, and runs those triggers from the queue, never through the bus. Saves and hot reload go by name, so renumbered content keeps what it still declares | `registry` (the schema) |
| `observe` (`internal/engine/observe`) | Beliefs and memory of cells, and the percept. Facts per knower: subject (or a cell, for a fact about a place such as its ground), claim, origin, confidence. A knower outside the party keeps a capped number, forgetting the least sure, then the oldest; a knower with the content's `never_forgets` tag keeps all. `Prepare` loads the chunks a percept reads, after which `Percept` (own and seen perceivable fields, seen entities and cells, beliefs) changes nothing and can run on any goroutine. What an agent records on looking is the library rule `content/lib/observe/observe.star`. The journal is a view over the party's facts | `kernel`, `registry`, `store`, `space`, `timeline` |
| `rules` (`internal/engine/rules`) | The rule language. A content set's Starlark modules (`.star` files beside its CUE and beside the CUE packages it imports, and what they `load`) compile into a frozen `Program`; a rule is a module's top-level function, named `<module>.<function>`. Rules call only the engine vocabulary (`vocabulary.go`, from which `go generate` writes [engine-vocabulary.md](engine-vocabulary.md)) and the host's extras, through a `Host` the game supplies. Each call's arity and literal kinds, and any function assigning to a global, are refused at load with the file and line; a call is stopped after `MaxSteps`. `Rules` runs what content's `do:` lists and triggers name, against a `World` the game supplies: the engine's verbs over time (`occupy`, `extend`, `release`, `cancel_actions`), the steps content declares in `steps:`, each run by a rule, and the game's own primitives still in Go; entity and channel selectors; and the trigger index, built once per content by event kind. A verb emits a `kernel.Declared` event, which the game decodes into its `api` struct by kind, as `content/lib/events.cue` declares it | go.starlark.net, Expr, engine `timeline`, `registry` (the modules), `space` |
| `comp` | Plain component structs that rules still write: `Body`, `Part`, `Graft`, `Statuses`, `Dead` and the rest. They move to declared fields as their rules move to content | Ark stores and queries them |
| `anatomy` | Queries over bodies and parts: attached parts, functioning parts, grants, party members, and whether two bodies are hostile by their factions | `comp` |
| `timeline` | The game's side of the engine timeline: a body's channels as Ark entities, its speed, when it next decides, landers for actions that land later, controllers (player, follow, behaviors) and a hand-off from a body's own controller to a delegate and back, and playing time forward until the player is needed | Ark resources, engine `timeline` |
| engine `timeline` | Time: Now, the calendar and its cadences (each step, phase and day), the systems run on them (cadence plus run-after ordering), every channel's busy time, pending actions and the queue of agents waiting to decide, all keyed by UID and saved as plain data. Channels are an agent and what content's `timeline.channels` declaration relates to it | `kernel`, `registry` |
| `space` (`internal/engine/space`) | The world's 3D hex cells in chunks (endless, or bounded with solid edges; a uniform chunk stores no cells), and the only code that changes them: building, bounds, edits, regenerating on an export, preparing and unloading chunks. Also where every entity stands: positions and an index of who is in each cell, which only its `Place` and `Remove` change. `gameworld.World` holds it behind the `Space()` accessor. Also the topology, move profiles and stepping, the chunk graph far agents travel, and 3D sight and pathing. Sight is read by a content-declared sight profile and remembered until an edit in a chunk it reaches. Sight is line based and symmetric, not shadowcasting, so it differs slightly from the prototype's field of view around pillars | gravitton/hexagon, fzipp/astar |
| `inventory` | Inventories of item stacks: add, take, count; sources and their per-phase refill; moving items between entities next to each other | Components only |
| `actions` | Content-defined actions: channel requirements, wind-up and recovery, targets, effects on start and on landing, choices served from content and what a chosen record changes, the generic do command and its options, and the registry of choosers that pick among intents. It is also the game's side of the engine's `rules`: the `World` they run against, the game's primitives still in Go (`RegisterPrimitive`; combat adds `sever`, `add_status`, `attach_part`, `reveal` and more), the game's `Host` for rules with the extras still in Go (`sever`, `sense`, `believed_hostiles`, `held_cells`, `has_cells`, and the observation rule's `percept`, `thing_of`, `ground_level`, `learn`, `learn_cell`, `cell_value`) and the emitters that complete a rule's decoded event, and the trigger runner on the bus | `timeline`, engine `rules` |
| `explore` | Stepping, lead and follow, party control, remembered cells, the export schedule and the plan-view projection | `space` |
| `gen` (`internal/engine/gen`) | Generation, a pure function of seed, epoch and content: the fixed world of places, settlements and landmarks, the pocket an export keeps, and a pipeline of named stages per geography that generates the deep around them, with the guarantees on it. Its limits are content: stage params, and `world.lay_attempts` and `world.landmark_tries`. It owns no state: `gameworld` builds the space from its source, populates it, and on an export finds the pocket around what `world.keep_around` names and regenerates | opensimplex-go, fzipp/astar for the guarantees |
| `combat` | The party's alert, combat primitives, the creature controller and the score chooser, death, graft autonomy. Forms × types is content | `actions`, Expr for content formulas |
| `agents` | Drives and goal choice, the operator and belief model, the GOAP and HTN planners, the `mind` controller with its reservations, and level of detail for every agent; every creature and person an individual, deciding less often and travelling coarsely far from the party | Expr for drive curves and scoring, Ark relations for grudges and relationships |
| `seats` | The seven seat state machines, stage events, seat passing, the piece's region-plus-progression readings | Ark events, `kernel` streams |
| `cast` | Wound scoring, relationships, plot-armor flags, the wish generator (wound → wish → curdle mode → price → form) | Content tables, Expr |
| `rumor` | Facts carried between people and towns, drifting with each retelling | `observe`, `text/template` for the words |
| `investigation` | Turning clues (people, places, bodies, dreams) into facts about parts and weaknesses | `observe` |
| `save` | Whole-world snapshots with a version header, and the migration chain | the store's columns as plain slices, plus RNG states |

## Content pipeline

Content goes from Go structs to CUE schemas to validated data, and almost none of that path is custom code.

1. **Go structs define the shapes.** Components (in `comp`) and content records (`Material`, `ActionDef`, `Template`, `CurdleMode`...) are plain structs. A template is a bag of optional components, so a creature, a person, a town and a candidate are all templates rather than separate types.
2. **`cue get go --local` generates the schemas** as `*_go_gen.cue` files beside the Go structs in `internal/engine/registry`, so schema and code never drift.
3. **Authors write data in CUE** under `content/data`, the production content; the tests have their own test content under `content/test`, on the same schemas. CUE fills defaults and checks references (a form naming an unknown primitive, a creature using an unknown material).
4. **`cue vet` runs in CI** through `go tool task check`, alongside the tests, so content errors fail before the game starts.
5. **The loader decodes into Go structs** with `cue/load` and `Value.Decode`, reads the rule modules beside the CUE, then compiles every Expr formula against a typed environment, with named rules inlined. The Starlark modules compile once per content, when a game validates it or first runs a rule. A formula that references an unknown variable or rule fails at load, not mid-fight. One loader, `content.LoadFS`, reads from any `fs.FS`; `content.Load(dir)` serves a folder through it, rooted at the nearest `cue.mod`.
6. **The result is an immutable content registry** that the core reads.
7. **The production content ships inside the binaries.** The module root's `embed.go` embeds `content/data`, `cue.mod` and the generated schemas it imports; `cmd/` loads that copy unless `--content` names a folder, and the core never learns of the embed. A test checks that the embedded and the on-disk copy give the same registry hash.
8. **Dev builds hot-reload.** With `--content`, fsnotify watches the folder, rebuilds the registry, and swaps it in between ticks.

What stays as code versus data:

- **Code:** effect primitives and the machinery that runs them (selectors, timing, actions), the needs scorer, seat rules, procgen algorithms. Code names no content record, tag or rule, only its own message text; where it needs a record, a config key says which.
- **Data:** materials, actions as compositions of primitives, the rules that tie them together (what makes a part weak, which types a body may load, what a loaded type does to a form), part and creature templates, needs and their curves, towns and set pieces, authored candidates and cast, curdle modes, tuning constants (seat speed, kill setback, export rate).

## Simulation loop and determinism

One goroutine changes the world, in a fixed order, so the same seed and the same inputs always produce the same run.

### Tick order

Systems register with the engine timeline's systems, each declaring a cadence and what it runs after, so this is the default schedule rather than a hard-coded loop. Exploration and fights share it: every body, in the party or not, acts on one timeline.

1. The earliest entry on the timeline happens next, and the clock jumps to its tick: an attack landing, or a body deciding. At the same tick, landings go first, then decisions. Every body ready at that tick observes the same state and decides, on a worker pool, as pure computation; then their actions start in UID order. An action an earlier one has made illegal (the cell is now taken) is rejected, and that body decides again, in turn.
2. A deciding body's controller picks actions: the player for party members (only the leader while no hostile is in sight), a follow controller for the rest of the party, and behaviors for everyone else. Each action occupies the channels it needs (a step the body, a swing one or more arms) for its wind-up and recovery; legs, terrain and climbing set how long a step takes.
3. After every entry, per-entry systems run: statuses expire and the party's alert updates.
4. Agents far from the party take their decisions on a coarser schedule and travel a coarse graph of the world; near the party, they act through the timeline like everyone else.
5. Once a day: seats advance, the export schedule is checked (explore's day system), rumors move between towns.
6. Ark events fire after each step (a death, a severed part, a passed seat), and subscribers update wounds, grudges and readings.

### Level of detail

- **Everyone is an individual.** Every creature and person is a full Ark entity with a body, needs, an inventory and memory, all the time. Nothing is ever folded into a count.
- **Detail is fidelity, not existence.** Near the party, agents act through the timeline and move cell by cell. Far from it, they decide less often and travel a coarse graph of the world (chunks and the openings between them), so pathfinding stays affordable. All three numbers are content, first set and then tuned with the harness: an agent is near within a radius of chunks of any party member (first value 2 chunks, 32 hexes), far agents decide every `agents.far_ticks` (first value a tenth of a phase), and the graph is chunks and the openings between them.
- **Populated at start.** A new game populates the whole bounded world as individuals, in chunk-key order from per-chunk streams, so load order never decides who exists. An export moves bodies to open ground and creates nobody. The first target is about 1,000 individuals at once.
- **Far agents.** A far agent never calls sight or cell pathing. It plans at the level of goals and travels the chunk graph: the openings between chunks, a pure, cached function of the seed and export count. The graph is the space's `ChunkGraph`, which `gameworld` replaces when it builds the world and on an export. Its nodes are each chunk's local areas, so a route never crosses a chunk between areas that do not meet inside it; a route's cost, counted from chunk center to chunk center, is still an estimate. A far agent is parked off the timeline. Every `agents.far_ticks` it chooses a goal and asks its planner for a plan, on other goroutines from snapshots, adopted in UID order. A step to a landmark routes it to that chunk and sets its arrival from the route's cost; a step that wanders heads for a neighboring chunk; any other step does its action's effects at once, aimed by its picker's `PickFar` when the picker has one (a take or put picks the nearest landmark it believes stands in its chunk), else at the step's target or the agent itself. On reaching a chunk it learns that chunk's landmarks, never by sight. When its chunk comes near the party it is put on the nearest free standable cell and decides cell by cell again; a near agent that walks out of reach is parked at its next decision.
- **Chunks in memory.** Generated chunks are rebuilt from the world seed and export count and are never saved; only edits are. Chunks far from everything `world.keep_around` keeps (the party's members) are unloaded, farthest first, under a chunk budget set in content.
- **Towns are areas of one world.** Towns and the deep are areas of a single continuous world, never maps of their own, and nothing joins them but the ground. The world isn't divided into regions: what the deep is like changes with depth, through content.

### Determinism rules

- **Named streams.** Every subsystem draws from its own PCG stream, so adding a feature in combat never changes procgen.
- **No hidden order.** Never let Go map iteration order or goroutines decide an outcome; sort by entity ID where order matters.
- **Parallel, then in order.** Work may run on other goroutines only as pure computation: it reads its inputs and returns results without touching the world. The world's goroutine then applies the results in a fixed order (by chunk key, UID or seed). Procgen chunks, harness games and far agents' plans fit this. The `gameworld` registries and the `kernel` bus are safe for concurrent use; the ECS world, the timeline and the RNG streams are not.
- **Procgen seeds** come from the world seed plus the export count, so any export's layout can be regenerated exactly.

### Saves and replays

- **A save** is one JSON document: the store's entities by name (UID, template, fields, tags and relations), the Ark components rules still write (through ark-serde, until the last of them moves to the store) with a link from each UID to its Ark entity (resources are rebuilt by `Install`, and the timeline is exported by `timeline`), every RNG stream's state, the UID counter, the export count and next export day, the world's edits, the command history and the message log. The store's output is canonical (rows in UID order, keys sorted) so equal worlds give equal bytes, and `Game.Hash` is the SHA-256 of those bytes.
- **A replay** is the world seed plus the player's command log. The harness uses replays to reproduce any bug or odd emergent run.
- **Versioned.** Every save header carries a save version and a content hash, and migration functions upgrade older saves one version at a time. Until v1.0.0, saves are disposable: a change bumps the save version without a migration, and older saves stop loading.

## Frontends

Frontends only draw the core's read-only view and send it commands, so a second frontend is new drawing code, not a port.

### The terminal frontend (now)

- **One root Bubble Tea model with a screen stack:** the map screen (towns and the deep alike, exploring and fighting), with overlays for party and grafts, investigation notes and dreams. Each is its own model.
- **Bubbles components for the plumbing:** `list` for menus, `table` for the party and inventories, `viewport` for logs and the investigation journal, `textinput` for naming, `help` and `key` for bindings.
- **No game text in Go.** The view carries every word the player reads, including channel state and menu group labels; only key help is written in the frontend. Hot reload reaches the frontend as an opaque function over the game, so the frontend imports only `game` and `api`.
- **Lip Gloss for layout and color.** The map, combat panel and message log are panes joined with Lip Gloss.
- **The hex map** is drawn from the hex library's double-width coordinates: one glyph every two columns, alternate rows offset by one. Height shows as a glyph, a tint and a weight relative to the party, and red marks unreachable floor, never a layer.
- **Combat** happens on the map screen: a side panel shows the deciding member's parts and what each is doing, a menu picks the action, type and target, and a look mode shows any visible body's parts. A timeline strip along the top shows upcoming ticks, an icon per tick with something on it and +N when several share one; selecting a tick lists who acts and what lands. There's no combat screen.

### The graphics frontend (later)

- **Ebitengine** drawing the same view: tiles and sprites, or an ASCII bitmap font to keep the look.
- **It reuses** the same `core/game` API and command set, so the core stays untouched.

### An out-of-process frontend (if Godot happens)

The `core/game` API stays plain Go types for now. If a Godot or other non-Go frontend is built, define that one boundary in protobuf and serve it over gRPC: commands in, a stream of events and view snapshots out. Everything already goes through `core/game`, so nothing else changes.

## Harness and testing

This is a hobby project: the harness and the tests are as small as they can be while still catching what would break play.

### The harness

- `harness run --seeds N --steps N` plays headless games with a random policy and writes one CSV row per step.
- `harness replay <file>` reproduces any run from its seed and command log. `--trace` also prints each command's index and kind with the message log lines it added, then the hash.
- `heptarchy play --record <file>` rewrites the command log after every command, so a crash still leaves a log to replay.
- Analysis happens outside Go, in a spreadsheet or notebook. Tuning (M9) adds what it needs then.

### Tests

AGENTS.md has the rule: test game rules that can really break, and nothing that only tests helpers, the harness, tooling or trivial code.

Tests and goldens run on the test content in `content/test`, never on the production content in `content/data`, so tuning the game breaks no test and changes no golden. `contenttest.Sample` loads the test content once per test binary, and `contenttest.SampleBundle` gives a test its own copy to edit. One test loads the production content and runs the checks a new game makes (`game.Validate`); it fails only when the content does not load or validate. The content guide has the rules for each set.

| Kind | Tool | Examples |
| --- | --- | --- |
| Rules | `testing` | Combat, effects, actions, the timeline, pathing and sight, saves, content loading |
| Determinism | `testing` | The same seed gives the same harness CSV; replaying a log gives the same world hash |
| Properties | rapid | Where one property covers many cases, such as saves round-tripping |
| Fuzzing | Go native fuzzing | The content loader against malformed input (nightly) |
| Content checks | `cue vet` | Every data file of both content sets against the generated schema |
| Architecture | golangci-lint depguard | `internal/core` imports no UI package; feature packages import only foundation packages |

## Custom code inventory and build order

The custom code is the game's rules, plus thin glue to the libraries above. Nothing on this list has an off-the-shelf equivalent.

### What we write

- **Effect primitives and combat resolution:** channels and timing, actions defined in content, sever rules, graft autonomy.
- **The needs scorer:** a small utility-scoring loop; the curves themselves are Expr formulas in content.
- **Seat rules:** the state machine, passing, wound scoring, the piece's readings.
- **The wish generator:** a pipeline over content tables.
- **Procgen for the deep:** hex cave generation from noise and cellular rules, joined seamlessly to the fixed places, and the party's pocket on reseed.
- **Rumor spread and drift.**
- **The engine spine:** the system scheduler, the command, event and view registries, the trigger runner, the fact store, the action timeline and the action machinery.
- **Glue:** content decode and registry, the RNG stream registry, the Ark component set, the `core/game` API.
- **The Bubble Tea screens.**

### Build order

Each step ends with something playable or measurable.

1. **Skeleton:** module, depguard rule, content pipeline with one material, Ark world, `core/game` API, and the Bubble Tea frontend walking a hand-made hex map.
2. **Combat:** bodies of parts, a few materials and forms, the effect primitives, fighting on the map with the action menu.
3. **Agents:** built and then reverted. It put AI before the world existed, so it hard-coded behavior around stand-in maps. Minds (6) replaces it.
4. **One world:** the towns and the deep as one bounded, continuous world at human scale, with no separate maps.
5. **Procgen:** the generated deep between the fixed places, exports reseeding it, the pocket.
6. **Minds:** how creatures and people decide what to do, designed when we get there.
7. **Seats:** one seat, the piece's readings, investigation, killing and passing, wound scoring.
8. **Emergence:** births and arrivals, immigration and emigration points, new crawlspaces, rumors, grudges and memory, dreams.
9. **Tuning:** harness runs over hundreds of seeds; adjust content, not code.

After the MVP: post-MVP milestones live under `tasks/post-mvp/`, each with its own design doc. The first is the story system (`docs/story.md`). Nothing in the MVP depends on them.

Agent-ready task specs for each step live in the repo under `tasks/`, and `tasks/INDEX.md` tracks their status.

## Open questions

- [ ] CUE or YAML plus JSON Schema? CUE removes the most custom validation code, but it has a learning curve for content authoring.
- [x] Hex library: decided, gravitton/hexagon (double-width layout, field of view and line drawing).
- [x] The world is bounded: decided, small and hand-built at first, grown by procgen. How cheap agents must be is settled with M6: about 1,000 individuals at once.
- [x] Stable content IDs: decided, namespaced string IDs plus versioned saves with migrations (see Designing for pivots).
- [ ] Terminal font: hexes look even only with a font about twice as tall as it is wide; pick a default for Windows Terminal.
- [x] Combat: decided, on the hex map and the same clock as exploring, with moves picked from menus.

### Sources

- [Bubble Tea](https://github.com/charmbracelet/bubbletea) and the [v2 announcement](https://charm.land/blog/v2/)
- [Ark ECS](https://mlange-42.github.io/ark)
- [CUE Go integration](https://cuelang.org/docs/integration/go/)
- [Expr](https://github.com/expr-lang/expr)
- [gravitton/hexagon](https://pkg.go.dev/github.com/gravitton/hexagon) and [pmcxs/hexgrid](https://github.com/pmcxs/hexgrid/wiki)
- [fzipp/astar](https://github.com/fzipp/astar)
- [Ebitengine](https://ebitengine.org/)

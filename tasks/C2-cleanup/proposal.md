# The simulation core: a map of the core as it is, and a proposal

C2-04 · written against `origin/master` at the merge of C2-02, and brought up to date with C2-03: its benchmark baseline is in part 8, and its four bug fixes changed no claim made here.

This paper does two things. Parts 1 and 2 draw the core as the code has it today, and name what is wrong with it, with a `file:line` for each claim. Parts 3 to 8 propose what replaces it: a model of the simulation, the line between engine and content, an architecture built on the model, the rule language, and the cost model. Parts 9 to 11 say how to get there: where every package goes, which rules move to content, and the implementation tasks, C2-05 to C2-25.

Every line number points at `origin/master` when this was written. Every package path is relative to the module root.

Three questions go to the owner through `/decide` before the work starts:

- [C2-05](C2-05-simultaneity.md): when several agents are ready on one tick, does each see the ones before it?
- [C2-06](C2-06-rule-language.md): which language behavior is written in.
- [C2-07](C2-07-entity-store.md): how the entity store holds state that content declares.

---

## 1. The core as it is

### How the graph was derived

- **Imports:** `go list -f '{{.ImportPath}}: {{join .Imports " "}}'` over `internal/core/...`, `internal/content/...`, `internal/harness/...`, `internal/frontend/...`. Every import inside the module is one arrow.
- **Reads and writes of components:** every `ecs.NewMap[comp.X]`, `ecs.NewFilterN[...]` and `sim.Put` in non-test code. A use is a write when it calls `Add`, `Remove` or `sim.Put`, or assigns to a field of what `Get` returned; anything else is a read. The counts were then checked by hand against the uses quoted in part 2. The 36 components of `comp` are drawn as nine groups, so that the graph stays readable; part 4 lists them one by one.
- **Events:** every `Bus.Publish` (an emit) and every `sim.Subscribe` and `Bus.SubscribeAll` (a handler).
- **Commands:** every `sim.Handle`. **Views:** every `Views.Register`.

Map state is drawn in red: the cells, chunks and edits in `sim.World.Map`, the chunk graph resource, and the party's memory of seen cells. Sight, reachability and the plan view are not state of their own today: each reader computes them from the map, which is the point of part 2.

### The full graph

Arrow styles: a solid arrow is an import (`imports`), a command (`takes command`) or a view (`builds view`); a dotted arrow reads state; a thick arrow writes state or emits an event. The bus node stands for `sim.Bus`, which all events pass through.

```mermaid
flowchart LR
  subgraph edges [At the edges]
    tui[frontend/tui]
    harness[harness]
    content[content]
  end
  subgraph top [On top]
    game[game]
    save[save]
  end
  subgraph features [Feature packages]
    explore[explore]
    combat[combat]
    agents[agents]
  end
  subgraph foundation [Foundation packages]
    api[api]
    sim[sim]
    comp[comp]
    rng[rng]
    clock[clock]
    timeline[timeline]
    anatomy[anatomy]
    hexmap[hexmap]
    knowledge[knowledge]
    inventory[inventory]
    effects[effects]
    actions[actions]
    worldgen[worldgen]
  end
  subgraph state [State in the ECS world]
    MAP[(map state: World.Map cells, chunks, edits, sight cache)]
    GRAPH[(chunk graph: worldgen.Graph resource)]
    SEEN[(seen cells: comp.Seen, RestPlace)]
    POS[(positions: comp.Pos, Trail)]
    BODY[(body state: Body, Part, PartOf, Dead, Downed, Protected, Graft, Reattached, Statuses, Allegiance, Triggers, Appearance)]
    PARTY[(party state: Party, Calm, MemberOf, Controlled)]
    TIME[(time state: Actor, Busy, Parked, Delegate, Pending, Landing)]
    MIND[(mind state: Mind, Claims, Far, Drives, Languages)]
    KNOW[(beliefs: comp.Knowledge)]
    THINGS[(things: Inventory, Source, Affordance)]
  end
  BUS{{sim.Bus events}}

  content -->|imports| api
  content -->|imports| comp
  content -->|imports| hexmap
  sim -->|imports| content
  sim -->|imports| api
  sim -->|imports| comp
  sim -->|imports| hexmap
  sim -->|imports| rng
  comp -->|imports| api
  hexmap -->|imports| api
  clock -->|imports| content
  clock -->|imports| api
  clock -->|imports| sim
  timeline -->|imports| content
  timeline -->|imports| api
  timeline -->|imports| clock
  timeline -->|imports| comp
  timeline -->|imports| sim
  anatomy -->|imports| content
  anatomy -->|imports| api
  anatomy -->|imports| comp
  anatomy -->|imports| sim
  anatomy -->|imports, sets channel and speed hooks| timeline
  inventory -->|imports| content
  inventory -->|imports| anatomy
  inventory -->|imports| api
  inventory -->|imports| comp
  inventory -->|imports| hexmap
  inventory -->|imports| sim
  knowledge -->|imports| anatomy
  knowledge -->|imports| api
  knowledge -->|imports| comp
  knowledge -->|imports| sim
  effects -->|imports| content
  effects -->|imports| anatomy
  effects -->|imports| api
  effects -->|imports| comp
  effects -->|imports| hexmap
  effects -->|imports| inventory
  effects -->|imports| sim
  effects -->|imports| timeline
  actions -->|imports| content
  actions -->|imports| api
  actions -->|imports| comp
  actions -->|imports, registers primitives| effects
  actions -->|imports| hexmap
  actions -->|imports| inventory
  actions -->|imports| sim
  actions -->|imports, registers resolver| timeline
  worldgen -->|imports| content
  worldgen -->|imports| api
  worldgen -->|imports| hexmap
  worldgen -->|imports| rng
  combat -->|imports| content
  combat -->|imports| actions
  combat -->|imports| anatomy
  combat -->|imports| api
  combat -->|imports| comp
  combat -->|imports, registers primitives, sets hostility hook| effects
  combat -->|imports| hexmap
  combat -->|imports| inventory
  combat -->|imports| knowledge
  combat -->|imports| sim
  combat -->|imports, registers controllers| timeline
  explore -->|imports| content
  explore -->|imports| actions
  explore -->|imports| anatomy
  explore -->|imports| api
  explore -->|imports| comp
  explore -->|imports, registers primitives| effects
  explore -->|imports| hexmap
  explore -->|imports| sim
  explore -->|imports, registers controller| timeline
  explore -->|imports, runs stages| worldgen
  agents -->|imports| content
  agents -->|imports| actions
  agents -->|imports| anatomy
  agents -->|imports| api
  agents -->|imports| comp
  agents -->|imports, registers primitives| effects
  agents -->|imports| hexmap
  agents -->|imports| inventory
  agents -->|imports| knowledge
  agents -->|imports| rng
  agents -->|imports| sim
  agents -->|imports, registers controller| timeline
  agents -->|imports| worldgen
  save -->|imports| api
  save -->|imports| timeline
  game -->|imports| content
  game -->|imports| actions
  game -->|imports| agents
  game -->|imports| anatomy
  game -->|imports| api
  game -->|imports| clock
  game -->|imports| combat
  game -->|imports| comp
  game -->|imports| effects
  game -->|imports| explore
  game -->|imports| hexmap
  game -->|imports| inventory
  game -->|imports| save
  game -->|imports| sim
  game -->|imports| timeline
  harness -->|imports| content
  harness -->|imports| api
  harness -->|imports| game
  harness -->|imports| hexmap
  harness -->|imports| rng
  tui -->|imports| api
  tui -->|imports| game

  explore ==>|writes: builds, replaces, unloads, edits| MAP
  game ==>|writes: restores edits| MAP
  explore -.->|reads| MAP
  agents -.->|reads: sight, paths, steps| MAP
  combat -.->|reads: sight, paths| MAP
  effects -.->|reads: sight| MAP
  actions -.->|reads: sight via selectors| MAP
  game -.->|reads: edits for saves| MAP
  explore ==>|writes| GRAPH
  agents -.->|reads| GRAPH
  explore ==>|writes| SEEN
  explore -.->|reads| SEEN
  sim ==>|writes| POS
  explore ==>|writes| POS
  agents ==>|writes| POS
  combat ==>|writes| POS
  actions -.->|reads| POS
  agents -.->|reads| POS
  combat -.->|reads| POS
  effects -.->|reads| POS
  explore -.->|reads| POS
  game -.->|reads| POS
  inventory -.->|reads| POS
  anatomy ==>|writes| BODY
  combat ==>|writes| BODY
  explore ==>|writes| BODY
  agents ==>|writes| BODY
  effects ==>|writes| BODY
  actions -.->|reads| BODY
  agents -.->|reads| BODY
  anatomy -.->|reads| BODY
  combat -.->|reads| BODY
  effects -.->|reads| BODY
  explore -.->|reads| BODY
  game -.->|reads| BODY
  timeline -.->|reads| BODY
  sim ==>|writes| PARTY
  anatomy ==>|writes| PARTY
  combat ==>|writes| PARTY
  explore ==>|writes| PARTY
  agents -.->|reads| PARTY
  anatomy -.->|reads| PARTY
  combat -.->|reads| PARTY
  explore -.->|reads| PARTY
  timeline -.->|reads| PARTY
  timeline ==>|writes| TIME
  actions ==>|writes| TIME
  effects ==>|writes| TIME
  combat ==>|writes| TIME
  explore ==>|writes| TIME
  agents ==>|writes| TIME
  actions -.->|reads| TIME
  agents -.->|reads| TIME
  combat -.->|reads| TIME
  effects -.->|reads| TIME
  explore -.->|reads| TIME
  agents ==>|writes| MIND
  agents -.->|reads| MIND
  explore -.->|reads| MIND
  knowledge ==>|writes| KNOW
  knowledge -.->|reads| KNOW
  agents -.->|reads| KNOW
  inventory ==>|writes| THINGS
  agents ==>|writes| THINGS
  explore ==>|writes| THINGS
  actions -.->|reads| THINGS
  agents -.->|reads| THINGS
  effects -.->|reads| THINGS

  clock ==>|emits PhaseStarted, DayStarted, ExportBegan| BUS
  timeline ==>|emits ActionLanded, ActionCanceled, Ready, Reject| BUS
  actions ==>|emits ActionStarted, Rejected| BUS
  effects ==>|emits ChannelsLocked, ChannelsDelayed, ChannelsReadied, ActionsInterrupted| BUS
  combat ==>|emits PartDamaged, PartSevered, StatusAdded, PartAttached, BodyDied, BodyDowned, PartyWiped, AlertStarted, AlertEnded| BUS
  explore ==>|emits Moved, Fell, ControlChanged, PartyWoke, Reject| BUS
  anatomy ==>|emits LeaderChanged| BUS
  knowledge ==>|emits FactLearned, FactNoticed| BUS
  agents ==>|emits PlanMade| BUS
  game ==>|emits Rejected| BUS
  BUS -->|handles PartDamaged, PartSevered| combat
  BUS -->|handles ExportBegan| explore
  BUS -->|handles every event: triggers| effects
  BUS -->|handles every event: the log| game

  tui -->|sends commands| game
  harness -->|sends commands| game
  game -->|takes command Do| actions
  game -->|takes command Wait| timeline
  game -->|takes command Control, Lead| explore
  game -->|takes command Wake| game
  clock -->|builds view clock| game
  timeline -->|builds view timeline| game
  actions -->|builds view options| game
  combat -->|builds view bodies| game
  explore -->|builds view party, map| game
  game -->|builds view log, labels, wipe| tui

  classDef mapstate fill:#fdd,stroke:#c00,stroke-width:2px,color:#000
  class MAP,GRAPH,SEEN,POS mapstate
```

### The summary

The full graph has about 200 arrows. This is the same graph on one screen: packages grouped by layer, and an arrow wherever the full graph has at least one, with the kinds it carries.

```mermaid
flowchart TB
  front[tui and harness]
  game[game, save]
  feat[features: explore, combat, agents]
  mid[effects, actions, timeline, clock]
  low[anatomy, inventory, knowledge, worldgen, hexmap]
  base[sim, comp, api, rng, content]
  MAP[(map state: cells, chunks, edits, chunk graph, seen cells, positions)]
  REST[(every other component)]
  front -->|commands, views; harness also imports hexmap and rng| game
  game -->|imports, routes commands, restores edits| feat
  game -->|imports| mid
  feat -->|imports, registers primitives, controllers, systems| mid
  feat -->|imports| low
  mid -->|imports, hooks set by anatomy and combat| low
  low -->|imports| base
  mid -->|imports| base
  explore_w[explore and game] ==>|write| MAP
  feat -.->|read sight, paths, steps| MAP
  mid -.->|read sight| MAP
  feat ==>|write, five packages for body state alone| REST
  mid ==>|write| REST
  low ==>|write| REST
  feat ==>|emit and handle events| mid
  classDef mapstate fill:#fdd,stroke:#c00,stroke-width:2px,color:#000
  class MAP mapstate
```

---

## 2. What the graph shows

### 2.1 State with more than one writer

**Map state.** The cells live in `sim.World.Map` (`internal/core/sim/world.go:25`), a public field anyone can change.

- `explore` builds it (`internal/core/explore/explore.go:205`), sets its bounds (`:206`), replaces its source on an export (`internal/core/explore/export.go:92`), carves cells (`export.go:193`) and unloads chunks (`internal/core/explore/unload.go:50`).
- `game` writes edits back on load (`internal/core/game/save.go:195`) and reads them for saves (`save.go:60`).
- Reading it writes too: `Map.At` loads a chunk on first use, and `Map.Visible` fills a cache (`internal/core/hexmap/sight.go:18-29`). So no reader can run on another goroutine, even though reading looks pure.
- The chunk graph is an Ark resource that `explore` writes (`internal/core/explore/explore.go:214`) and `agents` reads (`internal/core/agents/lod.go:379`). Neither package owns it in its API.
- The step rules are built in `actions` (`internal/core/actions/actions.go:21-23`) from the party's config, cached by `explore` (`explore.go:39-40`), and passed into `hexmap` by every caller.
- **Sight** is computed by five packages with three configurations:
  - `explore` with the party's (`explore.go:137`);
  - `combat` with combat's, for the alert (`internal/core/combat/alert.go:68`) and the bodies view (`internal/core/combat/view.go:37`);
  - `agents` with agents' (`internal/core/agents/sense.go:67`, `:187`);
  - `effects` with the party's radius config and the party's depth for every viewer (`internal/core/effects/selectors.go:227`);
  - `actions` through the effects selector (`internal/core/actions/actions.go:134-150`).
- **Reachability** for the plan view is computed in `explore/project.go:131`, and **paths** in `combat/controller.go:197`, `agents/movement.go:52` and `explore/follow.go:54`, each with its own node budget constant.

**Positions.** `comp.Pos` has four writers:

- `explore`: steps (`internal/core/explore/install.go:192`), swaps (`install.go:149`), the export moving bodies (`export.go:346`), waking (`wake.go:70`);
- `agents`: far travel and promotion (`internal/core/agents/lod.go:99`, `:314`);
- `combat`: severing and grafting add and remove it (`internal/core/combat/effects.go:330`, `:553`);
- `sim`: spawning (`internal/core/sim/spawn.go:59`).

**Body state.** `comp.Part`, `Dead`, `Downed` and `Actor` are written by packages that don't own them:

- `explore` restores integrity and lifts `Downed` on waking (`internal/core/explore/wake.go:76`, `:80`), and gives the body its `Actor` back (`wake.go:83`);
- `combat` removes the `Actor` of a body that dies (`internal/core/combat/death.go:101-103`) and makes a new body, with `Actor`, `Allegiance` and `Body`, from a severed part (`effects.go:549-556`);
- `agents` rewrites `Allegiance` and `Actor.Controller` when hiring (`internal/core/agents/recruits.go:287-289`).

**Party state.** `comp.Party` has four writers, each of different fields:

- `sim` fills `Order` and `Leader` at spawn (`internal/core/sim/spawn.go:203-206`);
- `anatomy` reorders (`internal/core/anatomy/party.go:61`, `:75`, `:90`);
- `combat` sets `Alert` (`internal/core/combat/alert.go:107`, `:113`);
- `explore` sets `Control` and `AlertSeen` (`internal/core/explore/control.go:55`, `:116`).

**Controllers.** `Actor.Controller` is set by `timeline` (`internal/core/timeline/install.go:63`), `explore` (`control.go:152`, `wake.go:83`), `agents` (`recruits.go:289`) and `combat` (`effects.go:555`).

### 2.2 Packages that reach into other packages' components

The `comp` doc comments say "use the explore package's helpers", "use the agents package" and so on (`internal/core/comp/comp.go:118`, `:128`; `comp/mind.go:5`, `:53`, `:60`), but nothing enforces it. Every package can open any component. Beyond the writes above:

- `knowledge` asks `anatomy.InControlledParty` to decide whether a knower forgets (`internal/core/knowledge/knowledge.go:68`): the fact store knows about parties.
- `agents/fight.go:24` names combat's controller by its string, `"hunt"` (`combat/controller.go:22`), to delegate to it.
- `explore/control.go:28` orders its system `After: combat.alert`, naming another feature's system.
- `harness/combat.go:179` recomputes hex neighbours with `hexmap.Prisms` and reads positions through `game.PositionOf` (`internal/core/game/inspect.go:12`), which hands `comp.Pos` and `comp.Part` out through the public API.

### 2.3 Setting knowledge in the engine

The engine is meant to be reusable, but most of it speaks this game:

- **Components:** `comp.Part` with `Integrity`, `MaxIntegrity`, `Vital` and `Grants` (`comp/comp.go:162-171`); `Graft` and `Reattached` (`:203`, `:208`); `Protected`, `Dead` and `Downed` (`:179-187`); `Party`, `Calm`, `Trail`, `RestPlace` (`:29`, `:48`, `:54`, `:119`); `Allegiance` with a `Faction` (`:211`); `Drives`, `Languages`, `Affordance`, `Source` (`comp/drives.go:8`, `comp/languages.go:6`, `comp/inventory.go:20`, `:31`).
- **Fixed vocabularies in Go:** grant kinds `"action" | "targeting" | "speed"` (`comp/comp.go:150-151`); channel tags `body`, `part`, `grant:` (`internal/core/anatomy/install.go:16-20`).
- **Formula environments:** `content.BodyEnv` has `grafts`, `graft`, `integrity`, `winding_up` and `is_party` (`internal/content/env.go:29-51`), and `CombatConfig` has `CorpseGlyph`, `AttackTag` and `MaterialClaim` (`internal/content/types.go:470-492`).
- **Primitives:** 27 effect primitives are registered in Go. All but the four timing primitives only mean something in this game: `damage`, `sever`, `attach_part`, `act_alone`, `spawn_from_part`, `remove_corpse`, `hire`, `rob` and the rest (part 4 classifies each).
- **Events:** `api.PartDamaged`, `BodyDied`, `PartyWiped`, `AlertStarted`, `Fell`, `PartyWoke` (`internal/core/api/combat.go`, `api/explore.go`) are engine types.

### 2.4 Code that must know another package's internals

- `timeline` cannot say what a channel is or how fast a body is: `anatomy` installs both as hooks (`internal/core/anatomy/install.go:34-35`).
- `effects` cannot say who is hostile: `combat` installs it (`internal/core/combat/install.go:119`).
- `game/install.go:17-27` must call every package's `Install` in an order that only works because of what each installs: `anatomy` after `timeline`, `agents` after `effects`.
- Movement legality lives in three places: `hexmap` has the step algorithm, `actions` has the rules (`actions.go:21`), and `explore` has the costs (`internal/core/explore/install.go:232`).
- `worldgen.Graph` is a public type that `explore` keeps and `agents` reads as an Ark resource, so the far system depends on how explore stores it.

### 2.5 Rules in Go that a designer would tune

The rule is half kept: most numbers are already in content. Part 10 lists every one that isn't. The main kinds:

- **Formulas as code:**
  - the death rule (`internal/core/combat/death.go:38-56`);
  - what a functioning part is (`internal/core/anatomy/query.go:24-35`);
  - goal choice by highest weighted urge plus a keep bonus (`internal/core/agents/choose.go:58-106`);
  - forgetting the least sure, then the oldest (`knowledge.go:68-75`);
  - waking at full integrity (`explore/wake.go:76`);
  - fleeing to the farthest cell (`internal/core/agents/fight.go:105-147`).
- **Search budgets and distances:** `huntPathNodes = 200` (`combat/controller.go:27`), `walkNodes = 200` and `heldCellCost = 4` (`agents/movement.go:20`, `:23`), `followPathNodes = 200` (`explore/follow.go:18`), `farRouteNodes = 2000` and `placeReach` (`agents/lod.go:27`, `:29`), `searchRadius = 8` (`explore/explore.go:295`), and the export's `reach` (`explore/export.go:354`).
- **Generation constants:** `layAttempts = 20` (`internal/core/worldgen/settlement.go:36`), `landmarkTries = 256` (`worldgen/landmark.go:15`), `maxRepairRounds = 256` (`worldgen/verify.go:24`), and the weight floor `0.1` (`worldgen/join.go:194`).
- **Whole mechanics as Go:**
  - the alert (`combat/alert.go:87`);
  - party control on alert (`explore/control.go:106`);
  - statuses expiring (`combat/effects.go:216`);
  - sources refilling (`internal/core/inventory/source.go:39`);
  - the recruits' quitting and robbing (`agents/recruits.go:319`);
  - telling, with its language levels (`agents/tell.go:78`).

---

## 3. The model

This is the simulation the engine runs. Every term is defined where it first appears. Names are descriptive; no single letter stands for anything but a loop index.

### 3.1 World state

- **Content** is the data a game supplies at load: declarations (in CUE) and rules (in the rule language, part 7). It never changes while a run plays, except by hot reload between steps.
- **Schema** is the part of the content that declares the shapes of state. The engine knows these **value kinds** and no others:
  - **number**: a 64-bit float, with optional bounds the engine clamps to;
  - **integer**: a 64-bit integer, with optional bounds;
  - **flag**: true or false;
  - **ID**: a content ID, such as a material;
  - **tag set**: a set of tags drawn from a closed vocabulary content declares;
  - **counter map**: a map from content ID to integer, such as what an entity carries;
  - **list**: an ordered list of any of the kinds above;
  - **relation**: a directed, named link from one entity to another, at most one target per entity and relation, such as a part's link to its body;
  - **cell**: a position in space.
- A **field** is a named value of one kind that content declares for some templates. "Parts have integrity" is a field declaration: `integrity: {kind: "integer", min: 0}`.
- An **entity** is an individual: a UID that is never reused, the template it was spawned from, and a value for each field its template declares. A **template** is a named bag of field values and the rules that react for it.
- **Space** is a set of **cells**. A cell is a hex (axial `Q`, `R`) plus a depth step. Each cell holds a **terrain**, a content ID, and every property content declares for terrains (solid, opaque, move cost and so on) is read through it. Cells are stored in **chunks** of `ChunkSize` hexes square and every depth, made on first use by generation and kept after only as **edits**.
- A **position** is the cell an entity is in, or none. An entity has at most one.
- The **world state** at a tick is everything above, plus the **timeline state** (3.3) and the **beliefs** (3.4). Two runs with equal world state and equal inputs give equal world states after every step.

### 3.2 Generation

- A **seed** is a 64-bit integer. **Generation parameters** are numbers content declares per geography.
- An **epoch** is how many times a region has been regenerated (today: the export count).
- **Generation** is a pure function from (seed, epoch, parameters, chunk key) to a chunk, plus the entities to spawn in it. It runs as a **pipeline** of **stages**. A stage is a named engine algorithm (noise caves, joining fixed places, sinks, laying out pieces, verifying guarantees) that content lists, in order, with parameters, per geography.
- A stage reads only its inputs and a random stream derived from the seed, the epoch and the chunk key. So chunks can be generated on any goroutine and applied in chunk-key order.
- **Population** is the stage that returns entities to spawn. They are spawned in chunk-key order, then by their order in the stage's output.

### 3.3 Time

- A **tick** is the unit of time, an integer. **Now** is the current tick.
- A **channel** is anything that can be busy: an entity, or an entity related to it by a relation that content names as the channel relation (today, parts). Each channel has a **busy-until** tick.
- An **action** is any timed doing. It occupies one or more channels, winds up, and **lands** at a tick fixed when it starts. This is the same concept as the glossary's action, and the engine uses the same name: where an engine term and a game term name the same thing, they share the word. Content declares the kinds of action as action records (`action.` IDs). An action that has started and not yet landed is **pending**, as in the glossary, and each pending action is its own entry on the timeline.
- An **agent** is an entity whose template names a controller (3.5). Each agent not **parked** has a **ready tick**: the earliest tick at which its channels let it choose again, or a later one it asked to wait for.
- The **timeline** is the ordered set of pending landings and ready ticks. A **step** of the simulation takes the earliest entry. Ties at one tick go landings first, then by the pending action's sequence number, then ready agents by UID. Now jumps to the entry's tick.
- A **cadence** is a calendar boundary that content declares: a phase or a day, by tick counts. Crossing one fires the content's rules for it in a fixed order.

### 3.4 Observation

- A **sight profile** is a named, content-declared pair (radius in hexes, depth range in depths) plus the terrain property that blocks sight.
- **Visible**(cell, profile) is the set of cells a straight line reaches from the cell without crossing a blocking cell other than the last. It is symmetric and depends only on space.
- A **fact** is a tuple (subject, claim, value, origin, confidence, tick): the subject is an entity or a cell, the claim a content ID for what is claimed, the origin how it was learned.
- An agent's **beliefs** are the facts it holds, and its **memory of cells** is the set of cells it has seen. Content declares how many facts a knower keeps and the order in which it forgets.
- A **percept** is what an agent perceives now: its own declared fields, the entities in its visible cells with the fields content marks perceivable, the visible cells' terrains, and its beliefs. It is plain data. It is computed from the state and the agent alone, so it can be computed on any goroutine once the chunks it needs are loaded.
- An **observation rule** is a content rule that turns a percept into new beliefs, such as recording where a body was seen.

### 3.5 Controller

- An action, as a controller picks it, is an action record plus its arguments: target entity, target cell or direction, and the records chosen for it, such as a type. An agent's **legal set** (3.6) is the actions it may start now.
- The **legal-action mask** is the legal set laid over a fixed, content-declared **action space**: a numbered list of every (action record, argument slot) pair. A mask is a bit per entry. The structured legal set and the mask always agree.
- An agent's **controller memory** is state the controller keeps between decisions (a goal, a plan, its claims). It lives in the world state, so it is saved and hashed.
- A **controller** is a function from (percept, controller memory, legal set) to one action from the legal set, or to **wait** (with a tick). It may change only its own memory.
- Kinds of controller behind the one interface:
  - **human**: the step stops and the session offers the legal set as the view's options; the next command is the action;
  - **planner**: plans over beliefs with content's operators (GOAP, HTN);
  - **scripted**: a rule in the rule language, such as hunting, keeping still or following;
  - **random**: the harness policy, drawing from a named stream;
  - **external**: a learned or outside policy, driven through the step API (5.3).
- A controller may **delegate**: name another controller to decide in its place until it resumes.

### 3.6 Rules

- A **legality rule** says, for an agent, a state and a candidate action, whether the action is legal and, if not, why (a text ID). The **legal set** is every candidate the legality rules allow, in the order content gives.
- A **resolution rule** turns a legal action into a change of state: it starts the action (occupying channels for its wind-up), and at landing runs the action's effects. Effects call **engine verbs** (part 7) and **library rules**.
- A **trigger** is a rule that runs when an event happens, if its condition holds.
- An **event** is a plain-data record that something happened, with a content-declared name and parameters. Rules emit events; the engine emits its own for verbs (an entity moved, an action landed).
- Randomness in a rule comes only from a **named stream**: a PCG stream derived from the seed and the stream's name, so a new draw in one stream never shifts another.

### 3.7 Measurement

- A **signal** is a content-declared formula over the world state and one agent: a score or a reward.
- A **reward** is the change in a signal over one of the agent's decisions, delivered with its next percept.
- An **outcome** is a content-declared formula over the whole world state, such as how many of a town's residents are alive. The harness reads outcomes after each step. Per rule 10, nothing in the engine or the content may act to make an outcome happen: a signal or an outcome is read, never written.

### 3.8 Simultaneity

When several agents are ready on the same tick, two answers change outcomes:

- **In turn:** each decides and resolves in UID order, and sees the ones before it. This is what the code does today.
- **Together:** all of them observe the same state and decide, and then their actions start in UID order. Their percepts and decisions can then run in parallel.

**Decided by the owner ([C2-05](C2-05-simultaneity.md)): together.** Every agent ready on one tick observes the same state and decides, then their actions start in UID order; an action made illegal by an earlier one is rejected and that agent decides again, in turn. The rest of this part says what each answer costs and allows. The architecture works either way: the timeline gives a **batch** of agents ready at one tick, and the session either decides them one by one or observes and decides the batch from one state, then resolves in UID order.

---

## 4. The divide between engine and content

Something belongs in the engine only if all three hold:

1. it can be described without a setting word: a word for something in this game's world, such as `clay`, `graft`, `party`, `faction` or `integrity`. A word the engine and the glossary share for the same concept, such as `action`, is not a setting word; engine names come first, and match the glossary wherever they mean the same thing;
2. content can't do it well, because it is an algorithm or a guarantee (pathfinding, sight, spatial queries, the scheduler, random streams, saves, the one writer);
3. it is reused: something with one variation is content.

Reuse alone isn't enough, and reuse inside content is what the rule language's modules are for. That gives three layers:

- **Engine verbs**, in Go, under `internal/engine`.
- **The content library** (`content/lib`): reusable game mechanics, such as damage, sever, step, climbing and dropping, and statuses, written from engine verbs. Both content sets import it. It holds mechanics and no tuning numbers.
- **Setting content** (`content/data`, `content/test`): clay, the forms, the fall injury, archons, and everything else that is one of a kind.

### 4.1 Every effect primitive

| Primitive | Where | Layer | What it becomes |
| --- | --- | --- | --- |
| `lock` | `effects/timing.go:23` | engine verb | `occupy(channels, ticks, locked: true)` |
| `interrupt` | `effects/timing.go:25` | engine verb | `cancel_actions(of, when)` |
| `delay` | `effects/timing.go:29` | engine verb | `extend(channels, ticks)` |
| `ready` | `effects/timing.go:30` | engine verb | `release(channels, count)` |
| `step` | `explore/install.go:40` | content library | `lib/move.step`: `can_step` query, then `place`, then emit `fell` on a drop |
| `set_rest_place` | `explore/rest.go:20` | setting content | `set(group, "rest_place", cell)` after a `nearest` query |
| `take`, `put` | `actions/things.go:31-32` | content library | `lib/things.transfer` on counter maps |
| `damage` | `combat/install.go:44` | content library | `lib/body.damage` |
| `heal` | `combat/install.go:45` | content library | `lib/body.heal` |
| `sever` | `combat/install.go:46` | content library | `lib/body.sever`: `unrelate` the part, `place` it |
| `add_status` | `combat/install.go:48` | content library | `lib/status.add`: the `tag_for` verb |
| `attach_part` | `combat/install.go:53` | content library | `lib/body.attach` |
| `raise_max_integrity` | `combat/install.go:59` | setting content | `add(part, "max_integrity", amount)` |
| `reveal` | `combat/install.go:61` | content library | `lib/know.reveal`: the `learn` verb |
| `consume` | `combat/install.go:69` | content library | `lib/things.consume` |
| `act_alone` | `combat/install.go:74` | setting content | grafts acting on their own: `delegate` to a content controller |
| `remove_corpse` | `combat/install.go:75` | setting content | `despawn` |
| `spawn_from_part` | `combat/install.go:77` | setting content | moving clay: `spawn` plus `relate` |
| `tell` | `agents/tell.go:18` | content library | `lib/know.tell`: `learn` with a confidence formula |
| `hire`, `pay`, `quit`, `rob`, `unprompted` | `agents/recruits.go:36-57` | setting content | recruits' rules |
| `satisfy` | `agents/drives.go:56` | content library | `lib/drives.satisfy`: `add` to a drive's level |
| `afford` | `agents/landmarks.go:27` | content library | `lib/things.afford`: `tag` |

### 4.2 Every component

| Component | Layer | What it becomes |
| --- | --- | --- |
| `Identity` | engine | the store's UID and template, not a field |
| `Pos` | engine | a position in space, owned by `space` |
| `Appearance` | setting content | declared fields `glyph`, `color`, `sprite` |
| `Party`, `Calm`, `RestPlace`, `Controlled` | setting content | a `group` template with declared fields; "controlled" is the session's list of human-controlled agents |
| `Trail` | content library | a declared field `trail` (cell), written by `lib/move.step` |
| `MemberOf` | content library | a declared relation `member_of` |
| `Busy`, `Pending`, `Landing` | engine | `timeline` channels and pending actions |
| `Actor`, `Parked`, `Delegate` | engine | `control` (controller name, delegate) and `timeline` (ready tick, parked) |
| `Seen` | engine | `observe`'s memory of cells |
| `Knowledge` | engine | `observe`'s beliefs |
| `Body`, `Part` | setting content | declared fields: `plan`, `slot`, `material`, `integrity`, `max_integrity`, `vital` |
| `Grant` | setting content | a declared counter map `grants` |
| `PartOf` | content library | a declared relation `part_of`, named as the channel relation |
| `Protected`, `Dead`, `Downed` | setting content | declared tags |
| `Statuses` | content library | timed tags (`tag_for`), an engine shape |
| `Graft`, `Reattached` | setting content | declared tags and an ID field `graft_piece` |
| `Allegiance` | setting content | a declared ID field `faction` |
| `Triggers` | engine | compiled into the template, not stored per entity |
| `Drives` | content library | declared counter maps `drive_levels`, `drive_weights` |
| `Inventory` | content library | a declared counter map `carried` |
| `Source` | content library | declared fields `stock`, `stock_max`, `stock_item` |
| `Affordance` | content library | a declared tag set `gives` |
| `Languages` | setting content | a declared counter map `languages` |
| `Mind`, `Claims` | engine | `control`'s planner memory |
| `Far` | engine | `detail`'s far state |

### 4.3 Every rule in Go

"Rule" here means a registered system, controller, picker, planner, chooser, spawner or hook, and every constant that decides behavior.

| Rule | Where | Layer | Why |
| --- | --- | --- | --- |
| Timeline order, channels busy-until, pending actions landing | `timeline/timeline.go`, `timeline/pending.go` | engine | the scheduler |
| Calendar, phases, days | `clock/clock.go` | engine | cadences from content |
| Export schedule | `clock/clock.go` | setting content | a rule on the day cadence calls `regenerate` |
| `player`, `idle` controllers | `timeline/controllers.go:16-18` | engine | human and wait |
| `follow` controller | `explore/control.go:16` | content library | a scripted controller |
| `hunt` controller | `combat/install.go:110` | content library | a scripted controller |
| `still` controller | `combat/install.go:107` | content library | a scripted controller |
| `mind` controller | `agents/mind.go:203` | engine | the planner controller |
| `htn`, `goap` planners | `agents/mind.go:194`, `:197` | engine | algorithms over content operators |
| `score` chooser | `combat/install.go:113` | engine | argmax over a content formula, ties by stream |
| pickers `self`, `go_to`, `wander`, `seek_ground` | `agents/mind.go:191`, `agents/movement.go:27-36` | engine | spatial queries any game uses |
| pickers `take`, `put`, `consume`, `corpse` | `agents/things.go:32-38`, `agents/movement.go:33` | content library | target choice by tag, as rules |
| pickers `engage`, `flee` | `agents/fight.go:30`, `:33` | content library | rules over believed hostiles |
| system `combat.expire` | `combat/install.go:38` | engine | timed tags expire |
| system `combat.alert` | `combat/install.go:123` | setting content | the party's alert |
| system `explore.party_control` | `explore/control.go:25` | setting content | individual control on alert |
| system `agents.drives` | `agents/drives.go:63` | content library | drives rise each phase |
| system `agents.rethink` | `agents/fight.go:36` | engine | the planner's re-decision cadence |
| system `agents.recruits` | `agents/recruits.go:65` | setting content | quitting and robbing |
| system `agents.far` | `agents/lod.go:51` | engine | level of detail |
| system `inventory.refill` | `inventory/inventory.go:30` | content library | stock refills each phase |
| triggers runner | `effects/triggers.go:37` | engine | rules on events |
| spawners `body`, `protected` | `anatomy/install.go:28`, `:31` | content library | template field defaults; parts spawned by a library rule |
| spawners `inventory`, `source` | `inventory/inventory.go:24`, `:27` | engine | field defaults from the template |
| spawner `actor` | `timeline/install.go:45` | engine | agents from templates |
| spawner `triggers` | `effects/triggers.go:33` | engine | compiled with the template |
| spawner `drives` | `agents/drives.go:28` | content library | weights drawn by a formula at spawn |
| spawners `affordances`, `mind` | `agents/landmarks.go:23`, `agents/mind.go:173` | engine | field defaults |
| spawner `allegiance` | `combat/install.go:96` | engine | field defaults |
| spawners `party`, `party members` | `sim/spawn.go:174`, `:185` | content library | a group spawns its members by a rule |
| hook `SetChannels` | `anatomy/install.go:34` | engine | the channel relation from content |
| hook `SetSpeed` | `anatomy/install.go:35` | setting content | the speed formula |
| hook `SetHostile` | `combat/install.go:119` | setting content | a hostility formula over `faction` |
| the death rule | `combat/death.go:38` | setting content | a trigger on `integrity` changes |
| functioning part | `anatomy/query.go:24` | setting content | a formula |
| goal choice | `agents/choose.go:58-106` | engine, with content formulas | argmax over goals; the keep bonus is already content |
| forgetting | `knowledge/knowledge.go:68` | engine, with a content order | the cap and the order are declared; "the controlled party never forgets" becomes a declared exemption tag |
| step rules, climbing, drops | `hexmap/step.go`, `actions/actions.go:21` | engine | movement rules: a content-declared profile |
| step cost | `explore/install.go:232` | content library | `lib/move.cost` |
| waking after a wipe | `explore/wake.go:28` | setting content | a rule |
| sight per party, combat and agents | `explore/explore.go:137`, `combat/alert.go:68`, `agents/sense.go:67` | engine, with content profiles | three named sight profiles |
| what an agent records when it sees | `agents/sense.go:103-118` | content library | an observation rule |
| far travel and promotion | `agents/lod.go:141` | engine | level of detail |
| search budgets | `combat/controller.go:27`, `agents/movement.go:20`, `explore/follow.go:18`, `agents/lod.go:27` | engine guard, value in content | declared per movement profile |
| `heldCellCost`, `searchRadius`, `placeReach`, export `reach` | `agents/movement.go:23`, `explore/explore.go:295`, `agents/lod.go:29`, `explore/export.go:354` | content declaration | tuning |
| generation tries and repair rounds | `worldgen/settlement.go:36`, `worldgen/landmark.go:15`, `worldgen/verify.go:24` | engine guard, value in content | declared per stage |
| join weight floor | `worldgen/join.go:194` | content declaration | a stage parameter |
| `maxHandOffs`, `MaxOptions`, `MaxChannelSets`, `maxSights` | `timeline/timeline.go:23`, `actions/options.go:20`, `actions/choices.go:20`, `hexmap/sight.go:49` | engine | guarantees that stop runaway loops, not tuning |
| `ChunkSize` | `hexmap/chunk.go:6` | engine | storage layout |
| `LogLines` | `game/log.go:11` | content declaration | the view's log length |

---

## 5. The architecture

### 5.1 Where things live

- `internal/engine/` is the **simulation core**. It imports nothing outside itself but the standard library and the libraries named in the tech design. It holds 12 components.
- `internal/core/` keeps only **this game's shell**: `api` (the game's typed commands, events and views, with aliases to the engine's plain types), `game` (the game's adapter over the engine's session) and `game/gametest`. They keep their paths and names, so the C2-03 game-level tests never change.
- `internal/content/` keeps `content.Registry` and `contenttest` as thin facades over `engine/registry`, for the same reason.
- `content/lib/` is the content library, and `content/data` and `content/test` the two setting content sets. Both import the library.

### 5.2 The components

Every piece of state has exactly one owner, and only the owner's API changes it. All engine state lives in one `kernel.World`, so the one writer is whatever holds the world; the components are views onto their own slices of it.

#### kernel

The world's handle: UIDs, named random streams, the event queue, the codec for plain data, and the plain types every component shares.

- **Owns:** the UID counter, every stream's state, the queue of events not yet drained.
- **Depends on:** nothing in the engine.
- **API (firm):**

```go
type UID uint64
type Cell struct{ Hex Hex; Depth int }
type Event struct{ Kind EventKind; Params Params }   // the registry interns each declared kind
type Text struct{ ID string; Args map[string]string }

func NewWorld(seed uint64) *World
func (w *World) NewUID() UID
func (w *World) Stream(name StreamID) *Stream              // StreamID is resolved at load
func (s *Stream) IntN(n int) int
func (s *Stream) Float64() float64
func (w *World) Emit(e Event)
func Subscribe(w *World, handler string, kind EventKind, fn func(Event) error)
func (w *World) Drain() ([]Event, error)                   // handlers run in subscription order
```

#### registry

Content, compiled: declarations decoded from CUE, rules compiled from the rule language, every name interned as a dense index, every formula and rule compiled once.

- **Owns:** the compiled content, which never changes after load. Hot reload builds a new registry.
- **Depends on:** `kernel` (plain types).
- **API (firm):**

```go
func Load(fsys fs.FS, root string) (*Registry, error)
func (r *Registry) Hash() [32]byte
func (r *Registry) Schema() *Schema            // fields, tags, relations, templates, terrains
func (r *Registry) FieldID(name string) (FieldID, bool)   // load time and tests only
func (r *Registry) Template(id TemplateID) *Template
func (r *Registry) Program(id RuleID) *Program // a compiled rule, ready to run
func (r *Registry) Text(id string) (string, bool)
func (r *Registry) Render(t kernel.Text) string
```

#### store

The entities and their content-declared fields, tags and relations.

- **Owns:** every entity's values except its position (`space`), its time (`timeline`), its beliefs (`observe`), its controller memory (`control`) and its far state (`detail`).
- **Depends on:** `kernel`, `registry`.
- **API (firm):**

```go
func (s *Store) Spawn(t registry.TemplateID) (kernel.UID, error)
func (s *Store) Despawn(id kernel.UID)
func (s *Store) Alive(id kernel.UID) bool
func (s *Store) Number(id kernel.UID, f registry.FieldID) (float64, bool)
func (s *Store) SetNumber(id kernel.UID, f registry.FieldID, v float64) error   // clamps to the declared bounds
func (s *Store) ID(id kernel.UID, f registry.FieldID) (registry.ID, bool)
func (s *Store) SetID(id kernel.UID, f registry.FieldID, v registry.ID) error
func (s *Store) Count(id kernel.UID, f registry.FieldID, key registry.ID) int
func (s *Store) AddCount(id kernel.UID, f registry.FieldID, key registry.ID, delta int) error
func (s *Store) Has(id kernel.UID, t registry.TagID) bool
func (s *Store) Tag(id kernel.UID, t registry.TagID, until int64)   // a tick; 0 for no end
func (s *Store) Untag(id kernel.UID, t registry.TagID)
func (s *Store) Target(id kernel.UID, r registry.RelationID) (kernel.UID, bool)
func (s *Store) Sources(target kernel.UID, r registry.RelationID) []kernel.UID   // in UID order
func (s *Store) Relate(id kernel.UID, r registry.RelationID, target kernel.UID) error
func (s *Store) Unrelate(id kernel.UID, r registry.RelationID)
func (s *Store) Query(q Query) iter.Seq[kernel.UID]       // in UID order
```

- **Events emitted:** `spawned`, `despawned`, `tag_expired`, and, for fields content marks `watched`, `changed`.

#### space

The world's cells and who stands in them, and the algorithms over both: moving, sight, paths, reach, the chunk graph. **All map state has this one owner.**

- **Owns:** chunks, edits, bounds, positions, the occupancy index, the chunk graph, and the caches for sight and reach.
- **Depends on:** `kernel`, `registry`.
- **API (firm):**

```go
type Source interface{ Chunk(key ChunkKey) (*Chunk, error) }   // gen supplies it
func (s *Space) Terrain(c kernel.Cell) (registry.TerrainID, error)
func (s *Space) Edit(c kernel.Cell, t registry.TerrainID) error
func (s *Space) Edits() []Edit
func (s *Space) Regenerate(src Source, keep func(kernel.Cell) bool)
func (s *Space) Prepare(keys []ChunkKey) error            // loads chunks, so later reads are pure
func (s *Space) Unload(keep func(ChunkKey) bool)
func (s *Space) Place(id kernel.UID, at kernel.Cell) error
func (s *Space) Remove(id kernel.UID)
func (s *Space) Position(id kernel.UID) (kernel.Cell, bool)
func (s *Space) At(c kernel.Cell) []kernel.UID             // in UID order
func (s *Space) Within(center kernel.Cell, radius, depths int) iter.Seq[kernel.UID]
func (s *Space) Step(from kernel.Cell, dir kernel.Dir, m registry.MoveID) (Step, Refusal, error)
func (s *Space) Path(from, to kernel.Cell, m registry.MoveID, extra CostFunc, budget int) ([]kernel.Cell, bool, error)
func (s *Space) Reachable(from kernel.Cell, m registry.MoveID, steps int, known func(kernel.Cell) bool) ([]kernel.Cell, error)
func (s *Space) Visible(from kernel.Cell, p registry.SightID) ([]kernel.Cell, error)
func (s *Space) Sees(from, to kernel.Cell, p registry.SightID) (bool, error)
func (s *Space) Route(from, to ChunkArea, budget int) (Route, bool, error)
```

- **Events emitted:** `moved` (with the step's kind and how far it dropped), `cell_changed`.

A **move profile** (`registry.MoveID`) is content's step rules: highest step up, step down, drop, and which terrain property is solid. A **sight profile** is 3.4's.

#### gen

The generation pipeline: a pure function from seed, epoch and content to chunks and the entities in them.

- **Owns:** nothing. It returns values.
- **Depends on:** `kernel`, `registry`, `space` (for the chunk type and the step test in the guarantees).
- **API (firm):**

```go
type Stage interface{ Run(in *StageInput) error }
func RegisterStage(name string, s Stage, check CheckParams) error   // engine stages only, at init
func NewSource(reg *registry.Registry, seed uint64, epoch int) (*Source, error)   // a space.Source
func (s *Source) Spawns(key space.ChunkKey) ([]Spawn, error)
func (s *Source) Fixed() []FixedPlace
```

#### timeline

Time: now, the calendar, channels, pending actions and ready ticks.

- **Owns:** Now, the queue, every channel's busy-until, every pending action, every agent's ready tick and parked flag.
- **Depends on:** `kernel`, `registry`, `store` (the channel relation).
- **API (firm):**

```go
type Tick int64
type Due struct{ Landing PendingID; Ready []kernel.UID; At Tick }   // a batch of agents ready at At, in UID order
func (t *Timeline) Now() Tick
func (t *Timeline) Next() (Due, bool)
func (t *Timeline) Channels(id kernel.UID, tag registry.TagID) []Channel
func (t *Timeline) Free(c Channel) bool
func (t *Timeline) Occupy(c Channel, ticks Tick, locked bool) error
func (t *Timeline) Extend(c Channel, ticks Tick) error
func (t *Timeline) Release(c Channel) error
func (t *Timeline) Start(p Pending) (PendingID, error)
func (t *Timeline) Cancel(p PendingID, reason kernel.Text)
func (t *Timeline) Pending(of kernel.UID) []PendingID
func (t *Timeline) WaitUntil(id kernel.UID, at Tick)
func (t *Timeline) Park(id kernel.UID)
func (t *Timeline) Unpark(id kernel.UID)
```

- **Events emitted:** `action_started`, `action_landed`, `action_canceled`, `ready`, and one per content cadence (`phase_started`, `day_started`, by content's names).

#### observe

Percepts, beliefs and memory of cells.

- **Owns:** every knower's facts and memory of cells.
- **Depends on:** `kernel`, `registry`, `store`, `space`.
- **API (firm):**

```go
type Percept struct {
	Agent   kernel.UID
	Tick    timeline.Tick
	Self    []Value          // the agent's perceivable fields, in schema order
	Visible []Sighting       // entities and their perceivable fields, in UID order
	Cells   []CellSeen       // visible cells and their terrain, in cell order
	Facts   []kernel.Fact    // beliefs, sorted by key
}
func (o *Observe) Percept(agent kernel.UID) (Percept, error)   // pure once space.Prepare has run
func (o *Observe) Learn(knower kernel.UID, f kernel.Fact)
func (o *Observe) Forget(knower kernel.UID, key kernel.FactKey) bool
func (o *Observe) Beliefs(knower kernel.UID, claim registry.ClaimID) []kernel.Fact
func (o *Observe) MarkSeen(knower kernel.UID, cells []kernel.Cell)
func (o *Observe) HasSeen(knower kernel.UID, c kernel.Cell) bool
```

- **Events emitted:** `fact_learned`.

#### rules

The rule runtime: legal sets, resolving actions, triggers, and the engine verbs.

- **Owns:** nothing that persists. A rule's state lives in fields (part 7's ninth need).
- **Depends on:** `kernel`, `registry`, `store`, `space`, `timeline`, `observe`.
- **API (firm):**

```go
type Action struct {
	Record registry.ActionID
	Target kernel.UID
	Cell   *kernel.Cell
	Dir    *kernel.Dir
	Chosen []registry.ID
}
func (r *Rules) Legal(agent kernel.UID) ([]Option, error)     // each Option: an Action, enabled, a reason, a label
func (r *Rules) Mask(agent kernel.UID) (Mask, error)          // the legal set over the action space
func (r *Rules) Start(agent kernel.UID, a Action) error        // an illegal action emits rejected, not an error
func (r *Rules) Land(p timeline.PendingID) error
func (r *Rules) Handle(e kernel.Event) error                   // runs the triggers on e
func (r *Rules) Call(rule registry.RuleID, args Args) (Value, error)
```

- **Events handled:** every event, for triggers. **Events emitted:** whatever rules emit, plus `rejected`.

#### control

Controllers: who decides for each agent, and the memory they keep.

- **Owns:** each agent's controller name, delegate, goal, plan and claims.
- **Depends on:** `kernel`, `registry`, `store`, `space`, `timeline`, `observe`, `rules`.
- **API (firm):**

```go
type Decision struct {
	Agent   kernel.UID
	Percept observe.Percept
	Legal   []rules.Option
	Memory  *Memory
}
type Verdict struct {
	Action int            // an index into Legal, or -1 to wait
	Until  timeline.Tick  // for a wait
	Human  bool           // stop the step: the session asks the player
}
type Controller interface{ Decide(d Decision) (Verdict, error) }
func Register(name string, c Controller) error   // engine kinds only: human, planner, script, random, external
func (c *Control) Decide(agent kernel.UID) (Verdict, error)
func (c *Control) Delegate(agent kernel.UID, to registry.ControllerID) error
func (c *Control) Resume(agent kernel.UID)
```

Content names the controller per template. `script` runs a content rule; `planner` runs GOAP or HTN over content operators.

#### detail

Level of detail: which agents are near and decide cell by cell, and which are far, deciding less often and travelling the chunk graph.

- **Owns:** each far agent's next decision and its route.
- **Depends on:** `kernel`, `registry`, `store`, `space`, `timeline`, `control`.
- **API (firm):**

```go
func (d *Detail) Update(focus []kernel.Cell) error   // promotes and demotes by the content radius
func (d *Detail) Far(id kernel.UID) bool
func (d *Detail) Due() (timeline.Tick, bool)
func (d *Detail) Run(at timeline.Tick) error         // far decisions: pure plans on other goroutines, applied in UID order
```

#### measure

Signals and outcomes from content formulas.

- **Owns:** nothing: it only reads.
- **Depends on:** `kernel`, `registry`, `store`, `space`, `observe`.
- **API (firm):**

```go
func (m *Measure) Signal(agent kernel.UID, s registry.SignalID) (float64, error)
func (m *Measure) Outcomes() ([]Outcome, error)   // in content order
```

#### session

The public API of the engine: one run, its commands, its view, saves, replays, and the learning interface.

- **Owns:** the command history, the message log, the content swap, and the save format.
- **Depends on:** every other component.
- **API (firm):**

```go
func New(reg *registry.Registry, cfg Config) (*Session, error)
func (s *Session) Apply(cmd Command) ([]kernel.Event, error)
func (s *Session) View() (View, error)               // generic: options, log, timeline, percept, plan view
func (s *Session) Save(w io.Writer) error
func Load(reg *registry.Registry, r io.Reader) (*Session, error)
func (s *Session) Hash() ([32]byte, error)
func (s *Session) History() []Command
func (s *Session) SwapContent(reg *registry.Registry) error
```

`internal/core/game` wraps a session and turns its generic events and view into this game's `api` types. It names no content: content gives it the field names it shows (part 6, choice 5).

### 5.3 The top-level graph

Every arrow goes through the API named on it.

```mermaid
flowchart TB
  game[core/game: this game's shell]
  harness[harness]
  session[session]
  measure[measure]
  detail[detail]
  control[control]
  rules[rules]
  observe[observe]
  timeline[timeline]
  gen[gen]
  space[space]
  store[store]
  registry[registry]
  kernel[kernel]
  harness -->|Env.Reset, Env.Step| session
  game -->|Session.Apply, View, Save| session
  session -->|Measure.Signal, Outcomes| measure
  session -->|Detail.Update, Run| detail
  session -->|Control.Decide| control
  session -->|Rules.Legal, Start, Land| rules
  session -->|Timeline.Next| timeline
  session -->|gen.NewSource| gen
  session -->|Space.Prepare, Regenerate, Unload| space
  detail -->|Control.Decide| control
  detail -->|Space.Route, Place| space
  control -->|Rules.Legal| rules
  control -->|Observe.Percept| observe
  rules -->|engine verbs: Store.Set, Tag, Relate| store
  rules -->|Space.Place, Step, Path, Within| space
  rules -->|Timeline.Start, Occupy| timeline
  rules -->|Observe.Learn| observe
  measure -->|Store and Observe queries| observe
  observe -->|Space.Visible, Sees| space
  observe -->|Store queries| store
  timeline -->|Store.Sources: the channel relation| store
  gen -->|space.Chunk, Step| space
  store -->|Registry.Schema| registry
  space -->|Registry move and sight profiles| registry
  registry -->|plain types| kernel
```

The table form, for checking one owner per piece of state:

| State | Owner | Changed only through |
| --- | --- | --- |
| UIDs, streams, the event queue | `kernel` | `NewUID`, `Stream`, `Emit` |
| Compiled content | `registry` | `Load` (a new registry) |
| Fields, tags, relations | `store` | `Set*`, `Tag`, `Relate`, `Spawn` |
| Cells, chunks, edits, positions, the chunk graph, caches | `space` | `Edit`, `Regenerate`, `Place`, `Remove`, `Unload` |
| Now, pending actions, channels, ready ticks | `timeline` | `Start`, `Occupy`, `WaitUntil`, `Park` |
| Beliefs, memory of cells | `observe` | `Learn`, `Forget`, `MarkSeen` |
| Controller, delegate, goal, plan, claims | `control` | `Decide`, `Delegate`, `Resume` |
| Far state | `detail` | `Update`, `Run` |
| History, log, save format | `session` | `Apply`, `Load` |

### 5.4 The learning interface

`session.Env` drives a run one agent's decision at a time, for a learned policy in Go or, through `cmd/harness serve`, for an outside process speaking JSON lines on stdin and stdout.

```go
type EnvConfig struct {
	External []registry.TemplateID   // agents of these templates are decided through Step
	Signal   registry.SignalID       // the reward signal
	MaxTicks timeline.Tick           // truncation
}
type Observation struct {
	Agent   kernel.UID
	Percept observe.Percept
	Legal   []rules.Option
	Mask    rules.Mask
}
type Transition struct {
	Next       Observation   // the next agent that must choose
	Reward     float64       // for the agent that just chose, since its last action
	Done       bool          // no external agent is left
	Truncated  bool          // MaxTicks passed
	Events     []kernel.Event
}
func NewEnv(reg *registry.Registry, cfg EnvConfig) *Env
func (e *Env) Reset(seed uint64, params Params) (Observation, error)
func (e *Env) Step(action int) (Transition, error)
func (e *Env) Clone() (*Env, error)   // a deep copy, for search; costs a world copy
```

**Side by side.** Each `Env` owns its own `kernel.World`, so each is its own one writer. Many run at once on separate goroutines, sharing only the immutable registry (and its compiled rules, frozen). `RunMany(reg, cfg, seeds, policy, workers)` runs them and returns their results in seed order, never in finishing order, which is rule 3's "parallel, then in order".

**Compared with what the owner may know:**

- **PettingZoo's agent–environment cycle.** `env.reset(seed)`, `for agent in env.agent_iter(): obs, reward, term, trunc, info = env.last(); env.step(action)`, with an `action_mask` in the observation. `Env` is the same cycle: `Step` returns the next agent to choose, its percept and mask, and the reward of the one that just chose.
  - The order of agents comes from the timeline, not a fixed rotation. An agent may choose several times before another chooses once, because its actions are shorter.
  - Agents the engine's own controllers drive never appear in the cycle.
- **OpenSpiel.** `state.legal_actions(player)`, `state.apply_action(a)`, `state.current_player()`, with chance nodes. `Legal` and `Mask` match `legal_actions`, and `Clone` gives the copy that tree search needs.
  - Chance is not exposed as chance nodes: a rule draws from a named stream inside resolution. Exposing it would make every draw a decision point and every rule a state machine. A search that needs chance can clone and replay with different seeds.
- **The action space.** It is not a fixed `Discrete(n)` across all states, because targets are entities that come and go. The mask is over content's action space (action record times argument slot, such as "the nth visible body by distance"), with the structured `Legal` list beside it for a policy that reads it.
- **Simultaneity.** If C2-05 picks "together", `Env` also offers PettingZoo's parallel API (`StepAll(actions map[kernel.UID]int)`) for the batch the timeline returns.

### 5.5 The reuse boundary

A second game on the same engine supplies:

- **Content:** its declarations (schema, templates, terrains, move and sight profiles, geographies, calendar, action space, signals) and its rules, importing `content/lib` or not.
- **Optionally, a shell:** its own typed `api` and view, as `internal/core` is for this one. Without one, it uses `session.View` as it is.
- **Nothing else.** No Go in `internal/engine`.

**The check:**

- depguard: `internal/engine/**` imports nothing from `internal/core`, `internal/content`, `internal/frontend`, `internal/harness` or `cmd`.
- A test, `internal/engine/words_test.go`, reads a list of setting words (`party`, `faction`, `integrity`, `graft`, `clay`, `body`, `part`, `wound`, and more). It walks every Go file under `internal/engine` with `go/ast` and fails on any identifier, comment or string literal that holds one.
- A second content set, `internal/engine/testdata/toy`: a few agents gathering on a small map, in nothing of this game. A test plays it through `session` and `Env`. It is the proof that the engine runs a game that isn't this one.

### 5.6 AGENTS.md rule 2, rewritten

> 2. **Components hold.** The simulation core is `internal/engine`: `kernel`, `registry`, `store`, `space`, `gen`, `timeline`, `observe`, `rules`, `control`, `detail`, `measure` and `session`. Each owns its state and is reached only through its exported API. A component imports only the components below it in the order just given (`gen` may also import `space`). The engine imports nothing game-specific: no `internal/core`, `internal/content`, frontend, harness or `cmd`, and no word from this game's setting. This game is content (`content/lib`, `content/data`) plus the shell in `internal/core` (`api`, `game`), which reaches the engine only through `session`.

### 5.7 The depguard rules

```yaml
    depguard:
      rules:
        core-is-pure:
          files:
            - "**/internal/core/**/*.go"
            - "**/internal/engine/**/*.go"
          deny:
            - pkg: "charm.land"
              desc: "the core must not import UI packages"
            - pkg: "github.com/charmbracelet"
              desc: "the core must not import UI packages"
            - pkg: "github.com/hajimehoshi/ebiten"
              desc: "the core must not import UI packages"
        engine-is-game-free:
          files:
            - "**/internal/engine/**/*.go"
          deny:
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/core"
              desc: "the engine imports nothing game-specific (AGENTS.md rule 2)"
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
              desc: "the engine imports nothing game-specific (AGENTS.md rule 2)"
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/frontend"
              desc: "the engine imports nothing game-specific (AGENTS.md rule 2)"
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/harness"
              desc: "the engine imports nothing game-specific (AGENTS.md rule 2)"
        shell-through-session:
          files:
            - "**/internal/core/**/*.go"
            - "**/internal/frontend/**/*.go"
            - "**/internal/harness/**/*.go"
            - "!$test"
          deny:
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
              desc: "the game reaches the engine through session (AGENTS.md rule 2)"
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
              desc: "the game reaches the engine through session (AGENTS.md rule 2)"
            # ... the same entry for gen, timeline, observe, rules, control, detail and measure
        kernel-is-the-base:
          files: ["**/internal/engine/kernel/**"]
          deny:
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/"
              desc: "kernel imports no other component"
        registry-below-state:
          files: ["**/internal/engine/registry/**"]
          deny: &above-registry
            - pkg: "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
              desc: "components import only those below them (AGENTS.md rule 2)"
            # ... and space, gen, timeline, observe, rules, control, detail, measure, session
        # One rule per component in the same shape: store denies space and above; space denies gen and
        # above; gen denies timeline and above; timeline denies observe and above, and so on, with
        # session denying nothing.
        randomness-through-streams:
          files:
            - "$all"
            - "!**/internal/engine/kernel/**"
          deny:
            - pkg: "math/rand"
              desc: "use kernel streams (AGENTS.md rule 3)"
            - pkg: "math/rand/v2"
              desc: "use kernel streams (AGENTS.md rule 3)"
```

The lock-in task writes the elided entries out in full; depguard has no "below" operator.

### 5.8 The two tech-design positions this reverses

"What stays concrete" now says:

> - **Primitives in Go, compositions in data.** No embedded scripting language beyond Expr formulas; a new primitive is a deliberate code change.
> - **A seam needs a feature.** No abstraction goes in unless the game design names something that needs it.

The new text:

> - **Verbs in Go, mechanics in content.** The engine supplies setting-free verbs, queries and algorithms, and nothing else. Every mechanic of the game, damage and stepping included, is a content rule built from those verbs in the rule language. A new verb is a deliberate code change, and must pass the three tests of the engine–content divide: no setting word, something content can't do well, and reused.
> - **Reuse is a goal.** The engine is built to run more than this game: each component's API is designed for any discrete simulation of many agents, and a second game supplies content and nothing else. A seam still needs a reason; "another game would need it" is one.

---

## 6. Choices

Each big choice: the options, what each costs, and a recommendation. The ones the owner should decide are filed as questions, and the tasks that need their answer depend on them.

1. **How the store holds content-declared state** (decided as (b), an own column store, in [C2-07](C2-07-entity-store.md); the owner adds that an ECS is clearly suited to this problem space, so the store keeps its shape: rows as entities, fields as components, systems as queries over columns).
   - (a) Keep Ark, and register one generic component per value kind (a `Numbers` slice, a `Tags` bit set, an `IDs` slice) whose layout the registry fixes per template. Small change, and saves through ark-serde stay. But each read indexes a slice inside a component, and archetypes stop meaning anything.
   - (b) An own column store: one dense column per declared field, indexed by a dense entity row, with a free list and UID map. Fastest reads (one array index), simplest saves (columns are plain slices), no reflection. Costs writing and testing the store (about 600 lines) and dropping ark-serde.
   - (c) Ark with one generated Go component per declared field (code generated from content at build time). Fast, but content changes need a rebuild, which breaks hot reload and the "content is data" promise.
   - **Recommendation, chosen by the owner:** (b). The hot paths read a few numbers per entity, and a column store makes that an array index with no map lookups or reflection. Saves get simpler, not harder.
2. **Who decides when agents are ready on one tick:** decided as **together** ([C2-05](C2-05-simultaneity.md), 3.8).
3. **The rule language:** filed as [C2-06](C2-06-rule-language.md) (part 7).
4. **Where the engine lives.**
   - (a) `internal/engine`, with `internal/core` left as the game's shell. The C2-03 tests import `game`, `api`, `content` and `harness` and stay unchanged, and the depguard check is a path prefix.
   - (b) `internal/core/<component>`, with `game` and `api` beside the components. Fewer moves, but the "engine imports no game" check must then list the shell's packages one by one, and the engine is harder to lift out.
   - **Recommendation:** (a). Not filed as a question: it changes no behavior and is easy to reverse with `gopls rename`.
5. **How the game's typed view is built.** The C2-03 goldens pin `api.View` as it is.
   - (a) The shell builds `api.View` from session queries, naming fields through content config keys, such as `view.bodies.integrity: "integrity"`.
   - (b) Content declares the panels and the engine builds a generic panel view. That changes `api.View`, and with it every golden.
   - **Recommendation:** (a) for C2, and (b) as a later follow-up once the goldens may change.
6. **Typed events.** The game-level tests read typed events (`api.PartDamaged` and so on).
   - **Recommendation:** content declares each event's name and parameters, the engine emits `kernel.Event`, and the shell decodes each into its `api` struct by kind through the existing `api.Codec`. A test checks that every declared event has a struct whose fields match.
7. **The content library's home.** `content/lib` as a CUE package and rule modules, imported by both content sets.
   - The test content then plays the same mechanics as the game, with its own numbers. That is what the test content is for: tests of mechanics.
   - The other option, a copy per set, drifts.
8. **The action space for masks.** Content declares slots per action record: "the nth option of this choice", "the nth visible entity by distance", "direction 0 to 5". The mask has a fixed length per content set. A slot past what exists is masked off.
9. **Hot reload with dense indices.** A new registry renumbers everything. `SwapContent` re-interns the live state by name: it reads each column's field name in the old registry and finds it in the new one. That costs one pass over the store per reload, which is fine in dev builds. A field the new content drops is dropped from every entity.

---

## 7. The rule language

### 7.1 The engine vocabulary

These are the only verbs, queries, events and formula inputs a rule may use. None is a setting word. The vocabulary is defined once in Go, in `internal/engine/rules/vocabulary.go`, as a table of entries with their signatures and doc lines. `go tool task vocab` generates `docs/engine-vocabulary.md` from it, so the reference can't drift.

**Verbs** (they change state):

| Verb | Signature |
| --- | --- |
| `set` | `set(entity, field, value)` |
| `add` | `add(entity, field, delta) -> new value` (clamped to the field's bounds) |
| `add_count` | `add_count(entity, field, key, delta) -> new count` |
| `tag` | `tag(entity, tag)` |
| `tag_for` | `tag_for(entity, tag, ticks)` |
| `untag` | `untag(entity, tag)` |
| `relate` | `relate(entity, relation, target)` |
| `unrelate` | `unrelate(entity, relation)` |
| `spawn` | `spawn(template, cell?) -> entity` |
| `despawn` | `despawn(entity)` |
| `place` | `place(entity, cell)` |
| `unplace` | `unplace(entity)` |
| `edit_cell` | `edit_cell(cell, terrain)` |
| `regenerate` | `regenerate(keep_tag)` |
| `occupy` | `occupy(channels, ticks, locked=False)` |
| `extend` | `extend(channels, ticks)` |
| `release` | `release(channels, count)` |
| `cancel_actions` | `cancel_actions(entity, when=None)` |
| `wait_until` | `wait_until(entity, tick)` |
| `delegate` | `delegate(entity, controller)` |
| `resume` | `resume(entity)` |
| `learn` | `learn(knower, subject, claim, value, origin, confidence)` |
| `forget` | `forget(knower, subject, claim, origin)` |
| `mark_seen` | `mark_seen(knower, cells)` |
| `emit` | `emit(event, **params)` |
| `reject` | `reject(text, **args)` |

**Queries** (they read only):

| Query | Signature |
| --- | --- |
| `get` | `get(entity, field) -> value` |
| `count` | `count(entity, field, key) -> int` |
| `has` | `has(entity, tag) -> bool` |
| `target_of` | `target_of(entity, relation) -> entity or None` |
| `sources_of` | `sources_of(entity, relation) -> [entity]` (UID order) |
| `template_of` | `template_of(entity) -> id` |
| `record` | `record(id) -> record` (a declared record's fields) |
| `alive` | `alive(entity) -> bool` |
| `position` | `position(entity) -> cell or None` |
| `at` | `at(cell) -> [entity]` |
| `within` | `within(cell, radius, depths, tag=None) -> [entity]` (UID order) |
| `distance` | `distance(a, b) -> int` |
| `terrain` | `terrain(cell) -> record` |
| `step_to` | `step_to(cell, dir, move) -> step or None` (`step.to`, `step.kind`, `step.drop`) |
| `refusal` | `refusal(cell, dir, move) -> refusal` |
| `path` | `path(from, to, move, budget) -> [cell] or None` |
| `reachable` | `reachable(from, move, steps) -> [cell]` |
| `sees` | `sees(a, b, sight) -> bool` |
| `visible` | `visible(entity, sight) -> [cell]` |
| `nearest` | `nearest(cell, tag, radius, move) -> entity or None` |
| `channels` | `channels(entity, tag) -> [channel]` |
| `free` | `free(channel) -> bool` |
| `pending` | `pending(entity) -> [pending action]` |
| `beliefs` | `beliefs(knower, claim) -> [fact]` |
| `has_seen` | `has_seen(knower, cell) -> bool` |
| `now` | `now() -> tick` |
| `random` | `random(stream) -> float in [0, 1)` |
| `random_int` | `random_int(stream, n) -> int` |
| `signal` | `signal(entity, name) -> number` |

**Events the engine emits:** `spawned`, `despawned`, `changed` (watched fields), `tag_expired`, `moved` (`from`, `to`, `kind`, `drop`), `cell_changed`, `action_started`, `action_landed`, `action_canceled`, `ready`, `fact_learned`, `rejected`, and each declared cadence (`phase_started`, `day_started`, or whatever content names them).

**Formula environment:** one environment for every formula and rule. It holds:

- `self`, `source` and `target` (entities, or `None`);
- `params` (the event's or the action's parameters);
- `chosen` (records picked for an action);
- `now`.

Every query above is available in it. A formula reads fields as `get(target, "integrity")`, or as `target.integrity` where the language allows attribute access, which the registry resolves to a field index at load.

### 7.2 The options

**A. CUE plus Expr, made better.**

- CUE declares the data, Expr the conditions and amounts, and steps become CUE lists of verb calls, with `for_each`, `if` and `let` as structured entries.
- Better: the registry type-checks every Expr against the one environment, with the file and line from CUE's positions; named helpers; and errors that point at the CUE source.

**B. Starlark (`go.starlark.net`) for behavior, CUE for declarations and parameters.**

- Starlark is a Python dialect made for configuration in Go programs (Bazel's).
- Deterministic: dicts keep insertion order, and there is no clock or random module unless given.
- Sandboxed: no I/O, no imports beyond what the host provides through `load`.
- Sure to stop: no `while`, no recursion by default, and `Thread.SetMaxExecutionSteps` as a hard cap.
- Every global is frozen after a module loads, so no state can live in the language.
- Names are resolved at load, with file and line. Types are checked only at run time.

**C. A language of the game's own**, with a parser, a type checker and a bytecode compiler written for it.

**D. A language of our own, compiled by a compiler written in OCaml.** The rules read as in option C, so 7.3's option C samples stand for it too. The difference is how the compiler is built and what it emits.

- **What it takes in and puts out.** It reads `.rules` files and the CUE-declared schema, which `cue export` turns into JSON for it. It type-checks them and emits one of three outputs:
  1. **Go source**, built into the binary.
  2. **Bytecode** for a VM written in Go.
  3. **WebAssembly**, run by `wazero`, a pure-Go runtime.
- **How the engine loads and runs it.**
  - Go source is compiled into the binary. There is no load step and no hot reload: a rule change means a rebuild. Go plugins don't work on Windows.
  - Bytecode is loaded by the registry like any content, but the VM, the vocabulary bindings and the checks are Go code that has to be written anyway. OCaml would then hold only the front end.
  - WebAssembly is loaded through `wazero`. Every verb call crosses the host boundary, and state is passed in as copies, so each call costs more.
- **Determinism and the cost model.**
  - Generated Go, or our own bytecode, is as deterministic as the engine.
  - WebAssembly is deterministic too, once NaN bits are canonicalized and the host gives the only randomness.
  - Generated Go is the fastest output. But the profile in 8.1 shows rule interpretation isn't where a step's time goes today, so speed doesn't argue for it.
  - 8.7's last fallback, translating rules to Go for release builds, gets the same speed from a translator written in Go.
- **The toolchain.**
  - Today everything builds and runs through `go` and `go tool task`, with nothing else installed, on Windows and Linux.
  - OCaml adds the OCaml compiler, opam, and dune. On Windows that means opam's MSYS2 or Cygwin environment.
  - CI needs a second toolchain and cache, and every agent session needs it installed.
  - Hot reload of rules would need the compiler on the player's or owner's machine, or shipped as a second binary per platform.
- **The cost of writing and keeping it.**
  - It costs everything option C costs: a language design, a checker, a code generator, error messages, editor support and docs.
  - On top of that, a second language in the repository, which neither the hooks, the linters nor `check-ci` know about.
  - OCaml is a fine language for compilers, with algebraic types and pattern matching. But the hard part of option C is designing the language and keeping it, not the parser.
- **Against Starlark, or another interpreter embedded in Go.** Starlark costs one Go module, needs no build step, reloads in place, and runs today. An OCaml compiler buys static types and native speed. A load-time check (7.4) covers most of the first, and the second isn't needed by the profile.

**Recommendation on D:** no. If the game ever wants its own language (option C), write its compiler in Go, so it runs through `go tool` like everything else. If rules ever dominate a profile, translate them to Go with a Go program (8.7). Neither needs OCaml.

Two others, briefly:

- **Lua** (`gopher-lua`). Familiar and fast enough, but:
  - `pairs` order is unspecified, so determinism needs discipline the language won't enforce;
  - stopping needs an instruction hook;
  - globals are mutable, so state can hide in the language.
- **A Go interpreter** (`yaegi`). Full Go, but:
  - map iteration is random;
  - nothing stops a loop;
  - a rule could import anything, so it is no sandbox;
  - slow, because it interprets reflection-heavy Go.
  - Neither fits.

**How they meet the needs, in order:**

| Need | A: CUE and Expr | B: Starlark | C: own | D: own, OCaml compiler |
| --- | --- | --- | --- | --- |
| Deterministic | yes | yes, with the engine's streams as the only randomness | yes, by design | yes, by design |
| Sandboxed, sure to stop | yes: no loops but `for_each` over finite lists | yes: step cap, no `while` or recursion | yes, by design | yes, by design |
| Errors at load with file and line | yes, once type-checked | names yes, types only at run, mitigated by a load-time check of each verb call's arity and literal kinds | yes, fully | yes, fully, at build time |
| Compiled once, fast on hot paths | Expr is a fast bytecode VM; steps are interpreted data | bytecode, roughly 2 to 5 times slower than Expr on one-line formulas (a guess, to measure in C2-14) | as fast as we make it | native, if it emits Go |
| Organized: modules, imports, reuse | weak: CUE packages and hidden fields, no functions | `load("//lib/body.star", "damage")`, functions, one file per topic | whatever we build | whatever we build |
| Both content sets, hot reload | yes | yes: modules recompile with the registry | yes | no, if it emits Go: a rule change is a rebuild |
| Easy for the owner and for agents | data is easy; logic in data reads badly (7.3) | reads as Python, which agents write well | new syntax nobody knows, and no editor support | the same, and its compiler in a second language |
| Testable with the test content | yes | yes | yes | yes |
| State in the world, not the language | yes | yes: frozen globals | by design | by design |
| Keeps rule 10 | yes | yes: rules run only on events and cadences, and can't schedule an outcome | yes | yes |
| Cost to build | small | medium: the vocabulary as Starlark builtins, a loader, the load-time checks | large: a parser, a checker, a compiler, tooling and docs | larger: C's cost, plus OCaml, opam and dune on every machine and in CI |

### 7.3 The same rules in each option

The four rules:

- `damage`, a library rule built from engine verbs;
- the fall injury trigger that uses it;
- `rest`, an action whose effect runs several steps and branches: find a bed within range, or refuse; record it as where the group wakes; mend every attached part by one; satisfy the rest drive;
- the `flee` operator and its picker.

#### A. CUE plus Expr

```cue
// content/lib/body.cue
library: damage: {
	params: {parts: #Selector, amount: #Formula}
	do: [{
		for_each: "parts"
		as:       "part"
		do: [
			{let: "lost", be: "min(get(part, \"integrity\"), amount)"},
			{if: "lost > 0", do: [
				{do: "add", params: {entity: "part", field: "integrity", delta: "-lost"}},
				{do: "emit", params: {event: "part_damaged", part: "part", body: "target_of(part, \"part_of\")", amount: "lost"}},
			]},
		]
	}]
}

// content/data/templates.cue
_fallInjury: {
	on:   "fell"
	role: "target"
	if:   "params.cells >= 2"
	do: [{call: "library.damage", params: {parts: "target:legs", amount: "params.cells - 1"}}]
}

// content/data/actions.cue
"action.rest": {
	uses: [{tag: "body", count: 1}]
	target:   "self"
	recovery: "240"
	on_land: [
		{let: "bed", be: "nearest(position(self), \"affordance.rest\", 2, \"move.walk\")"},
		{if: "bed == nil", do: [{do: "reject", params: {text: "text.explore.no_rest"}}]},
		{if: "bed != nil", do: [
			{do: "set", params: {entity: "target_of(self, \"member_of\") ?? self", field: "rest_place", value: "position(bed)"}},
			{for_each: "sources_of(self, \"part_of\")", as: "part", do: [
				{call: "library.heal", params: {parts: "part", amount: "1"}},
			]},
			{call: "library.satisfy", params: {entity: "self", drive: "drive.rest", amount: "100"}},
		]},
	]
}

// content/data/operators.cue
"operator.flee": {
	pre: [{fact: "drive_met", tag: "drive.safety", not: true}]
	eff: [{fact: "drive_met", tag: "drive.safety"}]
	does: {action: "action.step", target: "picker.flee"}
}
pickers: "picker.flee": {
	pick: [
		{let: "foes", be: "filter(beliefs(self, \"claim.at\"), {hostile(self, #.subject)})"},
		{if: "len(foes) == 0", do: [{return: "nil"}]},
		{let: "gap", be: "{ min(map(foes, {distance(#cell, #.cell)})) }"},
		{let: "best", be: "max_by(filter(0..5, {step_to(position(self), #, \"move.walk\") != nil}), {gap(step_to(position(self), #, \"move.walk\").to)})"},
		{if: "best == nil || gap(best) <= gap(position(self))", do: [{do: "delegate", params: {entity: "self", controller: "controller.hunt"}}, {return: "nil"}]},
		{return: "{dir: best}"},
	]
	finished: "len(filter(beliefs(self, \"claim.at\"), {hostile(self, #.subject)})) == 0"
}
```

Every step is a string inside a struct inside a list. The picker needs closures inside Expr strings inside CUE, and `let` scoping that CUE knows nothing of. That is what "expressing behavior in it is weird" means.

#### B. Starlark, with CUE declarations

```python
# content/lib/body.star
def damage(parts, amount):
    for part in parts:
        lost = min(get(part, "integrity"), amount)
        if lost <= 0:
            continue
        add(part, "integrity", -lost)
        emit("part_damaged", part = part, body = target_of(part, "part_of"), amount = lost)

def heal(parts, amount):
    for part in parts:
        add(part, "integrity", amount)   # clamped to max_integrity by the field's declared bound
```

```python
# content/data/rules/injuries.star
load("//lib/body.star", "damage")
load("//lib/select.star", "parts_in_slot")

def fall_injury(event):
    if event.cells >= 2:
        damage(parts_in_slot(event.target, "legs"), event.cells - 1)
```

```cue
// content/data/templates.cue: the trigger is declared, the behavior is named
_fallInjury: {on: "fell", role: "target", run: "injuries.fall_injury"}
```

```python
# content/data/rules/rest.star
load("//lib/body.star", "heal")
load("//lib/drives.star", "satisfy")

def rest(action):
    me = action.source
    bed = nearest(position(me), "affordance.rest", 2, "move.walk")
    if bed == None:
        return reject("text.explore.no_rest")
    group = target_of(me, "member_of") or me
    set(group, "rest_place", position(bed))
    heal(sources_of(me, "part_of"), 1)
    satisfy(me, "drive.rest", 100)
```

```python
# content/lib/pickers.star
def believed_foes(me):
    return [f for f in beliefs(me, "claim.at") if hostile(me, f.subject)]

def flee(me, step):
    foes = believed_foes(me)
    if not foes:
        return None
    here = position(me)
    def gap(cell):
        return min([distance(cell, f.cell) for f in foes])
    best, best_gap = None, gap(here)
    for dir in range(6):
        s = step_to(here, dir, "move.walk")
        if s and not at(s.to) and gap(s.to) > best_gap:
            best, best_gap = dir, gap(s.to)
    if best == None:
        delegate(me, "controller.hunt")
        return None
    return action(dir = best)

def flee_finished(me, step):
    return not believed_foes(me)
```

```cue
// content/data/operators.cue
"operator.flee": {
	pre: [{fact: "drive_met", tag: "drive.safety", not: true}]
	eff: [{fact: "drive_met", tag: "drive.safety"}]
	does: {action: "action.step", pick: "pickers.flee", finished: "pickers.flee_finished"}
}
```

#### C. A language of our own

```
// content/lib/body.rules
rule damage(parts: [entity], amount: int) {
  for part in parts {
    let lost = min(part.integrity, amount)
    if lost > 0 {
      part.integrity -= lost
      emit part_damaged(part: part, body: part.part_of, amount: lost)
    }
  }
}

// content/data/injuries.rules
use lib.body.damage
on fell as target when cells >= 2 {
  damage(target.parts(slot: "legs"), cells - 1)
}

// content/data/rest.rules
use lib.body.heal
use lib.drives.satisfy
on land action.rest {
  let bed = nearest(self.position, affordance.rest, within: 2, move: move.walk)
  if bed == none { reject text.explore.no_rest }
  (self.member_of ?? self).rest_place = bed.position
  heal(self.parts, 1)
  satisfy(self, drive.rest, 100)
}

// content/lib/pickers.rules
picker flee(me) -> dir? {
  let foes = me.beliefs(claim.at).where(hostile(me, it.subject))
  if foes.empty { return none }
  let gap = fn(cell) => foes.map(distance(cell, it.cell)).min
  let best = dirs.where(step_to(me.position, it, move.walk) != none and at(it).empty)
                 .max_by(gap(step_to(me.position, it, move.walk).to))
  if best == none or gap(best) <= gap(me.position) { delegate(me, controller.hunt); return none }
  return best
}
```

It reads best of the three, with typed fields (`part.integrity`) checked at load. But every line of its toolchain is ours to write and keep.

### 7.4 The recommendation

**Starlark for behavior, CUE for declarations and parameters.** Decided by the owner ([C2-06](C2-06-rule-language.md)).

- **The line between them:**
  - CUE declares what exists: the schema, templates, records, numbers, text, the action space, the triggers' `on` and `role`, and which rule each one runs.
  - Starlark says what happens: every effect, condition, picker, scripted controller and formula with more than one step.
- **One-line formulas.** A formula that is one expression (a wind-up, a move cost, a score) may stay an Expr string in CUE, so the hot paths keep Expr's speed. The registry checks it against the same vocabulary. If C2-14's measurements show Starlark is fast enough on the hot paths, the formulas move too, and Expr goes.
- **Files and modules:**
  - `content/lib/<topic>.star` for the library (`body`, `move`, `things`, `drives`, `know`, `status`, `pickers`, `controllers`);
  - `content/data/rules/<topic>.star` for the setting (`injuries`, `recruits`, `clay`, `grafts`, `party`);
  - one module per topic, imported with `load`.
  - Each content set's `rules/` sits beside its CUE, and the registry compiles both on load and on hot reload.
- **Testable:** a `content/test` rule module is played by the same tests as today, and the library's rules get table tests in `internal/engine/rules` on a minimal content set.
- **Not OCaml.** A compiler written in OCaml (option D) is not recommended. It would add a second toolchain to every machine and to CI for a speed the profile doesn't need, and it would cost all that a language of our own costs. 7.2 has the detail.
- **Rule 8's sentence for the new dependency:** Starlark gives deterministic, sandboxed, always-terminating scripts with modules and load-time name resolution, which CUE plus Expr cannot express and which would take months to build ourselves.

---

## 8. The cost model

### 8.1 Where the time goes on one step

A step is: take the timeline's next entry; either land a pending action (resolve its effects) or decide for the ready agents (percept, legal set, controller), then run the triggers on the events it caused, then the cadence rules if a boundary passed.

**What today's step spends its time on.** This is a CPU profile of `BenchmarkStep`, 20 steps of each case on the production content. It counts only the measured steps, not the setup or warm-up, and four-fifths of that time is the combat case. The shares overlap, because a profile counts a call in every caller above it:

- **Deciding when bodies are next ready: 41%.** `timeline.decisionTick` calls `actions.usableChannels`, which enumerates candidate actions (`actions.candidates`, `findBodyTargets`) just to learn which channels could act. It does this every time a tick is worked out.
- **Per-step systems: 56%.** Most of it is far agents (`agents.runFar`, 36%) and goal choice (`agents.think`).
- **Generating chunks on first read: 23%.** `Map.At` loads chunks lazily inside the step, so a far agent travelling into a new chunk pays for its noise and carving there.
- **Sorting entities by UID: 18%.** `sim.SortByUID` is called on every query whose order matters.
- **Sensing: 19%.** `agents.sense` and `senseGround`.

Allocation is heavy too: the baseline records about 0.7 million allocations per explore step and 1.8 million per combat step.

In the new design:

- **The timeline:** a heap pop, O(log of entries).
- **A landing:** one compiled rule call, a few verbs (each a column write) and a few events.
- **A decision:** a percept, a legal set and a controller.
  - The legal set is computed once per agent and cached until an event touches it (8.6). Today it is enumerated again for every decision tick, which is the 41% above.
  - Each candidate's environment is a struct of indices into columns, and formulas compile to read columns by index. Today the environment is rebuilt with `map[string]` fields for every candidate (`content/env.go:29-51`).
- **Order:** the store keeps rows in UID order, so queries come out sorted and the sorting share goes away.
- **Chunks:** `Space.Prepare` loads them, on workers, before the step reads them.
- **Triggers:** today `runTriggers` (`effects/triggers.go:94`) looks up the triggers of every entity an event names. In the new design they are indexed by event kind at load, so an event with no triggers costs nothing.

### 8.2 What is compiled at load

- Every content ID, field name, tag, relation, event kind, stream name and controller name becomes a dense integer. Nothing on a hot path looks a name up by string.
- Expr formulas become Expr bytecode, as today, against one typed environment whose field accesses are resolved to column indices.
- Starlark modules are compiled to Starlark bytecode and frozen. Each rule's verb calls are checked for arity and literal kinds.
- Tag sets become bit sets: 64 tags per word, and content has fewer than 256 tags.
- The action space is laid out as a table of slots.
- Templates become a spawn plan: column defaults, relations to make, and triggers by event kind.

### 8.3 The data layout

This assumes C2-07 picks the column store:

- **Entities:** one dense row per entity, with a UID→row map used only at the boundary (commands, saves, events), and rows recycled through a free list.
- **Fields:** one column per declared field: a `[]float64`, `[]int64`, `[]uint32` for IDs, or a `[]uint64` bit set for tags. A presence bit set per field says which rows have it.
- **Counter maps:** a sorted small vector per row, since entities carry a few kinds of item.
- **Relations:** a `[]Row` forward column, plus a reverse index (a sorted slice per target) kept by the store.
- **Positions:** in `space`, as a row→cell column and a cell→rows index per chunk.

### 8.4 What runs in parallel

- **Percepts:** pure once `Space.Prepare` has loaded the chunks the batch can see. If C2-05 picks "together", all agents ready on one tick observe and decide on a worker pool, and their actions are started in UID order by the one writer.
- **Far agents:** decisions are already planned on other goroutines from snapshots (`agents/lod.go`). That stays, and moves into `detail`.
- **Generation:** chunks generate in parallel and are applied in chunk-key order, as `worldgen.verify` already does with workers.
- **Runs:** `RunMany` and the harness run whole sessions side by side.
- **The one writer:** every verb, `Start`, `Land`, triggers, spawning, and the chunk loads `Prepare` does.

### 8.5 Level of detail

Unchanged in substance, owned by `detail`:

- near agents (within content's radius in chunks of a focus) decide through the timeline cell by cell;
- far agents are parked, decide every `far_ticks` at goal level, travel the chunk graph and never call sight or cell paths;
- promotion and demotion happen as the focus moves.

The new piece is that "focus" is content's (the human-controlled agents today), not `anatomy.ControlledParty`.

### 8.6 Caches and what invalidates them

- **Sight:** `Visible(cell, profile)` is cached per (cell, profile).
  - Each entry is stamped with the edit versions of the chunks its radius touches; a chunk's version rises on every edit in it.
  - Today one edit anywhere clears the whole cache (`hexmap/map.go:31` and `Set`). In the new design an edit clears only what it could change.
  - Sight between two entities (`Sees`) stays uncached: it is a single line.
- **Reachability for the plan view:** cached per (focus cell, move profile, steps), and dropped on any edit within the range or on a change to the memory of cells.
- **Paths:** not cached. They are bounded by budgets and the targets move. The far agents' chunk routes are cached per epoch, as today.
- **The chunk graph:** rebuilt per epoch, and patched per edited chunk.
- **Legal sets:** cached per agent until a `changed`, `moved`, action or tag event names the agent or an entity within its range. This one is new, and is where combat steps should win most.

### 8.7 Where interpreting could dominate, and the fallback

The risk is formulas called many times per step:

- the legal set's `requires` and wind-up per candidate;
- move costs per path node;
- the score chooser per intent.

These stay Expr, compiled against the new environment, unless C2-14 measures Starlark as close enough. Damage, triggers and pickers run a few times per step, so their interpretation cost is small next to the rest.

If a rule still dominates a profile:

1. Make the inner loop an engine query: for example `nearest` instead of a loop over `within`.
2. Memoize pure formulas by their inputs: a move cost depends on terrain and speed, a few dozen pairs.
3. Last, a build-time translator from the compiled rule set to Go for release builds, behind a build tag, checked against the interpreter by the replay goldens.

### 8.8 Estimates for the C2-03 benchmarks

The baseline is C2-03's: medians of six runs, recorded in its Notes. The machine was an Intel Xeon at 2.30GHz with 4 threads, on the embedded production content. Each estimate is for the end of C2, on the same machine. The reasoning uses the profile in 8.1 and a profile of the benchmarks' setup, in which generation took about 63% of the CPU and noise alone about 35%. The estimates are still judgments, not measurements.

| Benchmark | Baseline (median) | Estimate after C2 | Reasoning |
| --- | --- | --- | --- |
| `BenchmarkStep/explore` | 74 ms a step | 50 to 75 ms | Far agents and chunks generated inside the step dominate. Generation is unchanged, but `Prepare` moves it to workers ahead of the reads. Sorting goes away, and cached legal sets remove most of the decision-tick work. Interpreting `step` in Starlark costs microseconds. |
| `BenchmarkStep/combat` | 181 ms a step | 100 to 190 ms | The decision-tick enumeration (41% of the profile) is what cached legal sets remove. The risk is `damage` and the alert moving to Starlark, which run on every landing. If the task that moves them, C2-19, lands above 10% slower, the plan in 8.7 applies there. |
| `BenchmarkNewGame` | 9.2 s | 9.0 to 9.7 s | Generation (noise, carving, the chunk graph, the guarantees) and populating are most of it, and they don't change. Compiling Starlark modules adds tens of milliseconds. Spawning into columns allocates less than Ark's archetype moves, but generation allocates most of the 5.5 GB. |
| `BenchmarkExplore` | 14.4 s for 24 steps | 13.5 to 14.5 s | New chunks dominate, and generation is unchanged. Per-chunk invalidation of the sight cache helps a little. |
| `BenchmarkHarnessGame` | 22.9 s for 20 steps, with `game.New` | 20 to 23 s | `game.New` is about 9 of those seconds; the steps are a mix of the two step cases. |
| `BenchmarkHarnessRun` | 47.7 s for four games | 38 to 48 s | Four games on four threads take 2.1 times one game, not 1 times, because they allocate about 31 GB between them and contend for memory. The column store and dense indices allocate less, so scaling should improve; generation's allocations stay. |

A task that lands more than 10% slower and isn't covered above names the task in this table's plan that wins it back.

---

## 9. The move table

Every package in `internal/core` today, and every file where a package splits. "lib" means `content/lib`, "setting" means `content/data` with a matching piece in `content/test`. The renames go in each task's `renames:` list.

| Today | New home | Renames | Task |
| --- | --- | --- | --- |
| `internal/core/api` (plain types: `UID`, `Cell`, `Hex`, `Dir`, `ContentID`, `Text`, `Fact`, `Params`) | `internal/engine/kernel`, with aliases left in `api` | none: aliased | C2-08 |
| `internal/core/api` (commands, events, views, the codec) | stays: this game's shell | none: each event is decoded from its engine event by kind | C2-22 |
| `internal/core/sim/world.go`, `names.go` | `internal/engine/kernel` | `sim.World=kernel.World`, `NewWorld=NewWorld` | C2-08 |
| `internal/core/sim/bus.go` | `internal/engine/kernel` | `sim.Bus=kernel.Bus`, `Publish=Emit` | C2-08 |
| `internal/core/sim/commands.go`, `views.go` | `internal/engine/session` | `sim.Handle=session.Handle` | C2-22 |
| `internal/core/sim/scheduler.go`, `order.go` | `internal/engine/timeline` (cadences) | `sim.PerEntry=timeline.EachStep`, `PerPhase` and `PerDay` become content cadences | C2-12 |
| `internal/core/sim/spawn.go` | `internal/engine/store` | `World.Spawn=Store.Spawn`, `Spawner=SpawnHook` (gone once fields are declared) | C2-13 |
| `internal/core/rng` | `internal/engine/kernel` | `rng.Streams=kernel.Streams`, `rng.Generator=kernel.Stream` | C2-08 |
| `internal/core/comp/comp.go` (`Identity`) | `internal/engine/store` | `comp.Identity=store` UID and template | C2-13 |
| `internal/core/comp/comp.go` (`Pos`, `Trail`) | `internal/engine/space`; `Trail` to a lib field | `comp.Pos=space` position | C2-10, C2-18 |
| `internal/core/comp/comp.go` (`Busy`, `Actor`, `Parked`, `Delegate`, `Pending`, `Landing`) | `internal/engine/timeline`, `internal/engine/control` | `comp.Pending=timeline.Pending`, `comp.Landing=rules.Landing`, `comp.Actor=control.Agent` | C2-12, C2-21 |
| `internal/core/comp/comp.go` (`Seen`, `Knowledge`) | `internal/engine/observe` | `comp.Seen=observe.Memory` | C2-16 |
| `internal/core/comp/comp.go` (`Body`, `Part`, `PartOf`, `Grant`, `Protected`, `Dead`, `Downed`, `Graft`, `Reattached`, `Statuses`, `Allegiance`, `Appearance`, `Triggers`) | declared fields and relations; `Triggers` compiled into templates | none in Go: content field names | C2-13, C2-19 |
| `internal/core/comp/comp.go` (`Party`, `Calm`, `MemberOf`, `Controlled`, `RestPlace`) | declared fields on a group template | none in Go | C2-18 |
| `internal/core/comp/drives.go`, `inventory.go`, `languages.go` | declared fields | none in Go | C2-20 |
| `internal/core/comp/mind.go` (`Mind`, `Plan`, `Claims`) | `internal/engine/control` | `comp.Mind=control.Memory` | C2-21 |
| `internal/core/comp/mind.go` (`Far`, `FarHop`) | `internal/engine/detail` | `comp.Far=detail.Far` | C2-21 |
| `internal/core/clock` | `internal/engine/timeline` | `clock.Clock=timeline.Calendar` | C2-12 |
| `internal/core/timeline/timeline.go`, `pending.go`, `save.go`, `install.go` | `internal/engine/timeline` | `timeline.Schedule=Start`, `Resolver=Lander` | C2-12 |
| `internal/core/timeline/controllers.go` | `internal/engine/control` | `timeline.RegisterController=control.Register`, `DelegateTo=Delegate` | C2-21 |
| `internal/core/anatomy/query.go`, `install.go` | lib (`body.star`); channels from the declared relation | `anatomy.Parts` becomes the `sources_of(e, "part_of")` query | C2-19 |
| `internal/core/anatomy/party.go` | setting (`party.star`) | none in Go | C2-18 |
| `internal/core/anatomy/hostility.go` | setting (a hostility formula) | none in Go | C2-19 |
| `internal/core/hexmap` (all files) | `internal/engine/space` | `hexmap.Map=space.Space`, `StepRules=MoveProfile`, `Map.Set=Space.Edit` | C2-09 |
| `internal/core/knowledge` | `internal/engine/observe` | `knowledge.Learn=Observe.Learn` | C2-16 |
| `internal/core/inventory/inventory.go` | lib (`things.star`) | none in Go | C2-20 |
| `internal/core/inventory/source.go` | lib (`things.star`), refill on the phase cadence | none in Go | C2-20 |
| `internal/core/effects/effects.go`, `env.go`, `ids.go`, `selectors.go` | `internal/engine/rules` | `effects.Primitive=rules.Verb`, `effects.Context=rules.Call` | C2-15 |
| `internal/core/effects/timing.go` | `internal/engine/rules` verbs (`occupy`, `extend`, `release`, `cancel_actions`) | `lock=occupy(locked)`, `delay=extend`, `ready=release`, `interrupt=cancel_actions` | C2-15 |
| `internal/core/effects/triggers.go` | `internal/engine/rules` | `runTriggers=Rules.Handle` | C2-15 |
| `internal/core/actions/actions.go`, `choices.go`, `options.go`, `install.go` | `internal/engine/rules` | `actions.Intent=rules.Action`, `Startable=Legal`, `Validate=Check` | C2-17 |
| `internal/core/actions/things.go` | lib (`things.star`) | none in Go | C2-20 |
| `internal/core/worldgen` (all files) | `internal/engine/gen` | `worldgen.Source=gen.Source`, `worldgen.Graph=space.ChunkGraph` | C2-11, C2-10 |
| `internal/core/explore/explore.go`, `generate.go`, `world_source.go`, `source.go`, `populate.go` | `internal/engine/gen` and `session` (building and populating) | `explore.WorldSource=gen.World` | C2-11 |
| `internal/core/explore/export.go`, `pocket.go`, `unload.go` | `internal/engine/space` (`Regenerate`, `Unload`); the pocket rule to setting | none | C2-11 |
| `internal/core/explore/install.go` (`step`), `moves.go` | lib (`move.star`) | none in Go | C2-18 |
| `internal/core/explore/follow.go` | lib (`controllers.star`) | none in Go | C2-18 |
| `internal/core/explore/control.go`, `rest.go`, `wake.go` | setting (`party.star`) | none in Go | C2-18 |
| `internal/core/explore/project.go` | `internal/engine/session` (plan view) | `explore.buildMap=session.planView` | C2-22 |
| `internal/core/combat/effects.go`, `death.go`, `graft.go` | lib (`body.star`, `status.star`) and setting (`clay.star`, `grafts.star`) | none in Go | C2-19 |
| `internal/core/combat/alert.go` | setting (`party.star`) | none in Go | C2-19 |
| `internal/core/combat/controller.go` (hunt, score chooser) | lib (`controllers.star`); the chooser to `internal/engine/control` | `combat.ScoreChooser=control.ArgMax` | C2-21 |
| `internal/core/combat/still.go` | lib (`controllers.star`) | none in Go | C2-21 |
| `internal/core/combat/view.go` | `internal/core/game` (the bodies view) | none | C2-22 |
| `internal/core/combat/install.go`, `state.go` | removed | none | C2-19 |
| `internal/core/agents/mind.go`, `plan.go`, `goap.go`, `htn.go`, `state.go`, `choose.go` | `internal/engine/control` (planner) | `agents.MindController=control.Planner` | C2-21 |
| `internal/core/agents/lod.go` | `internal/engine/detail` | `agents.runFar=detail.Run` | C2-21 |
| `internal/core/agents/sense.go`, `ground.go` | `internal/engine/observe` and lib observation rules | `agents.sense=observe.Percept` plus a rule | C2-16 |
| `internal/core/agents/movement.go` | `internal/engine/control` (pickers `go_to`, `wander`, `seek_ground`) | none | C2-21 |
| `internal/core/agents/fight.go`, `things.go`, `corpse.go` | lib (`pickers.star`) | none in Go | C2-20 |
| `internal/core/agents/drives.go`, `landmarks.go`, `tell.go` | lib (`drives.star`, `things.star`, `know.star`) | none in Go | C2-20 |
| `internal/core/agents/recruits.go` | setting (`recruits.star`) | none in Go | C2-20 |
| `internal/core/game/game.go`, `install.go`, `log.go`, `save.go`, `inspect.go` | `internal/engine/session`; `game` keeps a thin wrapper | `game.Game` stays; `inspect.go` reads through session | C2-22 |
| `internal/core/game/labels.go`, `wipe.go` | `internal/core/game` (the shell) and setting | none | C2-22 |
| `internal/core/game/gametest` | stays | none | none |
| `internal/core/save` | `internal/engine/session` | `save.Snapshot=session.Snapshot` | C2-22 |
| `internal/content` (loader, compile, schema types) | `internal/engine/registry`, with `content.Registry` left as a facade | `content.Registry` stays; its internals move | C2-08 |

---

## 10. Rules moving to content

Owner decision, 2026-11-27: they move in the same pass as their package. The production content keeps today's values exactly; the test content gets values of its own. "Declaration" is a CUE value, "library" a `content/lib` rule, "setting" a rule or value in the content sets.

| Where | Rule or primitive | Becomes | Task |
| --- | --- | --- | --- |
| `combat/install.go:44` | `damage` | library | C2-19 |
| `combat/install.go:45` | `heal` | library | C2-19 |
| `combat/install.go:46` | `sever` | library | C2-19 |
| `combat/install.go:48` | `add_status` | library, on the `tag_for` verb | C2-19 |
| `combat/install.go:53` | `attach_part` | library | C2-19 |
| `combat/install.go:59` | `raise_max_integrity` | setting | C2-19 |
| `combat/install.go:61` | `reveal` | library | C2-19 |
| `combat/install.go:69` | `consume` | library | C2-20 |
| `combat/install.go:74` | `act_alone` | setting | C2-19 |
| `combat/install.go:75` | `remove_corpse` | setting | C2-19 |
| `combat/install.go:77` | `spawn_from_part` | setting | C2-19 |
| `combat/death.go:38` | the death rule | setting | C2-19 |
| `combat/death.go:109` | the corpse's look | setting (already a declaration; the write moves) | C2-19 |
| `combat/alert.go:87` | the alert | setting | C2-19 |
| `combat/effects.go:216` | statuses expiring | engine (`tag_for`); the rule is gone | C2-19 |
| `combat/controller.go:27` | `huntPathNodes = 200` | declaration on the hunt controller | C2-21 |
| `combat/controller.go:105` | the hunt controller | library | C2-21 |
| `combat/still.go:16` | the still controller | library | C2-21 |
| `anatomy/query.go:24` | what a functioning part is | setting formula | C2-19 |
| `anatomy/hostility.go:15` | hostility by faction lists | setting formula | C2-19 |
| `anatomy/install.go:16-20` | channel tags `body`, `part`, `grant:` | declarations | C2-12 |
| `anatomy/install.go:35` | speed from grants | setting formula (already `timeline.speed`; the Go glue goes) | C2-12 |
| `anatomy/party.go:61` | party order and leader | setting | C2-18 |
| `comp/comp.go:150` | grant kinds | declaration (a vocabulary) | C2-13 |
| `explore/install.go:40` | `step` | library | C2-18 |
| `explore/install.go:232` | step cost | library | C2-18 |
| `explore/rest.go:20` | `set_rest_place` | setting | C2-18 |
| `explore/wake.go:28` | waking after a wipe | setting | C2-18 |
| `explore/control.go:106` | party control on alert | setting | C2-18 |
| `explore/follow.go:18` | `followPathNodes = 200` | declaration | C2-18 |
| `explore/follow.go:27` | the follow controller | library | C2-18 |
| `explore/explore.go:295` | `searchRadius = 8` | declaration | C2-18 |
| `explore/export.go:354` | export `reach` | declaration | C2-11 |
| `explore/pocket.go` | the party's pocket on export | setting (`keep_tag` for `regenerate`) | C2-11 |
| `clock/clock.go` | the export schedule | setting, on the day cadence | C2-12 |
| `actions/things.go:31-32` | `take`, `put` | library | C2-20 |
| `actions/actions.go:21` | step rules from the party's config | declaration (a move profile) | C2-09 |
| `effects/selectors.go:227` | party sight for every viewer | declaration (a sight profile per selector) | C2-10 |
| `agents/tell.go:18`, `:78` | `tell`, and the language-level rule | library, with a formula | C2-20 |
| `agents/recruits.go:36-57` | `hire`, `pay`, `quit`, `rob`, `unprompted` | setting | C2-20 |
| `agents/recruits.go:319` | quitting and robbing each step | setting, on the step cadence | C2-20 |
| `agents/drives.go:56` | `satisfy` | library | C2-20 |
| `agents/drives.go:103` | drives rising each phase | library | C2-20 |
| `agents/landmarks.go:27` | `afford` | library | C2-20 |
| `agents/choose.go:58-106` | goal choice | engine argmax, with each goal's score a content formula (already) | C2-21 |
| `agents/fight.go:105` | the flee picker | library | C2-20 |
| `agents/fight.go:90` | the engage picker | library | C2-20 |
| `agents/fight.go:24` | `FightController = "hunt"` | declaration (the controller engage delegates to) | C2-20 |
| `agents/things.go:32-38` | pickers `take`, `put`, `consume` | library | C2-20 |
| `agents/corpse.go:19` | the corpse picker | library | C2-20 |
| `agents/sense.go:103-118` | what an agent records on seeing | library observation rule | C2-16 |
| `agents/movement.go:20`, `:23` | `walkNodes = 200`, `heldCellCost = 4` | declarations | C2-21 |
| `agents/lod.go:27`, `:29` | `farRouteNodes = 2000`, `placeReach` | declarations | C2-21 |
| `inventory/source.go:39` | refilling | library, on the phase cadence | C2-20 |
| `knowledge/knowledge.go:68` | the controlled party never forgets | declaration (an exemption tag) | C2-16 |
| `worldgen/settlement.go:36` | `layAttempts = 20` | declaration (stage parameter) | C2-11 |
| `worldgen/landmark.go:15` | `landmarkTries = 256` | declaration (stage parameter) | C2-11 |
| `worldgen/verify.go:24` | `maxRepairRounds = 256` | declaration (stage parameter) | C2-11 |
| `worldgen/join.go:194` | the tunnel weight floor `0.1` | declaration (stage parameter) | C2-11 |
| `game/log.go:11` | `LogLines = 200` | declaration | C2-22 |
| `game/wipe.go:13` | the wake command and the wipe view | setting, with the shell's view | C2-22 |

**Content IDs that C2-01 listed as named in Go:** the engine's message text IDs, such as `text.combat.part_damaged` and `text.explore.move.too_high`. They are named by code that moves to content, so each becomes a text ID named by the rule that uses it. The few the engine keeps (`text.timeline.*`, `text.actions.option`, `text.actions.dir.*`, `text.game.*`) become config keys in content, such as `engine_text: rejected_not_current: "text.timeline.not_current"`, so the engine names none. Each moves with the package that names it, in that package's task. The `contenttest` helpers' IDs (`template.creature.moving_clay`, `action.step` and the rest) stay: they are test helpers reading test content.

---

## 11. The breakdown

Each task is one boundary, in an order that keeps the build green, every C2-03 game-level test passing unchanged, and every golden unchanged. Every task has `kind: debt` and `status: proposed`, uses `gopls rename` with a `renames:` list in its front matter, and carries the four acceptance criteria the brief requires.

| ID | Title | Depends on |
| --- | --- | --- |
| [C2-05](C2-05-simultaneity.md) | Question: when several agents are ready on one tick, does each see the ones before it? | C2-04 |
| [C2-06](C2-06-rule-language.md) | Question: which language is behavior written in? | C2-04 |
| [C2-07](C2-07-entity-store.md) | Question: how does the store hold content-declared state? | C2-04 |
| [C2-08](C2-08-kernel-and-registry.md) | The kernel and the registry | C2-03, C2-04 |
| [C2-09](C2-09-space-owns-the-cells.md) | Space owns the cells | C2-08 |
| [C2-10](C2-10-space-owns-positions-and-sight.md) | Space owns positions, sight and the chunk graph | C2-09 |
| [C2-11](C2-11-generation-pipeline.md) | Generation as a pure pipeline | C2-10 |
| [C2-12](C2-12-timeline-owns-time.md) | The timeline owns time | C2-08 |
| [C2-13](C2-13-declared-state.md) | Content declares the state, and the store holds it | C2-07, C2-12 |
| [C2-14](C2-14-rule-language-runtime.md) | Add the rule language and port the sample rules | C2-06, C2-13 |
| [C2-15](C2-15-engine-verbs.md) | Engine verbs replace effect primitives | C2-14 |
| [C2-16](C2-16-observe.md) | Observe owns beliefs and percepts | C2-10, C2-15 |
| [C2-17](C2-17-rules-legal-sets.md) | Rules: the legal set, the mask and resolving actions | C2-15, C2-16 |
| [C2-18](C2-18-library-movement.md) | Content library: movement and the party | C2-17 |
| [C2-19](C2-19-library-bodies.md) | Content library: bodies, statuses and death | C2-17 |
| [C2-20](C2-20-library-minds-and-things.md) | Content library: drives, things, telling and recruits | C2-17 |
| [C2-21](C2-21-control-and-detail.md) | Control and detail | C2-05, C2-18, C2-19, C2-20 |
| [C2-22](C2-22-session-and-env.md) | The session, measurement and the learning interface | C2-11, C2-21 |
| [C2-23](C2-23-reuse-check.md) | Prove the reuse boundary with a second game | C2-22 |
| [C2-24](C2-24-docs.md) | Rewrite the docs to the simulation core | C2-23 |
| [C2-25](C2-25-lock-in.md) | Lock in the simulation core (owner's session) | every C2 task |

Why this order:

- The engine's own data comes first (kernel, space, time) and the state schema next, because every rule that moves needs both.
- The rule language comes before any rule moves.
- The rule moves are split by topic, so each pull request stays reviewable.
- Controllers move last among the components, once their pickers are content.
- The session and the learning interface wrap it all; the reuse check, the docs and the lock-in close C2.

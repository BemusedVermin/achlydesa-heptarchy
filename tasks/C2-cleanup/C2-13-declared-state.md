---
id: C2-13
title: Content declares the state, and the store holds it
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-07-entity-store]]", "[[C2-12-timeline-owns-time]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [comp.Identity=store UID and template, comp.Allegiance=field faction, comp.MemberOf=relation member_of, comp.PartOf=relation part_of, comp.Grant=counter map grants]
---

# C2-13 · Content declares the state, and the store holds it

## Goal

Content declares the state schema (fields, tags, relations, counter maps) on the engine's generic shapes, and `internal/engine/store` holds it in the layout C2-07 chooses. The registry interns every name as a dense index. The generic components (`Identity`, `Allegiance`, `MemberOf`, `PartOf`, `Triggers`, `Appearance`, grants) move first; the rest follow with the rules that write them.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- C2-07's answer. The proposal's parts 3.1, 5.2 (`store`) and 8.2 to 8.3.
- `internal/core/comp` and `internal/core/sim/spawn.go`.

## Deliverables

- `internal/engine/store`, and the schema and interning in `internal/engine/registry`.
- `content/lib/schema.cue`: the library's fields, such as `integrity`, `max_integrity`, `part_of`, `member_of`, `faction`, `glyph` and `grants`. `content/data` and `content/test` import it.
- `comp.Identity`, `Appearance`, `Allegiance`, `MemberOf`, `PartOf`, `Grant` and `Triggers` replaced by declared fields and relations, which their readers read from the store.
- Saves write the store, and the save version is bumped.

## Spec

- The store API in the proposal's part 5.2 (firm).
- Queries return UIDs in UID order.
- Hot reload re-interns live state by name (the proposal's part 6, choice 9).
- Components whose writers are rules (`Part`, `Statuses`, `Dead` and the rest) stay Go structs until their rules move, in C2-18 to C2-20. Each of those tasks declares its fields.

## Acceptance criteria

- [x] `content/lib/schema.cue` exists, both content sets import it, and `go tool task content` passes.
- [x] No field, tag or relation is looked up by name during a step: a CPU profile of `BenchmarkStep` shows no call to the registry's name lookups.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [x] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Moving rules: C2-14 onward.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**What moved.** `internal/engine/store` (new) holds every entity's UID and template, and the fields, tags and relations content declares, as the owner chose in C2-07: one dense column per declared field, rows recycled through a free list, a UID-to-row index, tags as bit sets with an end tick, and relations kept both ways (a sorted source list per target). `internal/engine/registry/schema.go` compiles `schema:` from content: it interns every field, tag, relation, template and ID-like name as a dense index (0 means none) and builds each template's spawn plan. `content/lib/schema.cue` (package `lib`) declares the library's part, and `content/data/schema.cue` and `content/test/schema.cue` take it. `comp.Identity`, `Appearance`, `Allegiance`, `MemberOf`, `PartOf`, `Triggers`, `Grant` and `Part.Grants` are gone:

- Identity: the store's UID and template. `gameworld` links each UID to an Ark entity both ways (`byUID`, and a slice indexed by the Ark entity's ID), because the components rules still write stay in Ark until C2-18 to C2-20. `UIDOf`, `TemplateOf`, `ByUID` keep their signatures, so their 80-odd callers didn't change.
- Appearance: the string fields `glyph`, `color`, `sprite`, read through `World.Appearance` and written by `SetAppearance` (the corpse's look).
- Allegiance: the ID field `faction` (`World.Faction`, `SetFaction`).
- MemberOf, PartOf: the relations `member_of` and `part_of` (`World.Target`, `Sources`, `Relate`, `Unrelate`). `anatomy.Join` now returns an error.
- Grant: the counter map `grants`, read by `anatomy.GrantTotals` and the timeline's channel tags.
- Triggers: compiled into the template. An entity carries its template's triggers (`carries` compares `TemplateOf` with the site's owner) and a graft carries its piece's (`ownsTrigger` reads `comp.Graft.Piece`); nothing is stored per entity. `Registry.TemplateTriggerIDs` and `ItemTriggerIDs`, now unused, are gone.

**How a template gives its fields** (the owner should look at this). The C2-03 game-level tests edit `Template.Faction` and `PartTemplate.Grants` in Go after CUE has decoded the bundle, so a field's spawn value can't be computed in CUE. Each declared field instead names `from`, the dotted path in a template record its value is read from (`appearance.glyph`, `faction`), and a counter map read from a list names each entry's `key` and `count` (`grants`: `kind`, `value`; two entries of one kind add up). The registry walks the bundle's JSON for it, so the engine names no member of any record. `schema.templates` lists the collections whose records are templates: `templates`, `parts` and `places`, since parts and landmarks are entities too.

**Deviations from the spec:**

- **A `string` value kind.** The proposal's kinds have no string, but `glyph`, `color` and `sprite` are not content IDs. `KindString` is a plain string column. The list, cell and relation-as-field kinds are not built: nothing declares one yet.
- **`Registry.Template(TemplateID) *Template` is `Schema.Plan(TemplateID) SpawnPlan`**, because `Registry.Template(ContentID)` already returns the record. The interning lookups (`FieldID`, `TagID`, `RelationID`, `TemplateID`, `NameID`) live on `registry.Schema`, with `Registry.FieldID` as the spec names it.
- **The store emits no events** (`spawned`, `despawned`, `tag_expired`, `changed`); `Expire(now)` returns the expired tags instead. C2-13.F1 first gave the store a queue of its own on this branch. The owner then decided C2-13.F1.F1: the events go into the kernel's event queue, which C2-15 builds, so that queue was removed and C2-13.F1 is back to proposed.
- **Extra store calls** beside the firm API: `Int`/`SetInt`, `Flag`/`SetFlag`, `String`/`SetString`, `Counts`, `HasField`, `Clear`, `Template`, `Expire`, `Export`/`Import`, `Rebind`. `Store.New` takes the `*registry.Schema`, and `Spawn` takes UIDs from the `kernel.World`.
- **Rows aren't kept in UID order.** C2-07 chose a free list, so `Query` sorts what it collects. `Sources` is kept sorted as it is written.
- **Hot reload re-interns lazily.** `World.Store()` compares the store's schema with the content's and calls `Rebind` (export by name, import into the new layout) when they differ, so `SwapContent` and tests that set `w.Content` both work. Values the new content no longer declares, or declares with another kind, are dropped. A consequence: an entity spawned before a reload now carries its template's new triggers; before, it kept the trigger IDs it spawned with.
- **`NewIdentified` keeps its signature**; a name the content doesn't declare as a template gives an entity of no template. Every caller in the game passes a part, place or template ID the loader has checked, and the package tests pass names such as `part.test`.
- **A crawling part without `crawls_as` gets a body of the part's own template**, as before, which now also carries that template's `grants` on the body itself. Nothing reads a body's own grants.
- **Order of a part's grant tags.** A channel's grant tags now come in interned-name order (alphabetical), not the order the part lists its grants. Only membership is ever read. `TestChannelsAreTheBodyThenEachPartTagged`'s expectation in `anatomy_test.go` was changed to match.
- **The channel relation** was only `part_of` at first. C2-13.F2, on this branch, lets `timeline.channels` name any declared relation.

**Saves.** The save version is 21, because C2-10, merged first, took 20 for positions. A save holds the store by name (`store`: entities in UID order, each with its template and its values keyed by field, tag and relation name), the Ark components rules still write through ark-serde, and `links` from each UID to its Ark entity (`gameworld.Link`). `game.Load` restores the ECS, then `World.Restore`. An empty counter map is absent, so a save and a load of it give equal bytes.

**Merged with C2-10.** `origin/master` (C2-10: positions in the space) is merged into this branch. Positions now live in `space`, and identity, looks, factions and relations in the store. So where C2-13 had queried `comp.Pos`, the resolved readers use `Space().Placed()` or `World.Position`. Where C2-10 had kept `comp.Allegiance`, `comp.MemberOf` or `comp.PartOf`, they use `World.Faction`, `PartyOf` or `World.Target`. C2-10 regenerated `run.golden` and changed two C2-03 tests for C2-10.F1; this branch changes neither.

**Tests.** No C2-03 game-level test and no golden changed. New: `internal/engine/store/store_test.go` (spawn plans, clamping and kinds, counters, tag expiry, relations both ways, a rapid property that queries come back in UID order with reused rows, export and import, rebind by name) and `internal/engine/registry/state_test.go` (spawn plans from the test content, grants adding up, what the schema rejects). Package tests that built `comp.Identity`, `PartOf` or `MemberOf` by hand now use `NewIdentified`, `Relate` and `Unrelate`; `knowledge_test.go` and `usable_test.go` now set the test content, which declares the relations. The timeline fixture's `part` takes a speed and writes the grant to the store.

**Docs.** `docs/go-technical-design.md` (the seams for parts, triggers and looks, the tree with `store`, `timeline` and `content/lib`, the layer line, the `gameworld`, `store` and `comp` rows, Saves and replays) and `docs/content-guide.md` (`schema.cue`).

**Files outside the Deliverables:** `embed.go` (embeds `content/lib`); `internal/content/registry.go` (aliases for the schema types) and the regenerated `*_go_gen.cue`; `internal/core/gameworld` (the bridge, `Lib`, accessors); and the readers across `actions`, `agents`, `anatomy`, `combat`, `effects`, `explore`, `inventory`, `timeline`, `game/save.go` and `save`, with their package tests.

**Benchmarks.** Same machine (Intel Xeon @ 2.10GHz, 4 threads), with other agents running on it (load average 2.5 to 7). To share the load fairly I built the test binaries of `origin/master` and of this branch and ran them alternately, one count each per round, six rounds, so each figure is the median of six. `BenchmarkExplore` is 24 steps an op; the harness ones are 20 steps a game with `game.New`.

| Benchmark | Runs | Before (median) | After (median) | Change | Allocs before | Allocs after |
| --- | --- | --- | --- | --- | --- | --- |
| `BenchmarkNewGame` | 6/6 | 13837.7 ms | 13175.1 ms | -4.8% | 37.159 M | 36.897 M |
| `BenchmarkStep/explore` | 6/6 | 89.3 ms | 78.0 ms | -12.6% | 0.649 M | 0.613 M |
| `BenchmarkStep/combat` | 6/6 | 265.8 ms | 222.4 ms | -16.3% | 1.483 M | 1.354 M |
| `BenchmarkExplore` | 6/6 | 24469.0 ms | 25472.8 ms | +4.1% | 29.168 M | 28.076 M |
| `BenchmarkHarnessGame` | 6/6 | 37554.9 ms | 37787.1 ms | +0.6% | 68.410 M | 66.813 M |
| `BenchmarkHarnessRun` | 6/6 | 73087.7 ms | 71765.9 ms | -1.8% | 280.036 M | 273.560 M |

Every benchmark allocates less. The load makes single timings swing by up to 2x, so the timing medians are within the noise either way.

**Name lookups.** A CPU profile of `BenchmarkStep` (20 steps of each case) shows no sample in `registry.Schema`'s or `Registry.FieldID`'s lookups: `gameworld.Lib` resolves the library's fields and relations once per content. The name lookups left on a step's path are a template by name when something spawns (a severed part crawling off, a graft) and an interned ID by name in `SetFaction`; neither is a field, tag or relation.

**Follow-ups filed:** C2-13.F1 (the store's events) and C2-13.F2 (any declared relation as the channel relation). The owner triaged both to todo. C2-13.F2 is done on this branch. C2-13.F1 filed C2-13.F1.F1 (where the store's events go). The owner decided it for the kernel queue in C2-15, so C2-13.F1's own queue is removed and C2-13.F1 is back to proposed.

**Regenerated schemas.** `internal/core/comp/comp_go_gen.cue` still held the removed components until the follow-ups' commits ran `go tool task schema`. No content imports them.

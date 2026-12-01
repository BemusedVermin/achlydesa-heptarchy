---
id: C2-11
title: Generation as a pure pipeline
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-10-space-owns-positions-and-sight]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [worldgen.Source=gen.Source, worldgen.Stages=gen.Stages, explore.WorldSource=gen.World, ExportCount=Epoch]
---

# C2-11 · Generation as a pure pipeline

## Goal

`worldgen` becomes `internal/engine/gen`, a pure function of seed, epoch and content that returns chunks and spawns. The parts of `explore` that build, populate and regenerate the world move into `gen`, `space` and the session's setup, and the export's pocket becomes a content rule naming what regenerating keeps.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/worldgen`, and `internal/core/explore/explore.go`, `generate.go`, `world_source.go`, `source.go`, `populate.go`, `export.go`, `pocket.go`, `unload.go`.
- The proposal's part 10: the generation constants that become stage parameters.

## Deliverables

- `internal/engine/gen`: the stages, the source and the guarantees.
- Stage parameters in `content/data` and `content/test`: `lay_attempts` (20), `landmark_tries` (256), `repair_rounds` (256), `weight_floor` (0.1), and the export's `reach` (two chunks), at today's values in production.
- The regeneration entry point the export calls, which C2-12 hangs on the day cadence.

## Spec

- The gen API in the proposal's part 5.2 (firm).
- Spawns are applied in chunk-key order, then by the stage's order, as today.
- `explore` keeps only stepping, following, control and the plan view, which later tasks move.

## Acceptance criteria

- [x] `internal/core/worldgen` is gone, and `gen` imports no package under `internal/core`.
- [x] No constant the proposal's part 10 gives to this task is left in Go.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The plan view: C2-22.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**What moved.**

- `internal/core/worldgen` is `internal/engine/gen` (`git mv`): the stages, the guarantees, decay, settlements, landmarks and populating. It reads `registry` and `kernel` types in place of `content` and `api`, and imports nothing under `internal/core`.
- `explore.WorldSource` is `gen.World` (`NewWorld`), with the drawing of places and pieces, `Terrain`, `Landmark`, `Stamped`, `ErrOverlap` and `ErrOutside`. Its place `Spawn` merged with gen's `Spawn` (same cell and template, no planner).
- The pocket's pure parts are in gen: `Kept` (the fixed layer with the kept chunks), `Pocket` (its plain-data form for saves), `KeepAround` (snapshot the chunks and find the openings) and `Tunnel` (the cells to open when the pocket has no way out). Both only read the space; the caller makes the edits.
- `gen.NewSource(reg, seed, epoch, pocket)` builds a whole world: the `World`, the pocket over it, the geography's stages. With no geography the source is just the fixed layer. `Source.Regenerate(reg, epoch, pocket)` is the same world at another epoch. `Source.Spawns(key)` and `AllSpawns(workers)` were `Populate` and `PopulateAll`; the old config-based constructor is `Compose(Config)`.
- Building, populating, regenerating and unloading are in `internal/core/gameworld/generate.go`, standing in for C2-22's session: `Generate(pocket)`, `Populate()`, `Regenerate()` (the entry point the export calls) and `UnloadFar()`. `game.New` runs `Generate`, then `explore.Start` (the start party only), then `Populate`, which keeps master's spawn order: party, place spawns, landmarks, generated bodies in chunk-key order. `game.Load` calls `Generate` with the saved pocket.
- `explore` keeps stepping, following, control, remembered cells, the plan view and the export schedule (`exports.go`, which C2-12.F1 moves). The schedule's `ExportBegan` handler stays subscribed from `explore.Install`, so its place among the bus's handlers is unchanged; it now calls `World.Regenerate`.
- Renames: `ExportCount` is `Epoch` on `gameworld.World`, `gen.Config`, `gen.Context` and `space.ChunkGraphConfig`. The save keeps its `exports.count` key.

**Constants moved to content** (production and test content both carry today's values, so no golden changed):

- `join` stage param `weight_floor: 0.1`, required and above 0.
- `verify` stage param `repair_rounds: 256`, required, a whole number of at least 1.
- `world.lay_attempts: 20`, required when there are settlements.
- `world.landmark_tries: 256`, required when the world's geography has landmarks.
- `world.pocket_reach: 2` (chunks; was `2 * space.ChunkSize` cells), required with a geography.
- `world.keep_around: "member_of"`: the pocket rule. It names the declared relation whose holders the world is kept around: a placed, live entity with a target for it keeps its near chunks loaded and its pocket on an export. That is exactly master's "party member" (`anatomy.PartyOf`, which was `Alive` plus `Target(member_of)`). Required with a geography or a chunk budget; must be a declared relation. `gameworld.Lib.Keep` resolves it once per content.

**Deviations from the proposal.**

- Part 10 calls `lay_attempts` and `landmark_tries` stage parameters. Settlements and landmarks are laid by the fixed layer, not by a stage, so they are on `world`, not on a stage. A game-level test builds a `SettlementDef` from scratch, which ruled out putting `lay_attempts` on each settlement. `landmark_tries` could move to the geography or each landmark later.
- Part 10 names the pocket rule `keep_tag`. Without the rule language (C2-14), a declared relation is the closest content declaration that keeps master's meaning, and it is the easiest to swap for a rule.
- Part 9 sends `export.go`, `pocket.go` and `unload.go` to `space`. Space already has `Regenerate` and `Unload`. What called them went to `gameworld`, because it reads the store (who is kept), comp's `Seen` and `Actor`, and spawns, none of which space may see.
- The gen API in part 5.2: `NewSource` takes a fourth argument, the pocket. There is no package-level `RegisterStage`: stages stay in a `Stages` registry, and `EngineStages()` returns one with the four engine stages, because a package-level registry written at init is mutable global state. `Source.Fixed() []FixedPlace` is not built, since nothing needs it; `Source.World()` serves the marks, spawns, landmarks, bounds and edge.
- An export now turns the kept chunks into `Pocket` runs and back, as a save and load already did. It costs one to a few dozen chunks per export.
- The settlement stream keeps the name `"worldgen"`, since renaming it would change every layout.
- `explore`'s `export_test.go`, `populate_test.go` and `unload_test.go` now test `gameworld` code through the game. They still pass unchanged apart from imports, so they stay where they are.

**Files outside the Deliverables:** `internal/core/gameworld` (`generate.go`, `store.go`, `world.go`, `doc.go`), `internal/core/explore` (Start, the removed files, `exports.go`, `install.go`, `wake.go`, `doc.go`, `export_test.go`), `internal/core/game/game.go` and `save.go`, `internal/core/agents` (the `Epoch` rename), `internal/engine/registry` (`types.go`, `geography.go`, the regenerated schema, `settlements_test.go`), `internal/engine/space/graph.go` (`Epoch`).

**Tests.** New: `gen/stages_test.go` (the engine stages need `weight_floor` and `repair_rounds`, and check them) and `registry/settlements_test.go` `TestTheWorldsGenerationLimitsAreChecked`. gen's tests load the test content through their own helpers (`gen/content_test.go`), because the engine may not import `contenttest`. No C2-03 game-level test file changed, and the one golden here (`caves_chunk.golden`) moved unchanged.

**Docs.** `docs/go-technical-design.md` (the tree, the layer line, the `gameworld`, `gen` and `explore` rows, far agents and chunks in memory; the `procgen` row and tree line are gone, since its job is done) and `docs/content-guide.md` (`world.cue` and `geography.cue`).

**Benchmarks.** The owner dropped the benchmark criterion from C2 while this task was in progress, so it is removed here. A partial run I had started (master and branch binaries run in turn on a shared, loaded machine) put `BenchmarkNewGame` at 16.9 and 16.0 s on master against 15.5 s on the branch, with equal allocations (36.87 M). Generation's work is unchanged.

**Follow-ups filed:** C2-11.F1 (`AGENTS.md`, `.claude/rules/core.md` and `.golangci.yml` still name `worldgen` and `procgen`).

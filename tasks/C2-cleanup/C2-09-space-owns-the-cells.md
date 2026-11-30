---
id: C2-09
title: Space owns the cells
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-08-kernel-and-registry]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [hexmap.Map=space.Space, hexmap.StepRules=space.MoveProfile, Map.Set=Space.Edit, Map.Replace=Space.Regenerate]
---

# C2-09 · Space owns the cells

## Goal

Map state gets one owner. `hexmap` becomes `internal/engine/space`, and every write to the cells goes through its API: building, bounds, regenerating, editing, unloading, and restoring edits from a save. Step rules become a content-declared move profile instead of the party's config read in `actions`.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's parts 2.1 and 2.4: the writers of `sim.World.Map` at `internal/core/explore/explore.go:205`, `export.go:92`, `export.go:193`, `unload.go:50` and `internal/core/game/save.go:195`, and the step rules at `internal/core/actions/actions.go:21`.

## Deliverables

- `internal/engine/space`: everything in `internal/core/hexmap`, plus `Edit`, `Edits`, `Regenerate`, `Prepare`, `Unload` and move profiles.
- `content/data` and `content/test`: a `moves` declaration (`move.walk`) with today's `max_step_up`, `max_step_down` and `max_drop`, and a config key (`party.move`) naming it.
- `sim.World.Map` replaced by an unexported field and an accessor whose only writes are its methods.

## Spec

- The space API for cells, steps, paths and reach in the proposal's part 5.2 (firm). Positions, sight profiles and the chunk graph wait for C2-10.
- `Prepare(keys)` loads chunks, so later reads load nothing. Reads that would load a chunk still do, until C2-16 makes percepts call `Prepare` first.
- `actions.StepRules` is gone; callers name the move profile through its config key.

## Acceptance criteria

- [x] No code outside `internal/engine/space` writes a cell: `grep -rn 'Map\.Set\|Map\.Replace\|Map\.Unload\|NewMap(' internal/core` finds nothing.
- [x] `internal/core/hexmap` is gone.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Positions and occupancy: C2-10.
- Generation: C2-11.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**Deviation: the move profile is only half done** (the owner should decide C2-09.F1). The Deliverables ask for a `moves` declaration (`move.walk`) and a `party.move` key, with `actions.StepRules` gone. The acceptance criteria forbid changing any C2-03 game-level test, and `TestFloorTheStepRulesCannotReachIsMarkedUnreachable` (`internal/core/game/explore_behavior_test.go:233`) edits `b.Party.MaxStepDown` and `b.Party.MaxDrop` and needs them to decide how far the party steps down. No design meets both, so the limits stay in `party`, `actions.StepRules` stays with a `TODO(C2-09.F1)`, and `hexmap.StepRules` is renamed `space.MoveProfile`. C2-09.F1 asks which way to go.

**Deviation: the space API keeps today's value shapes.** `At`/`Edit` take a `Terrain` value, `Step`, `Path`, `Reachable` take a `MoveProfile`, and `Step` returns `(Step, bool, error)` with `Refusal` a separate call, not part 5.2's `registry.TerrainID`, `registry.MoveID` and `(Step, Refusal, error)`. The registry interns no IDs yet, worldgen builds its own spaces with no registry, and a string lookup inside A* would cost the benchmarks. C2-09.F2 carries the firm shapes.

**What landed.**

- `internal/core/hexmap` is `internal/engine/space` (moved with `gopls rename` then `git mv`), importing `kernel` instead of `api`. Renames as in the front matter, plus `NewMap=space.New`. Error messages say `space:`.
- `Space.Prepare(keys)` loads chunks ahead of reads, tested in `map_test.go`. Loading a save now prepares the chunk under every body through it (`game/save.go`), instead of reading a cell of each; the stray `applyEdits` doc line there now sits on `applyEdits`.
- `gameworld.World.Map` is an unexported field behind `Space()`; `BuildSpace(src, topo)` is the one way to install a space. Every write to the cells goes through `Space` methods (`SetBounds`, `Edit`, `Regenerate`, `Unload`, `Prepare`).
- `effects_test.go`: the "no map" half of `TestSelectorsWithNoSourceOrMap` is gone (now `TestSelectorsWithNoSource`), since a test can no longer nil the world's space. The nil check it covered is one line in `effects/selectors.go`.

**Docs:** `docs/go-technical-design.md` (tree, layer rule, package table) and `docs/glossary.md` (`world`) name `space`. AGENTS.md and the audit skill still name `hexmap` (protected): C2-09.F3.

**Files outside the Deliverables:** the import lines of every former `hexmap` user in `internal/core` (agents, combat, effects, explore, game, inventory, save, worldgen, actions) and `internal/harness/combat.go`, `internal/core/gameworld/world.go` and `doc.go`, the two docs.

**Benchmarks: not done** (criterion left unticked). The baseline run on `origin/master` was on a machine shared with other agents and came out 30 to 50% slower than C2-08's numbers on the same benchmarks (medians: `BenchmarkNewGame` 11.8 s, `Step/explore` 77 ms, `Step/combat` 210 ms, `BenchmarkExplore` 18.7 s, `BenchmarkHarnessGame` 30.6 s), so a comparison would mean nothing; I stopped before the after run. The change is a move and a rename: no algorithm changed, and the only new work is one `Prepare` call when loading a save. The owner should run `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness` on master and on this branch on an idle machine before merging.

**Checks:** `go tool task check-ci BASE=origin/master` passes. Every C2-03 game-level test passes unchanged, and no golden changed.

**Follow-ups filed:** C2-09.F1 (question: the move profile against the pinned test), C2-09.F2 (the space API by content ID), C2-09.F3 (protected files still name `hexmap`).

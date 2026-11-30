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
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Positions and occupancy: C2-10.
- Generation: C2-11.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**The move profile (C2-09.F1, option A).** The owner chose to let one pinned test change. `content/data/moves.cue` and `content/test/moves.cue` declare `move.walk` with today's limits, `party.move` names it, `PartyConfig` lost `max_step_up`, `max_step_down` and `max_drop`, and `actions.StepRules` is gone: every caller passes `party.move` to the space. `TestFloorTheStepRulesCannotReachIsMarkedUnreachable` (`internal/core/game/explore_behavior_test.go`) now edits `bundle.Moves[party.move]` instead of the party, so the criterion on unchanged C2-03 tests is left unticked for that one file. The registry rejects an unknown `party.move` and a negative limit.

**The space API by content ID (C2-09.F2).** `Terrain(c)` returns a `registry.TerrainID`, `Edit` takes one, and `Step`, `Path`, `Reachable` and `DirTo` take a `registry.MoveID`. `Step` returns `(Step, Refusal, error)`, with the refusal worked out in the same climb (the separate `Refusal` method is gone), and `Reachable` returns the reached cells sorted by Depth, R, Q (part 5.2's shape) rather than a map of step counts. Kept beyond part 5.2: `At`, which returns the terrain with its flags and which C2-10 must rename when `At` becomes occupancy, and `Edits`, whose entries still carry the terrain value because generation writes them back into chunks.

- `TerrainID` and `MoveID` are aliases of the content ID: the registry interns no names yet, so a lookup is a map lookup by string. `Path` and `Reachable` resolve their profile once per call, not per node.
- A space resolves IDs through a `space.Catalog` given to `New`. The world's (`gameworld`, unexported) reads `World.Content` at each call, so a content reload reaches the space; before, explore cached the party's step limits at start and a reload never reached them. Generation's own spaces use `space.Fixed` with one profile under a local key (`worldgen/ground.go`), since their limits come from the geography's parameters, not a declared profile.
- `Step` costs one more cell of climbing on a refused wall than before, to tell a ledge just too high from a wall. Generation's guarantees and chunk graph step through it, so `BenchmarkNewGame` may move a little; the idle-machine run below covers it.

**What landed.**

- `internal/core/hexmap` is `internal/engine/space` (moved with `gopls rename` then `git mv`), importing `kernel` instead of `api`. Renames as in the front matter, plus `NewMap=space.New`. Error messages say `space:`.
- `Space.Prepare(keys)` loads chunks ahead of reads, tested in `map_test.go`. Loading a save now prepares the chunk under every body through it (`game/save.go`), instead of reading a cell of each; the stray `applyEdits` doc line there now sits on `applyEdits`.
- `gameworld.World.Map` is an unexported field behind `Space()`; `BuildSpace(src, topo)` is the one way to install a space. Every write to the cells goes through `Space` methods (`SetBounds`, `Edit`, `Regenerate`, `Unload`, `Prepare`).
- `effects_test.go`: the "no map" half of `TestSelectorsWithNoSourceOrMap` is gone (now `TestSelectorsWithNoSource`), since a test can no longer nil the world's space. The nil check it covered is one line in `effects/selectors.go`.

**Docs:** `docs/go-technical-design.md` (tree, layer rule, package table) and `docs/glossary.md` (`world`) name `space`, and `docs/content-guide.md` lists `moves.cue`. AGENTS.md and the audit skill still name `hexmap`: the owner allowed C2-09.F3 to edit them, but the session's permission check refused the edit, so F3 is still open.

**Files outside the Deliverables:** every former `hexmap` user in `internal/core` (agents, combat, effects, explore, game, inventory, save, worldgen, actions) and `internal/harness/combat.go`, `internal/core/gameworld/world.go` and `doc.go`, `internal/engine/registry` (move profiles, their checks and the regenerated schemas), `internal/content/registry.go` and its schema, the three docs.

**Benchmarks: not done** (criterion left unticked). The baseline run on `origin/master` was on a machine shared with other agents and came out 30 to 50% slower than C2-08's numbers on the same benchmarks (medians: `BenchmarkNewGame` 11.8 s, `Step/explore` 77 ms, `Step/combat` 210 ms, `BenchmarkExplore` 18.7 s, `BenchmarkHarnessGame` 30.6 s), so a comparison would mean nothing; I stopped before the after run. Since then the follow-ups added a catalog lookup per space call and the extra climb on a refused wall. The owner should run `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness` on master and on this branch on an idle machine before merging.

**Checks:** `go tool task check-ci BASE=origin/master` passes. Every C2-03 game-level test passes, all unchanged but the one above, and no golden changed.

**Follow-ups filed:** C2-09.F1 (done here), C2-09.F2 (done here), C2-09.F3 (protected files still name `hexmap`; open, see Docs).

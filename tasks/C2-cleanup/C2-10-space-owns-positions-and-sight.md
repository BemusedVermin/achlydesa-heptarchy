---
id: C2-10
title: Space owns positions, sight and the chunk graph
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-09-space-owns-the-cells]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [comp.Pos=space position, worldgen.Graph=space.ChunkGraph, Map.Visible=Space.Visible, Map.Sees=Space.Sees]
---

# C2-10 · Space owns positions, sight and the chunk graph

## Goal

Positions move from `comp.Pos` into `space`, with an occupancy index, so moving an entity has one writer. Sight becomes named sight profiles from content, cached per chunk edit version. The chunk graph stops being an Ark resource two packages share and becomes part of `space`.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's part 2.1: the writers of `comp.Pos` (`explore/install.go:192`, `install.go:149`, `export.go:346`, `wake.go:70`, `agents/lod.go:99`, `:314`, `combat/effects.go:330`, `:553`, `sim/spawn.go:59`); sight at `explore.go:137`, `combat/alert.go:68`, `combat/view.go:37`, `agents/sense.go:67`, `effects/selectors.go:227`; the graph resource at `explore.go:214` and `agents/lod.go:379`.
- The proposal's part 8.6: the caches and what invalidates them.

## Deliverables

- `internal/engine/space`: positions, `At`, `Within`, `Visible` and `Sees` by sight profile, `Route` and the chunk graph, and the per-chunk edit versions behind the sight cache.
- `content/data` and `content/test`: `sights` declarations (`sight.party`, `sight.combat`, `sight.agents`, `sight.selectors`) with today's radius and depth values, and config keys naming which each use reads. `sight.selectors` keeps today's mix: the party's radius and depth for every viewer (`effects/selectors.go:227`).
- `comp.Pos` removed. `game.PositionOf` keeps its signature, reading through `space`.

## Spec

- The space API for positions, sight and routes in the proposal's part 5.2 (firm).
- `At` and `Within` return UIDs in UID order, as today's queries are sorted.
- `Trail` stays a component until C2-18.

## Acceptance criteria

- [x] `comp.Pos` and the `worldgen.Graph` resource are gone, and nothing outside `space` changes a position.
- [x] A test in `space` shows that an edit drops only the sight entries whose radius touches its chunk.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Moving the step itself to content: C2-18.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**The first-wander bug, and why two criteria are unticked (C2-10.F1).** On master, `wanderPicker.Pick` read the body's `comp.Pos` through an Ark pointer, then added `comp.Trail`. Adding the component moved the entity to another archetype, so the pointer was left stale. In every run on the test content it read the zero cell, every step was refused, and a body's first wander did nothing. Moving positions into the space made them plain values, which ended the bug, and with it `run.golden` and two C2-03 tests broke.

- C2-10's own commits kept master's behavior: the first wander looked from the zero cell on purpose. With that in place, no C2-03 test file or golden changed, and every test passed. With master patched the same way, 160 production steps matched event for event.
- The owner then triaged C2-10.F1 and asked for it in this same pull request, which lets the two tests and the golden change for F1 alone. F1 removes the workaround, reworks `TestACreatureFightsAHostileItSeesAndFleesItWhenTerrified` and `TestATamedClayTakesThePartItSeversAndOnlyHumansTakeAGraft`, and regenerates `internal/harness/testdata/run.golden`; its Notes say how.
- So, measured on the whole branch, the criteria on unchanged C2-03 tests and goldens no longer hold, and they are unticked. They held up to F1's commits.

**What landed.**

- `internal/engine/space`:
  - Positions and an occupancy index: `Place`, `Remove`, `Position`, `At` (UIDs in UID order), `Within` (an `iter.Seq` in UID order, collected first) and `Placed` (every placed UID in UID order, cached until the set changes). The terrain read that was called `At` is now `TerrainAt`, as C2-09's Notes asked.
  - Sight by profile: `Visible(from, SightID)`, `Sees(from, to, SightID)`, `Sight(id)`, and `Catalog.SightOf`. The cache is still keyed by radius and depth, so profiles with the same numbers share entries, as before. Each entry is stamped with the edit version of every chunk in its reach's box; `Edit` bumps its chunk's version and no longer clears the whole cache. Bounds, `Unload` and `Regenerate` still clear it all. `Unload` keeps doing so because a surviving entry could otherwise answer for a chunk that is no longer loaded, and alert code checks `IsLoaded`.
  - `worldgen.Graph` moved here as `ChunkGraph` (`graph.go`, `git mv`), with `SetChunkGraph`, `ChunkGraph`, `Route(from, to ChunkArea, budget)`, `AreaOf` and `ChunkLinks` on `Space`. `ChunkArea{Key, Area}` with `AnyArea` replaces `Route(key, key)` and `RouteFrom(cell, key)`. `Center` is now `ChunkCenter`, and `chunkNeighbors` is now the exported `ChunkNeighbors`, which worldgen's verify stage uses too.
  - `New(nil, …)` gives a space with positions and no cells; `Reset(src, topo)` replaces the cells and keeps the positions; `HasCells` replaces the old `Space() == nil` checks.
- `gameworld`: the world always holds one space. `BuildSpace` resets it, `Spawn` takes `*api.Cell` and places through the space, `Despawn` removes the position, and `Position`, `Place` and `Unplace` take an entity.
- Content: `sights.cue` in `content/data` and `content/test` declares `sight.party`, `sight.combat`, `sight.agents` and `sight.selectors` with today's radius and depth values. The config keys are `party.sight`, `combat.sight`, `combat.selector_sight` and `agents.sight`. The old `sight_radius` and `sight_depth` fields are gone. Where to put the selectors' key was my call: `combat`, since the body selectors are allies, enemies and witnesses. The registry checks every key, rejects negative values, and keeps the rule that the party's radius is at least 1.
- Saves: `save.Snapshot.Positions` holds them by UID; `CurrentVersion` is 20, so version 19 saves fail cleanly.
- `game.PositionOf` returns `api.Position{At}` (new in `api/space.go`) in place of `comp.Pos`. Its fields are the same, so no caller changed.

**Deviations.**

- `Route` takes `ChunkArea`, which part 5.2 names but does not define. `AreaOf` gives the start area for a cell.
- `SetChunkGraph` always builds a fresh graph; before, a second call reset the old one and kept its bounds and move profile. The summaries depend only on the config, so nothing changes unless content is reloaded between exports.
- Sight profiles hold radius and depth only. Which terrain property blocks sight stays `Opaque`, since content declares no other.

**Files outside the Deliverables:** every former reader or writer of `comp.Pos` (in actions, agents, combat, effects, explore, game, gameworld, inventory and save) and their package tests. Four new test helper files are named `positions_test.go`, plus `agents/positions_internal_test.go`. The other files are `internal/engine/registry` (sight profiles, checks, regenerated schemas), `internal/content/registry.go`, `internal/core/api/space.go`, `internal/core/comp` and its schema, and `combat/golden_test.go`, which now edits the combat sight profile instead of `Combat.SightRadius` (it is a package test, and its golden is unchanged).

**Docs:** `docs/go-technical-design.md` (the tree, the `comp` and `space` rows, and far agents' chunk graph) and `docs/content-guide.md` (`sights.cue`).

**Benchmarks: not ticked.** This machine is shared with other agents (load average 5 to 11 on 4 cores). I could not run the full `-count 6` set: it takes hours. I ran `BenchmarkStep` and `BenchmarkNewGame` three times each, alternating master and this branch. Master here was patched to read the zero cell on a first wander, so both play the same production game. These runs come from before C2-10.F1, so they compare the refactor alone.

| Benchmark | Master (3 runs) | Branch (3 runs) | Median, master to branch |
| --- | --- | --- | --- |
| `NewGame` | 22.7, 18.5, 21.0 s | 15.7, 16.0, 15.9 s | 21.0 to 15.9 s |
| `Step/explore` | 66, 81, 129 ms | 112, 118, 85 ms | 81 to 112 ms |
| `Step/combat` (b.N = 1) | 2.08, 2.40, 1.95 s | 2.26, 2.19, 2.00 s | 2.08 to 2.19 s |

The spread within each column is as large as the gap between them. A CPU profile of `Step/explore` on the branch puts everything positions and occupancy add (map lookups through `Position`, `Within`, `Placed`) at about 2 to 3% of a step. The owner should run `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness` on an idle machine before merging.

**Checks:** `go tool task check-ci BASE=origin/master` passes (format, vet, every affected package's tests, lint, content, index).

**Follow-ups filed:** C2-10.F1 (a first wander looks from the zero cell; the bug fix and the test rework). The owner triaged it, and it is done in this pull request.

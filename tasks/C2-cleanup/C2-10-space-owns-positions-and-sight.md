---
id: C2-10
title: Space owns positions, sight and the chunk graph
status: in-progress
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

- [ ] `comp.Pos` and the `worldgen.Graph` resource are gone, and nothing outside `space` changes a position.
- [ ] A test in `space` shows that an edit drops only the sight entries whose radius touches its chunk.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Moving the step itself to content: C2-18.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

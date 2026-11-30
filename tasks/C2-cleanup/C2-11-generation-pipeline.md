---
id: C2-11
title: Generation as a pure pipeline
status: todo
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

- [ ] `internal/core/worldgen` is gone, and `gen` imports no package under `internal/core`.
- [ ] No constant the proposal's part 10 gives to this task is left in Go.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The plan view: C2-22.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

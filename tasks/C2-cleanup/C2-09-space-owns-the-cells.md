---
id: C2-09
title: Space owns the cells
status: in-progress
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

- [ ] No code outside `internal/engine/space` writes a cell: `grep -rn 'Map\.Set\|Map\.Replace\|Map\.Unload\|NewMap(' internal/core` finds nothing.
- [ ] `internal/core/hexmap` is gone.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Positions and occupancy: C2-10.
- Generation: C2-11.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

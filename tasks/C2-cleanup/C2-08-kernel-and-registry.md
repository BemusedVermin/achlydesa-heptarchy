---
id: C2-08
title: The kernel and the registry
status: in-progress
milestone: C2
kind: debt
depends_on: ["[[C2-03-pin-behavior-and-benchmark]]", "[[C2-04-map-and-propose]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [sim.World=kernel.World, sim.Bus=kernel.Bus, rng.Streams=kernel.Streams, rng.Generator=kernel.Stream]
---

# C2-08 · The kernel and the registry

## Goal

Create `internal/engine` with its two lowest components. `kernel` holds the world handle, UIDs, named streams, the event bus and the shared plain types. `registry` holds the content loader and compiler. The game keeps its paths through aliases and facades, so nothing above them changes.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/sim`, `internal/core/rng`, the plain types in `internal/core/api`, and `internal/content`.
- C1's rename practice (`tasks/C1-cleanup/README.md`): `gopls rename`, and a `renames:` list in front matter.

## Deliverables

- `internal/engine/kernel`: the world handle, bus, streams and plain types, with their tests, moved from `sim` and `rng`.
- `internal/engine/registry`: the loader, compiler and schema types moved from `internal/content`.
- `internal/core/api`: type aliases to the kernel's plain types.
- `internal/content`: `Registry`, `Load` and `LoadFS` as facades over `registry`.
- `internal/engine/imports_test.go`: fails if a package under `internal/engine` imports `internal/core`, `internal/content`, `internal/frontend` or `internal/harness`. `.golangci.yml` is protected, so depguard takes this over in C2-25.

## Spec

- The kernel API in the proposal's part 5.2 (firm), except that `Emit` may stay `Publish` until C2-15 moves events to declared kinds.
- `sim.World` keeps its exported fields for now, through `kernel.World`, so the feature packages change only their imports. Later tasks take each field away as its owner arrives: `Map` in C2-09, `Now` in C2-12.
- The registry interns no names yet: that is C2-13. This task only moves code.

## Acceptance criteria

- [ ] `go list ./internal/engine/...` lists `kernel` and `registry`, and `internal/engine/imports_test.go` passes.
- [ ] `internal/core/sim` and `internal/core/rng` are gone.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Interning names as dense indices: C2-13.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

---
id: C2-22
title: The session, measurement and the learning interface
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-11-generation-pipeline]]", "[[C2-21-control-and-detail]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [save.Snapshot=session.Snapshot, explore.buildMap=session.planView, harness.RandomPolicy=session.RandomController]
---

# C2-22 · The session, measurement and the learning interface

## Goal

`game` and `save` become `internal/engine/session`: one run, its commands, saves, replays, the generic view and the plan view. `internal/core/game` becomes this game's thin shell: it decodes events into `api` structs and builds `api.View` from session queries, naming fields through content config keys. `measure` adds signals and outcomes, and `session.Env` is the learning interface, which the harness's policies use.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's part 5.2 (`session`, `measure`), part 5.4 (the learning interface), and part 6 choices 5 and 6.
- `internal/core/game`, `internal/core/save`, `internal/core/explore/project.go`, `internal/core/combat/view.go` and `internal/harness`.

## Deliverables

- `internal/engine/session` (with `env.go`) and `internal/engine/measure`.
- `internal/core/game` as the shell, keeping `New`, `Apply`, `View`, `Save`, `Load`, `Hash`, `Replay`, `PositionOf` and `PartOfUID` as they are.
- `content/lib/signals.cue`, and a sample reward signal in both content sets.
- `cmd/harness serve`: the step API as JSON lines on stdin and stdout.
- `internal/harness` without its `hexmap` and `rng` imports.

## Spec

- The session and `Env` APIs in the proposal's parts 5.2 and 5.4 (firm).
- `RunMany` returns results in seed order.
- `LogLines` is a declaration, and the wipe view is content plus the shell.

## Acceptance criteria

- [ ] `internal/core` holds only `api`, `game` and `game/gametest`.
- [ ] A test plays a game through `Env` with a random external controller, and gets the same hash as the same seed through `harness.Play`.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- A second game: C2-23.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

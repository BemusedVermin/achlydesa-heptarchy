---
id: C2-18
title: "Content library: movement and the party"
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-17-rules-legal-sets]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [explore.applyStep=lib move step, explore.follower=lib controllers follow, comp.Party=group fields, comp.Trail=field trail, comp.RestPlace=field rest_place]
---

# C2-18 · Content library: movement and the party

## Goal

Stepping, climbing, dropping, falling, the step cost, following, the party's order and control, the rest place and waking after a wipe move from `explore`, `anatomy` and `sim` into content: the library (`content/lib/move`, `controllers`) and the setting (`content/data/rules/party`). What is left of `explore` is the plan view, which C2-22 moves.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's part 10, every row naming C2-18.
- `internal/core/explore/install.go`, `moves.go`, `follow.go`, `control.go`, `rest.go` and `wake.go`; `internal/core/anatomy/party.go`; `internal/core/sim/spawn.go:174-206`.

## Deliverables

- `content/lib/move` (`step`, `cost`), `content/lib/controllers` (`follow`), `content/data/rules/party` (order, leader, control on alert, rest place, waking), and the test content's own copies with its own numbers.
- Declared fields and tags for `Party`, `Calm`, `Trail`, `RestPlace` and `Controlled`; those components removed.
- `followPathNodes` and `searchRadius` as declarations, at today's values in production.

## Spec

- Production content keeps today's values exactly.
- `Moved` and `Fell` keep their fields; `fell` is now emitted by the library's step.

## Acceptance criteria

- [ ] Every row of the proposal's part 10 naming C2-18 is done.
- [ ] `internal/core/anatomy` and `internal/core/explore` hold nothing but the plan view.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The alert itself: C2-19.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

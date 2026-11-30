---
id: C2-21
title: Control and detail
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-05-simultaneity]]", "[[C2-18-library-movement]]", "[[C2-19-library-bodies]]", "[[C2-20-library-minds-and-things]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [timeline.Controller=control.Controller, timeline.RegisterController=control.Register, timeline.DelegateTo=Control.Delegate, agents.MindController=control.Planner, comp.Mind=control.Memory, comp.Far=detail.Far, combat.ScoreChooser=control.ArgMax]
---

# C2-21 · Control and detail

## Goal

Controllers move to `internal/engine/control` and decide from a `Decision`: a percept, the legal set and the controller's memory. The kinds are human, planner (GOAP and HTN), script, random and external. Hunting and keeping still become scripted controllers in content. Level of detail moves to `internal/engine/detail`. Agents ready on one tick decide the way C2-05 chose.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- C2-05's answer. The proposal's part 3.5, part 5.2 (`control`, `detail`) and parts 8.4 to 8.5.
- `internal/core/timeline/controllers.go`; `internal/core/agents/mind.go`, `plan.go`, `goap.go`, `htn.go`, `state.go`, `choose.go`, `movement.go` and `lod.go`; `internal/core/combat/controller.go` and `still.go`.

## Deliverables

- `internal/engine/control` and `internal/engine/detail`.
- `content/lib/controllers`: `hunt` and `still`, with their search budgets as declarations.
- Declarations for `walkNodes`, `heldCellCost`, `farRouteNodes` and `placeReach`, at today's values in production.
- `comp.Actor`, `Delegate`, `Mind`, `Claims` and `Far` become control and detail state.

## Spec

- The control and detail APIs in the proposal's part 5.2 (firm).
- The score chooser becomes `control`'s argmax, with ties broken by the same stream as today.
- If C2-05 chose an option that changes outcomes, this task alone regenerates the goldens it changes, with the reason in Notes. The game-level tests still must not change.

## Acceptance criteria

- [ ] `internal/core/agents` and `internal/core/timeline` are gone, and `internal/core/combat` holds only the bodies view.
- [ ] A controller registered in a test, deciding from `Decision` alone, plays a template's agents.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The external controller's step API: C2-22.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

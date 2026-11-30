---
id: C2-20
title: "Content library: drives, things, telling and recruits"
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-17-rules-legal-sets]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [agents.fleePicker=lib pickers flee, agents.applySatisfy=lib drives satisfy, inventory.Transfer=lib things transfer, comp.Inventory=counter map carried]
---

# C2-20 · Content library: drives, things, telling and recruits

## Goal

Drives rising and being satisfied, affordances, taking, putting and consuming, sources refilling, telling and its language rule, the fight and flee pickers, the thing pickers, and the recruits' hiring, pay, quitting and robbing move from `agents`, `actions` and `inventory` into content.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's part 10, every row naming C2-20.
- `internal/core/agents/drives.go`, `landmarks.go`, `tell.go`, `recruits.go`, `fight.go`, `things.go` and `corpse.go`; `internal/core/inventory`; `internal/core/actions/things.go`.

## Deliverables

- `content/lib/drives`, `things`, `know` (`tell`), `pickers` (`engage`, `flee`, `take`, `put`, `consume`, `corpse`), and `content/data/rules/recruits`, with the test content's own.
- Declared fields for `Drives`, `Inventory`, `Source`, `Affordance` and `Languages`; those components removed.
- The controller `engage` delegates to, as a declaration, instead of `FightController = "hunt"`.

## Spec

- Production content keeps today's values exactly.
- A picker keeps the `Pick` and `Finished` shape as two rules, plus `PickFar` as a third where it has one.

## Acceptance criteria

- [ ] Every row of the proposal's part 10 naming C2-20 is done.
- [ ] `internal/core/inventory` is gone, and `agents` holds only the mind, the planners, the movement pickers and level of detail.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The mind controller and the planners: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

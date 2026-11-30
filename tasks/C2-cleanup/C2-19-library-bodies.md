---
id: C2-19
title: "Content library: bodies, statuses and death"
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-17-rules-legal-sets]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [combat.applyDamage=lib body damage, combat.shouldBeOut=setting death, combat.alert=setting party alert, anatomy.Hostile=setting formula hostile, anatomy.Functioning=setting formula functioning]
---

# C2-19 · Content library: bodies, statuses and death

## Goal

Damage, healing, severing, statuses, attaching parts, revealing, the death rule, hostility, functioning parts, the alert, and the setting's own rules (moving clay from a severed part, grafts acting alone, removing corpses) move from `combat` and `anatomy` into content. At the end `combat` holds only the bodies view, which C2-22 moves to the shell.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's part 10, every row naming C2-19.
- `internal/core/combat/effects.go`, `death.go`, `graft.go`, `alert.go`, `install.go` and `state.go`; `internal/core/anatomy/query.go` and `hostility.go`.

## Deliverables

- `content/lib/body` (completing `damage` and `heal`, plus `sever` and `attach`), `content/lib/status` (on `tag_for`), `content/lib/know` (`reveal`), and `content/data/rules/clay`, `grafts`, `death` and `party` (the alert), with the test content's own.
- Declared fields and tags for `Body`, `Part`, `Protected`, `Dead`, `Downed`, `Graft`, `Reattached` and `Statuses`; those components removed.
- Hostility and "functioning" as setting formulas.

## Spec

- Production content keeps today's values exactly.
- Events keep their names and fields, so the shell decodes the same `api` structs.
- If `BenchmarkStep/combat` lands more than 10% slower, apply the proposal's part 8.7 here (memoize, or keep a hot formula in Expr) before closing the task.

## Acceptance criteria

- [ ] Every row of the proposal's part 10 naming C2-19 is done.
- [ ] `internal/core/combat` holds nothing but the bodies view and the hunt and still controllers.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The hunt and still controllers: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

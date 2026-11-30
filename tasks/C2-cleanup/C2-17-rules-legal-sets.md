---
id: C2-17
title: "Rules: the legal set, the mask and resolving actions"
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-15-engine-verbs]]", "[[C2-16-observe]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [actions.Intent=rules.Action, actions.Startable=Rules.Legal, actions.Validate=Rules.Check, actions.Start=Rules.Start]
---

# C2-17 · Rules: the legal set, the mask and resolving actions

## Goal

`actions` becomes the action layer of `internal/engine/rules`. It computes the legal set from content's action records, lays it over a content-declared action space as a mask, starts and lands actions, and caches legal sets until an event touches the agent. The view's options stay exactly as they are.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/actions`. The proposal's parts 3.5 to 3.6, part 6 choice 8 (the action space), and parts 8.1 and 8.6.

## Deliverables

- `internal/engine/rules`: `Legal`, `Mask`, `Start`, `Land` and `Check`, and the cached legal sets.
- `content/lib/space.cue`: action-space slots per action record, for both content sets.
- `actions.Intent`, `Startable` and `Validate` replaced. `take` and `put` are wrapped as library rules over the verbs until C2-20 rewrites them.

## Spec

- The rules API in the proposal's part 5.2 (firm).
- Options keep today's IDs, labels, order and reasons, so the view goldens don't change.
- The mask and the legal set agree on every test seed, which a test checks.

## Acceptance criteria

- [ ] `internal/core/actions` is gone.
- [ ] For every option a view offers, its mask bit is set, and for no other.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Controllers using the mask: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

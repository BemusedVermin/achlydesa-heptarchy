---
id: C2-16
title: Observe owns beliefs and percepts
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-10-space-owns-positions-and-sight]]", "[[C2-15-engine-verbs]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: M
renames: [knowledge.Learn=Observe.Learn, knowledge.Forget=Observe.Forget, comp.Seen=observe.Memory, agents.sense=Observe.Percept]
---

# C2-16 · Observe owns beliefs and percepts

## Goal

`knowledge`, the party's `Seen` memory and the agents' sensing become `internal/engine/observe`: one owner for beliefs and memory of cells, and a percept as plain data. What an agent records when it sees becomes a library observation rule. Forgetting reads a declared exemption tag instead of asking `anatomy` about the party.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/knowledge`, `internal/core/agents/sense.go` and `ground.go`, the seen cells in `internal/core/explore/explore.go:83-132`, and `knowledge.go:68`.
- The proposal's part 3.4.

## Deliverables

- `internal/engine/observe`.
- `content/lib/observe`: what is recorded on seeing a body, a landmark and the ground, at today's claims and confidence.
- A `never_forgets` tag declared in content, which the party rule gives the controlled party's members.
- `comp.Seen` and `comp.Knowledge` removed.

## Spec

- The observe API in the proposal's part 5.2 (firm).
- `Percept` has `space.Prepare` load its chunks first, then reads nothing that loads.

## Acceptance criteria

- [ ] `internal/core/knowledge` is gone, and `observe` imports nothing from `internal/core`.
- [ ] A test builds the same percepts in parallel and in order, and they are equal.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Controllers reading percepts: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

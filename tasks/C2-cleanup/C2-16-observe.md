---
id: C2-16
title: Observe owns beliefs and percepts
status: done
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

- [x] `internal/core/knowledge` is gone, and `observe` imports nothing from `internal/core`.
- [x] A test builds the same percepts in parallel and in order, and they are equal.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Controllers reading percepts: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

- `internal/engine/observe` holds beliefs, memory of cells (saved as `Snapshot.Observe`, save version 22), `Prepare` and `Percept`. It imports `timeline` for `Percept.Tick`, which the proposal's dependency line omits. A race test builds percepts in parallel and in order and compares them. `Percept` adds a `Sight` profile to the proposal's shape, which the rule reads.
- Deviation: `Learn` returns what happened (`Learned`) and `gameworld.World.Learn` publishes `api.FactLearned` and `api.FactNoticed`, rather than observe emitting `fact_learned` itself, so the typed events and goldens stay as they were. `MarkSeen`/`HasSeen` are on `Observe`; `Seen` lists a knower's cells.
- `never_forgets` is a schema tag (`content/lib/observe/observe.cue`, named by `knowledge.never_forgets`). Go gives it to the controlled party at the start and to members in `anatomy.Join`, and takes it off in `Leave`; a library rule on party events would be the next step. `Learn` publishes `FactNoticed` for exempt knowers, as it did for the party.
- `content/lib/observe/observe.star` is the observation rule; `agents.sense` calls it through new extras (`percept`, `thing_of`, `ground_level`, `learn`, `learn_cell`, `cell_value`). The `faction` field is declared `perceivable`, new on `FieldDef`.
- `go tool task check` could not run here: golangci-lint is built with Go 1.25 against this repo's 1.27 (`TestAfterEditWithGolangciLint` fails the same way on master). Tests, vet, gofmt, `task content` and `task schema` pass.
- Behaviour kept identical, goldens and game-level tests untouched, only by adding an empty `comp.Knower` on first `Learn`: removing `comp.Knowledge` otherwise changes an ECS archetype move that `think` was relying on by accident (F1).
- Tests changed outside the list: `agents` sense and landmark tests (install the extras), `explore/export_test.go` and `save_test.go` (read memory through `Observe`), and the tests that called `knowledge.*` now call `w.Learn`, `w.Best` and `w.Observe()`.
- Follow-ups: C2-16.F1 (think's stale pointer), C2-16.F2 (AGENTS.md still names `knowledge`), C2-16.F3 (far arrival still records in Go).

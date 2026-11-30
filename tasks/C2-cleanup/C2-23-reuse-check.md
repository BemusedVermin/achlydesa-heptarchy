---
id: C2-23
title: Prove the reuse boundary with a second game
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-22-session-and-env]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: M
---

# C2-23 · Prove the reuse boundary with a second game

## Goal

Show that the engine runs a game that isn't this one, and keep it that way. A small second content set plays through `session` and `Env`, and a test fails on any setting word in the engine's Go.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- The proposal's part 5.5 (the reuse boundary).

## Deliverables

- `internal/engine/testdata/toy`: a content set that doesn't import `content/lib`, in which a few agents gather a resource on a small generated map, with its own schema, rules, move and sight profiles, and a reward signal.
- `internal/engine/session/toy_test.go`: plays it through `Session` and `Env`.
- `internal/engine/words_test.go`: reads the setting words the proposal's part 5.5 lists, walks every Go file under `internal/engine` with `go/ast`, and fails on any identifier, comment or string literal that holds one.

## Spec

- The toy content uses only the engine vocabulary.
- If the toy game needs a change to the engine, file it as a follow-up unless it is a bug.

## Acceptance criteria

- [ ] The toy game plays to its end through `Env` on two seeds.
- [ ] `words_test.go` passes, and fails when a setting word is added to an engine file.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Making the engine a public module: the owner decides later.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

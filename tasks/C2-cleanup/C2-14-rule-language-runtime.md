---
id: C2-14
title: Add the rule language and port the sample rules
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-06-rule-language]]", "[[C2-13-declared-state]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [applyDamage=lib body damage, applyStep=lib move step]
---

# C2-14 · Add the rule language and port the sample rules

## Goal

Add the language C2-06 chooses, running behind the engine vocabulary, and port the proposal's four sample rules (`damage`, the fall injury, `rest`, the flee picker) to it, so every later task moves rules into a working runtime. If C2-06 keeps CUE plus Expr, this task adds the typed checks and the structured steps instead.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- C2-06's answer, and the proposal's part 7 (the vocabulary, and the sample rules in each option).
- `internal/core/effects/triggers.go` and `internal/content/compile.go`.

## Deliverables

- The runtime in `internal/engine/rules`: loading rule modules beside each content set's CUE, compiling them at registry load, the vocabulary as builtins, the step cap, and load-time checks of each verb call's arity and literal kinds.
- `internal/engine/rules/vocabulary.go`: the vocabulary table, and a generator that writes `docs/engine-vocabulary.md` from it (`go generate`).
- `content/lib/body` (`damage`, `heal`), `content/lib/move`, `content/lib/pickers` (`flee`) and `content/data/rules/rest`, with the test content's counterparts. The four sample rules run from content, and their Go versions are deleted.
- Measurements of the language against Expr on three hot one-line formulas (`windup`, `move_cost`, `ai_score`), in Notes.

## Spec

- A rule's error names its file and line: at load where the language allows, and at run time otherwise.
- Rules hold no state: globals are frozen, and a test shows a rule that assigns to one fails at load.
- Randomness only through the vocabulary's `random` and `random_int`.
- Rule 8: if the language is a new dependency, Notes gives the sentence from the proposal's part 7.4.

## Acceptance criteria

- [ ] The four sample rules run from content, and their Go versions are gone.
- [ ] `docs/engine-vocabulary.md` is generated, and holds no setting word from the list in the proposal's part 5.5.
- [ ] A rule that never ends is stopped at the step cap, with an error naming its file and line.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The other primitives: C2-15, C2-18, C2-19, C2-20.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

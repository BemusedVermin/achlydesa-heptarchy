---
id: C2-14
title: Add the rule language and port the sample rules
status: done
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

- [x] The four sample rules run from content, and their Go versions are gone.
- [x] `docs/engine-vocabulary.md` is generated, and holds no setting word from the list in the proposal's part 5.5.
- [x] A rule that never ends is stopped at the step cap, with an error naming its file and line.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The other primitives: C2-15, C2-18, C2-19, C2-20.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**What was built.** `internal/engine/rules` compiles a content set's Starlark modules into a frozen `Program` and runs a rule against a `Host`. A rule is a module's top-level function, named `<module>.<function>` after its file (`body.damage`, `rest.no_bed`). The registry reads the modules: every `.star` under the content set's folder, beside each CUE package it imports (so `content/lib`), and whatever those `load`. `load` paths are rooted at the repository root (`//content/lib/body.star`). Load-time checks: Starlark's own name resolution; each call of the vocabulary or an extra for arity, keyword names and literal kinds; and any function that assigns to a global's name. The step cap is `rules.MaxSteps` (1,000,000), and the error wraps `ErrTooManySteps` and names the file and line. Content declares in CUE which rule runs: `steps:` are effect steps, which content names in a `do:` like any primitive, and `pickers:` are target pickers (`content/lib/steps.cue`, `content/{data,test}/steps.cue`).

**The four sample rules.**

- `damage` is `body.damage`, a library step. The Go `applyDamage` is gone, and so is `applyHeal`: `heal` is a library rule that `rest` calls.
- The fall injury is still the CUE trigger in `templates.cue`, and it now runs the library's `damage` rule. It doesn't become a Starlark `fall_injury`, because a trigger running a rule needs the trigger index, which is C2-15's.
- `rest` is `rest.rest`, with `rest.no_bed` as its check and impossible rule, in `content/data/rules/rest.star` and `content/test/rules/rest.star`. `explore/rest.go` (`set_rest_place`) is gone. `action.rest` names `{do: "rest"}` in place of `set_rest_place` and `heal`.
- `flee` is `pickers.flee` and `pickers.flee_finished`, using `move.open_steps`. The Go `fleePicker` is gone.

**Deviations, for the owner to check.**

- **Rules compile per world, not inside the registry.** `registry` sits below `rules` in the proposal's order, so the registry only reads and hashes the modules (`Bundle.Modules`). `effects.Program` compiles them the first time a rule runs, or when `game.Validate` checks the content, and again whenever the content changes. Compile errors surface at game start: `TestTheProductionContentLoads` catches them.
- **The vocabulary covers what the four rules need**: `set`, `add`, `delegate`, `emit`, `get`, `target_of`, `sources_of`, `alive`, `position`, `distance`, `step_to`, `nearest`, `now`, `random`, `random_int`. C2-15 owns the rest of part 7.1. `nearest(cell, tag, radius)` takes no move profile, so it measures distance in a straight line, as the Go code did. `distance` takes two cells.
- **Extras.** The mechanics the rules need that are still in Go are host builtins outside the vocabulary: `sever`, `sense`, `believed_hostiles`, `held_cells`, `has_cells` (`effects.Extras`). `emit` goes through emitters each package registers, which build the `api` event: `combat.part_damaged` keeps its log line. Both are marked `TODO(C2-15)`. The fields rules read that are still Ark components (`integrity`, `max_integrity`, `rest_place`) are mapped in `effects/rules.go`, with `TODO(C2-19)` and `TODO(C2-18)`.
- **`int_each` amounts.** `damage`'s amount is worked out once per selected part, as before, so the rule gets it as a function of the part. That keeps the `roll` draws in the same order.
- **`step` stays in Go.** The front matter lists `applyStep=lib move step`, but part 10 gives `step` to C2-18. `content/lib/move.star` holds only `open_steps`, which the flee picker uses.
- **The flee picker's `move`** is a param in `steps.cue` (`move.walk`). The Go picker read `party.move`, which also says `move.walk`, so the same value now lives in two places. The library holds no setting values, which is why it is a param.
- **ID literals.** `set_rest_place` checked its affordance ID at load, and the first `rest` step didn't. C2-14.F1, done on this branch, adds the `id` step kind and checks the ID-shaped literals in steps, pickers and rules.
- `docs/engine-vocabulary.md` is generated by `go generate ./internal/engine/rules` (`vocabdoc`), not by `go tool task vocab`, because the Taskfile can't change on a task branch. Nothing checks it is current.

**Rule 8.** `go.starlark.net` is new. Starlark gives deterministic, sandboxed, always-terminating scripts with modules and load-time name resolution, which CUE plus Expr cannot express and which would take months to build ourselves.

**Starlark against Expr** (`BenchmarkFormula` in `internal/core/effects`, medians of 6, Intel Core Ultra 7 258V, other agents running):

| Formula | Expr | Starlark | Ratio |
| --- | --- | --- | --- |
| `windup` (`"0"`, as all production windups are) | 87 ns, 1 alloc | 2,300 ns, 16 allocs | ~27x |
| `move_cost` (`"1"`) | 76 ns, 1 alloc | 2,000 ns, 16 allocs | ~27x |
| `ai_score` (the production formula, rules inlined) | 3,300 ns, 22 allocs | 13,600 ns, 82 allocs | ~4x |

A Starlark call costs about 2 µs before it does anything: a thread, converting the arguments, and the result. That is far over the proposal's guess of 2 to 5 times for one-line formulas, so the hot one-line formulas stay Expr, as part 7.4 allows. For a rule that runs a few times a step, such as `damage` or a picker, the cost is small.

**Files outside the Deliverables:**

- `internal/engine/registry` (`modules.go`, `Bundle.Steps`, `Pickers`, `Modules`, and the regenerated `*_go_gen.cue`) and the aliases in `internal/content/registry.go`;
- `internal/core/effects/rules.go` (the host, declared steps, extras and emitters) and the primitive lookups in `effects.go`;
- `internal/core/agents/rulepicker.go`, and `pickerFor` in `mind.go` and `lod.go`;
- `combat/effects.go` and `install.go`, and `explore/install.go`;
- `content/lib/steps.cue`, `content/{data,test}/steps.cue` and `action.rest` in both `actions.cue`;
- `docs/go-technical-design.md` and `docs/content-guide.md` (a new "Rules in Starlark" section, and the effects and pickers lists);
- `go.mod` and `go.sum`.

**Tests.** `internal/engine/rules/rules_test.go` covers the step cap, state refused at load and at run time, the load-time call checks, modules loading each other, checks refusing verbs and draws, and duplicate module names. No game-level test or golden changed, and the whole suite passes.

**Follow-ups:** C2-14.F1 (check at load the content IDs a rule or a declared step names), done on this branch at the owner's request.

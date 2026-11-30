---
id: C2-06
title: "Which language is behavior written in?"
status: done
milestone: C2
kind: question
depends_on: ["[[C2-04-map-and-propose]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: S
---

# C2-06 · Which language is behavior written in?

## Goal

Choose the language the game's behavior is written in: effects, triggers, pickers, scripted controllers, and formulas with more than one step. CUE stays for declarations and parameters. The rule-moving tasks, from C2-14 on, depend on this.

## Context

- The [proposal](proposal.md), part 7: the engine vocabulary, the options judged against the needs, the same four rules (`damage`, the fall injury, `rest`, the flee picker) written in each, and the recommendation.
- The owner (2026-11-27): "CUE is great for configuration, but expressing behavior in it is weird."

## Deliverables

- The answer, recorded in this file, in the proposal's part 7.4, and in `docs/go-technical-design.md` ("Library choices" and "What stays concrete"), by the `/decide` run.

## Spec

The options, in short; part 7 has the detail and the side-by-side rules:

1. **CUE plus Expr, made better:** typed checks, named helpers, errors with the file and line.
   - The smallest change.
   - Steps, branches and loops stay strings inside CUE structs, which is what reads badly today.
2. **Starlark for behavior, CUE for declarations** (`go.starlark.net`).
   - Deterministic, sandboxed, sure to stop, with modules (`load`) and name errors at load with the file and line.
   - Types are checked only when a rule runs; part 7 says how a load-time check narrows that.
   - Perhaps 2 to 5 times slower than Expr on one-line formulas, so hot one-line formulas stay Expr until measured.
3. **A language of our own.**
   - Reads best and checks the most.
   - Every line of its parser, checker, compiler and tooling is ours to write and keep.
4. **A language of our own, with its compiler written in OCaml,** emitting Go source, bytecode for a Go VM, or WebAssembly run by `wazero`.
   - Static types, and native speed if it emits Go.
   - It costs everything option 3 costs.
   - It adds OCaml, opam and dune to every machine (MSYS2 or Cygwin on Windows) and to CI, where today `go` and `go tool task` are all anyone installs.
   - If it emits Go, a rule change needs a rebuild, so there is no hot reload.
   - The profile in the proposal's part 8.1 shows the speed isn't needed; part 8.7's fallback translates rules to Go with a Go program if it ever is.
   - Not recommended.

Lua and a Go interpreter (yaegi) were considered and don't fit: neither guarantees determinism or stopping.

**Recommendation:** option 2, with one-line hot formulas kept as Expr until C2-14 measures Starlark on them.

**Decided by the owner:** Starlark (option 2). Behavior (effects, triggers, pickers, scripted controllers and any formula with more than one step) is written in Starlark, and CUE declares what exists and holds the parameters. A formula that is one expression stays Expr until C2-14 measures Starlark on the hot paths. C2-14 adds the language, and the rule-moving tasks that depend on this write in it.

## Acceptance criteria

- [x] The owner has chosen, and the answer is recorded here, in the proposal and in the tech design.

## Out of scope

- Adding the language: C2-14.

## Notes

- The decision was already recorded by the /decide run (#271): in this file, in the proposal part 7.4, and in `docs/go-technical-design.md` ("Library choices", "What stays concrete"). All three agree: Starlark for behavior, CUE for declarations, one-expression formulas stay Expr until C2-14 measures.
- No other change was needed; this only closes the task.

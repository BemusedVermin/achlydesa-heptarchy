---
id: C2-15
title: Engine verbs replace effect primitives
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-14-rule-language-runtime]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [effects.Primitive=rules.Verb, effects.Context=rules.Call, lock=occupy, delay=extend, ready=release, interrupt=cancel_actions, runTriggers=Rules.Handle]
---

# C2-15 · Engine verbs replace effect primitives

## Goal

`internal/core/effects` becomes the verb layer of `internal/engine/rules`. The timing primitives become the verbs `occupy`, `extend`, `release` and `cancel_actions`. Triggers are indexed by event kind at load, and events become content-declared kinds emitted as `kernel.Event`, which the game's shell decodes into its `api` structs.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/effects`, the events in `internal/core/api`, and `internal/core/game/log.go`.
- The proposal's part 4.1 (every primitive), part 6 choice 6 (typed events) and part 7.1.

## Deliverables

- `internal/engine/rules`: verbs, selectors, the trigger index and the event declarations.
- `content/lib/events.cue`: every event's name and parameters. The shell decodes each into its `api` struct, and a test checks every declared event has one with matching fields.
- `internal/engine/store` emits `spawned`, `despawned`, `tag_expired` (in UID order, then tag order, as `Expire` returns them) and `changed` into the kernel event queue, and `registry.FieldDef` gains a `watched` flag. Folded in from C2-13.F1.
- `effects.Register` closed to everything but the engine's verbs. Each primitive still in Go is wrapped as a library rule calling it, until its own task moves it.

## Spec

- The vocabulary of the proposal's part 7.1 (firm).
- Triggers run in the same order as today: by template, then in declaration order.
- An event no trigger names costs no lookup.
- `changed` fires only for a `watched` field, and only when the value differs. Store events are emitted in the order the writes happen.

## Acceptance criteria

- [ ] `internal/core/effects` is gone.
- [ ] A test spawns, despawns, expires a tag and changes a watched field, and sees the four store events in order.
- [ ] Every primitive the proposal's part 4.1 puts in the engine lives in `internal/engine/rules`.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Moving the game's primitives: C2-18 to C2-20.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

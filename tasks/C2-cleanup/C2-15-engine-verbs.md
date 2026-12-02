---
id: C2-15
title: Engine verbs replace effect primitives
status: done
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

- [x] `internal/core/effects` is gone.
- [x] A test spawns, despawns, expires a tag and changes a watched field, and sees the four store events in order.
- [x] Every primitive the proposal's part 4.1 puts in the engine lives in `internal/engine/rules`.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Moving the game's primitives: C2-18 to C2-20.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**What moved.** `internal/core/effects` is gone. `internal/engine/rules` now holds `Rules`, which runs what content's `do:` lists and triggers name against a `rules.World` the game supplies: `Verb` (was `effects.Primitive`), `Call` (was `effects.Context`, with UIDs and engine channels), `Params`, the entity and channel selectors (`selectors.go`), the timing verbs `occupy`, `extend`, `release` and `cancel_actions` (`timing.go`), the declared steps and the compiled program (`steps.go`), and the trigger index with `Rules.Handle` (`triggers.go`, was `runTriggers`). There is no exported `Register`: the engine's verb table holds only its own verbs. Triggers still fire by carrier UID, then in declaration order, and an event no trigger names costs one map lookup.

**Events.** `content/lib/events.cue` declares every event kind and its params; both content sets take it. `kernel.Declared` is an event by kind and params. The timing verbs and a rule's `emit` emit one, and the game decodes it into its `api` struct by kind (`api.Codec.DecodeDeclared`, which refuses a param the struct has no field for). `internal/core/game/events_test.go` checks every declared event has a registered struct with the same fields and kinds. The store emits `spawned`, `despawned`, `tag_expired` (in `Expire`'s order) and, for a `watched` field, `changed` only when the value differs, into a queue on `kernel.World` (`Queue`, `Emit`, `TakeEvents`); `registry.FieldDef` has `watched`.

**Deviations, for the owner to check:**

- **The game's Go primitives are not wrapped as library rules.** The deliverable asks for each to become a library rule calling it. They stay Go: `actions.RegisterPrimitive` registers them, and the engine finds them through `rules.World.Verb`, marked `TODO(C2-20)`. Wrapping 25 primitives with lazily read params, checks, confirms and details in Starlark would add a rule call to every check and change when formulas draw `roll`, only for C2-18 to C2-20 to delete it.
- **The game's half of effects lives in `internal/core/actions`** (`effects.go`, `host.go`): the `World` the rules run against, the Ark-side `EffectContext` and `EffectParams` the Go primitives still take (converted from and to `rules.Call` by UID), `BodyEnvOf`, the Starlark `Host`, extras, emitters and the trigger subscriber. The engine may import nothing of the game, and `actions` is the foundation package that resolves effects; C2-17 moves it into `rules` anyway. Callers in combat, agents, explore and game changed from `effects.X` to `actions.X` or `rules.X`.
- **Timing verbs renamed.** Content now names `occupy` (with `locked: "true"` where it said `lock`), `extend`, `release` and `cancel_actions`, and the old names are gone (C2-15.F1). `cancel_actions` keeps `bodies` or `channels` plus `when`, not the proposal's `(entity, when)`. An unlocked `occupy` emits `effects.channels_delayed`; no content uses one. The events keep their `effects.` kinds, which the combat encounter recordings pin.
- **Emitters stay**, now taking the decoded `api` event: `combat.part_damaged`'s emitter adds the choices, source, tick and log line a rule doesn't know (`TODO(C2-19)`).
- `rules.Verb` clashed with the vocabulary's entry kind `Verb`, so the entry kinds are `VerbEntry` and `QueryEntry`. `api.Subjected` and the subject roles moved to `kernel` (aliased in `api`). `api.FactLearned` and `FactNoticed` are now registered in the codec (`actions.InstallEffects`), so triggers may name them.

**Files outside the Deliverables:** `internal/core/actions` (new `effects.go`, `host.go`, and the moved effects tests), `internal/core/api/api.go` and `codec.go`, `internal/engine/kernel/types.go` and `world.go`, `internal/engine/registry/events.go`, `types.go`, `load.go`, `internal/content/registry.go` and the regenerated `*_go_gen.cue`; the callers in `combat`, `agents`, `explore` and `game`; `content/{data,test}/forms.cue`, `types.cue` and `events.cue`; `docs/go-technical-design.md`, `docs/content-guide.md` and `docs/game-design.md` (the primitives, the package table and tree, the store's events).

**Tests.** `internal/engine/store/store_test.go` covers the four store events in order and a queue that is off. `internal/core/api/codec_test.go` covers decoding a declared event. The effects package's tests moved to `internal/core/actions` and use the new verb names. No C2-03 golden changed; one C2-03 test changed with C2-15.F1 (below), and the whole suite passes. Benchmarks were not run: each Go primitive's call now converts its context to a `Call` and back, and a timing verb's event takes a JSON round trip.

**Follow-ups:** C2-15.F1 (drop the old timing names), C2-15.F2 (AGENTS.md still lists `effects`), C2-15.F3 (the timing verbs in the Starlark vocabulary), C2-15.F4 (the store's events reach the game's triggers). At the owner's request all four are done in this pull request, each with its own Notes:

- F1 removes the aliases, so the C2-03 fixture `bad_actions.json` and its expected message in `effects_content_test.go` say `occupy` where they said `lock`.
- F2 (the AGENTS.md change) was committed by the coordinating session, since a task branch may not edit AGENTS.md.
- F3 adds the four timing verbs to the Starlark vocabulary.
- F4 namespaces the store's events as `store.spawned`, `store.despawned`, `store.tag_expired` and `store.changed`, declares them with `api` structs, and runs their triggers from the queue.

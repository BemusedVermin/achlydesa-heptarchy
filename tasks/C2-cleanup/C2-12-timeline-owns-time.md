---
id: C2-12
title: The timeline owns time
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-08-kernel-and-registry]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [comp.Pending=timeline.Pending, comp.Landing=timeline.Landing, timeline.Schedule=timeline.Start, timeline.Resolver=timeline.Lander, timeline.RegisterResolver=timeline.RegisterLander, clock.Clock=timeline.Calendar, gameworld.Scheduler=timeline.Systems, gameworld.PerEntry=timeline.EachStep, gameworld.PerPhase=timeline.EachPhase, gameworld.PerDay=timeline.EachDay, World.Now=Timeline.Now]
---

# C2-12 · The timeline owns time

## Goal

`clock`, `timeline` and the `sim` scheduler become one `internal/engine/timeline` that owns Now, cadences, channels, pending actions and ready ticks. Channels come from a content-declared relation and tags instead of `anatomy`'s hooks. Phases and days are content cadences, and the export schedule becomes a content trigger on the day cadence.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/clock`, `internal/core/timeline`, `internal/core/sim/scheduler.go` and `order.go`, and `internal/core/anatomy/install.go:16-35` (channel tags and the hooks).
- The proposal's part 3.3 (time) and part 2.4.

## Deliverables

- `internal/engine/timeline`: Now, the calendar, cadences, channels, pending actions and parking.
- Content: a `channels` declaration (the relation, and the tags for a body, a part and its grants) replacing the `body`, `part` and `grant:` tags in Go; the speed formula's glue moved out of `anatomy`; the export schedule as a trigger on the day cadence.
- `comp.Busy`, `Pending`, `Landing` and `Parked` become timeline state. `Actor` and `Delegate` stay until C2-21.

## Spec

- The timeline API in the proposal's part 5.2 (firm). `Next` returns a batch of agents ready at one tick, but they are still decided one at a time, in UID order, until C2-21.
- The order at a tick stays: landings first, then by the pending action's sequence, then ready agents by UID.
- `sim.World.Now` is gone; the timeline's `Now` replaces it.

## Acceptance criteria

- [x] `internal/core/clock` and the `sim` scheduler are gone, and `anatomy` sets no hook on the timeline.
- [x] The save version is bumped, and a save made after this task loads.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Controllers: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**What moved.** `internal/engine/timeline` (new) owns time, keyed by UID and saved as plain data:

- Now, the `Calendar` (from `clock.Clock`), and `Advance`, which crosses phase and day boundaries in order and hands each to a callback.
- The systems: `Systems[W]` with the cadences `EachStep`, `EachPhase` and `EachDay` (from the `gameworld` scheduler). The run-after sort is `kernel.SortByAfter`, because the view registry uses it too.
- Every channel's busy time and lock (was `comp.Busy`), pending actions (was `comp.Pending`, on an entity of its own), parking (was `comp.Parked`), and the ready queue with its sleeping set, current agent and step flag.
- `Channels(id)`, built from content's new `timeline.channels` declaration (the relation, and the tags of an agent, a related entity and its grants) over an `Entities` interface. That replaces `anatomy`'s `body`, `part` and `grant:` constants and its channel hook.
- `Next()`, which returns the next landing or the next ready agent. Landings still go first at a tick, then by Seq, then agents by UID.

`internal/core/clock` and `gameworld/scheduler.go` and `order.go` are gone. `anatomy` no longer imports `timeline`: no hooks, and no `Reschedule` in its body spawner.

**What stays in `internal/core/timeline`** (the game's side, until C2-17 and C2-21): controllers, delegates, `Run`, the wait command, the views (the clock view moved here from `clock`), the landers, the usable, visible and halt hooks, and the `Channel` type over Ark entities, so the 80 callers kept their shape. It answers the engine's `Agents` and `Entities` questions from the ECS. The speed formula's glue (grant totals of the functioning parts) moved here from `anatomy` as `timeline.Speed`. `comp.Landing` became `timeline.Landing`, kept beside its pending action and saved with the timeline. C2-17 makes it `rules.Landing`.

**Deviations from the spec** (the owner should check these):

- **`World.Now` is a method now.** The field is gone; `gameworld.World.Time` is the engine timeline, and `World.Now()` returns `int64(w.Time.Now())`. Calling `w.Time.Now()` everywhere would have meant converting `Tick` to `int64` at about 200 call sites that do arithmetic with `int64` component fields. `World.Warp` sets the tick without crossing a boundary, for loading and for tests that set the time by hand.
- **The engine API takes channels and agents by UID** (`Free(kernel.UID)`, `Occupy(Channel, ticks)`, `Extend(Channel, ticks, locked)`) rather than `Channels(id, tag registry.TagID)`, since the registry has no tag IDs until C2-13. `Lock` is `Extend` with `locked` true. `WaitUntil` stays on `comp.Actor`, which stays until C2-21.
- **`Next()` returns one ready agent, not a batch.** The spec allows deciding one at a time until C2-21. Collecting the whole batch would work out the ready tick of every agent at that tick on every step, which is the hot path, for no change in behavior.
- **`Cancel` stays in `internal/core/timeline`,** because it publishes `api.ActionCanceled` on the game's bus. The engine has `Remove`.
- **The channel relation is only `part_of`.** The store does not hold declared relations yet (C2-13), so `timeline.Reload` refuses content naming any other relation.
- **The export schedule is not a content trigger yet.** Content triggers fire only for the entities an event names, and there is no verb to draw a day from a stream, so the rule can't be written in content until C2-14 and C2-15. The schedule's Go moved unchanged from `clock` to an `EachDay` system in `explore` (`exports.go`), with a `TODO(C2-12.F1)`. It draws from the same `clock.exports` stream, so no golden moved.
- **Spawner order.** `timeline.Install` now runs after `anatomy.Install`, so the actor spawner runs after the body spawner and a body has its parts when it is first queued. Before, the body spawner rescheduled it.

**Saves.** The save version is 19 (`internal/core/save/save.go`). The timeline section now holds Now, busy times, pending actions with their landings, and parking. The ECS no longer has the four components. The game-level save tests (`TestAGameSavedWithASwingInTheAirPlaysOnTheSame` and the rest) pass, so a save made now loads. The migration test builds its chain from `CurrentVersion` instead of listing every version.

**Tests.** No C2-03 game-level test and no golden changed. Package tests that used the removed hooks now give their fake parts a real `comp.Part` and `comp.PartOf` (effects, actions, timeline fixtures). One premise changed: `TestRelicIsOfferedOnlyToABodyWithAGraft` no longer adds `PartOf` itself, because the fixture's arms are now real parts. The scheduler and clock tests moved to `internal/engine/timeline` (`cadence_test.go`, `timeline_test.go`), and the export schedule's tests to `internal/core/explore/exports_internal_test.go`. `coverage.md` names the new homes.

**Docs.** `docs/go-technical-design.md` (the tree, the layers, the package table, the tick order), `docs/glossary.md` (pending, per-entry) and `docs/content-guide.md` (`timeline.channels`).

**Files outside the Deliverables:** `internal/engine/kernel/order.go`; `internal/engine/registry` (the `ChannelsDef` type and its checks) and `internal/content/registry.go` (its alias); `content/data/timeline.cue` and `content/test/timeline.cue`; the regenerated `*_go_gen.cue`; `internal/core/gameworld`, `game`, `game/gametest`, `save`, `effects/timing.go`, `actions/actions.go`, `combat/view.go`, `explore` (install, exports, wake comment), the cadence constant in `agents`, `inventory` and `combat`; and the `w.Now` reads across the core, now `w.Now()`.

**Checks.** `go tool task check-ci BASE=origin/master` passes. Locally, `internal/tools/agentkit`'s `TestAfterEditWithGolangciLint` fails on master too, with the golangci-lint v2.5 on the PATH (built with Go 1.25, it can't read Go 1.27 export data). With v2.15, the version CI pins, built with Go 1.27 and first on the PATH, it passes.

**Follow-ups filed:** C2-12.F1 (the export schedule as a content trigger on the day cadence), C2-12.F2 (`AGENTS.md`, `.claude/rules/core.md` and the audit skill still name `clock`, `World.Now` and `SetSpeed`).

**Benchmarks: not measured well enough to tick the criterion** (the owner should rerun them). The machine (Intel Xeon @ 2.30GHz, 4 threads) ran several agents at once, with a load average of 7 to 10, so timings swung by 2x between runs of the same binary. To share the load fairly, I built the test binaries of `origin/master` and of this branch and ran them alternately, one count each per round. The coordinator asked for the PR before more than one round finished, so these are single runs, not medians of six:

| Benchmark | Before | After | Allocations before | after |
| --- | --- | --- | --- | --- |
| `BenchmarkNewGame` | 12.46 s | 13.12 s | 37.14 M | 36.46 M |
| `BenchmarkStep/explore` | 109.2 ms | 85.4 ms | 985 k | 752 k |
| `BenchmarkStep/combat` | 202.5 ms | 198.3 ms | 1.557 M | 1.571 M |
| `BenchmarkExplore` | 17.75 s | 21.24 s | 29.04 M | 29.03 M |
| `BenchmarkHarnessGame` | 29.62 s | 32.81 s | 68.27 M | 67.58 M |
| `BenchmarkHarnessRun` | 78.92 s | 94.40 s | 279.4 M | 276.7 M |

Allocations, which load doesn't move, fell slightly on the whole-game benchmarks (the pending actions are no longer ECS entities). The timings are within the noise I saw. On an idle machine, the criterion's command is `go tool task bench BENCH=. -- -count 6 -timeout 180m ./internal/core/game ./internal/harness`, on `origin/master` and then on this branch. One thing that could cost time: the timeline's `Channels` now reads parts through the UID index (`ByUID`), in `decisionTick`, the hot path in the proposal's part 8.1. If that shows up, C2-17's cached legal sets are what the proposal says wins it back.

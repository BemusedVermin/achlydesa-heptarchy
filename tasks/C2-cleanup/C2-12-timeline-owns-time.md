---
id: C2-12
title: The timeline owns time
status: in-progress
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

- [ ] `internal/core/clock` and the `sim` scheduler are gone, and `anatomy` sets no hook on the timeline.
- [ ] The save version is bumped, and a save made after this task loads.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Controllers: C2-21.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

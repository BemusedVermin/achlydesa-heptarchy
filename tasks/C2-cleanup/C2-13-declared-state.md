---
id: C2-13
title: Content declares the state, and the store holds it
status: in-progress
milestone: C2
kind: debt
depends_on: ["[[C2-07-entity-store]]", "[[C2-12-timeline-owns-time]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [comp.Identity=store UID and template, comp.Allegiance=field faction, comp.MemberOf=relation member_of, comp.PartOf=relation part_of, comp.Grant=counter map grants]
---

# C2-13 · Content declares the state, and the store holds it

## Goal

Content declares the state schema (fields, tags, relations, counter maps) on the engine's generic shapes, and `internal/engine/store` holds it in the layout C2-07 chooses. The registry interns every name as a dense index. The generic components (`Identity`, `Allegiance`, `MemberOf`, `PartOf`, `Triggers`, `Appearance`, grants) move first; the rest follow with the rules that write them.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- C2-07's answer. The proposal's parts 3.1, 5.2 (`store`) and 8.2 to 8.3.
- `internal/core/comp` and `internal/core/sim/spawn.go`.

## Deliverables

- `internal/engine/store`, and the schema and interning in `internal/engine/registry`.
- `content/lib/schema.cue`: the library's fields, such as `integrity`, `max_integrity`, `part_of`, `member_of`, `faction`, `glyph` and `grants`. `content/data` and `content/test` import it.
- `comp.Identity`, `Appearance`, `Allegiance`, `MemberOf`, `PartOf`, `Grant` and `Triggers` replaced by declared fields and relations, which their readers read from the store.
- Saves write the store, and the save version is bumped.

## Spec

- The store API in the proposal's part 5.2 (firm).
- Queries return UIDs in UID order.
- Hot reload re-interns live state by name (the proposal's part 6, choice 9).
- Components whose writers are rules (`Part`, `Statuses`, `Dead` and the rest) stay Go structs until their rules move, in C2-18 to C2-20. Each of those tasks declares its fields.

## Acceptance criteria

- [ ] `content/lib/schema.cue` exists, both content sets import it, and `go tool task content` passes.
- [ ] No field, tag or relation is looked up by name during a step: a CPU profile of `BenchmarkStep` shows no call to the registry's name lookups.
- [ ] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [ ] Every golden is unchanged.
- [ ] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Moving rules: C2-14 onward.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

---
id: C2-07
title: "How does the store hold content-declared state?"
status: done
milestone: C2
kind: question
depends_on: ["[[C2-04-map-and-propose]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: S
---

# C2-07 · How does the store hold content-declared state?

## Goal

Choose how the engine's store holds the fields, tags and relations content declares. C2-13 builds it.

## Context

- The [proposal](proposal.md), part 6 choice 1, and part 8.3 (the data layout).
- Today every piece of state is a Go struct in `internal/core/comp`, stored in the Ark ECS and saved through ark-serde (`internal/core/game/save.go:39`).

## Deliverables

- The answer, recorded in this file, in the proposal's part 6, and in `docs/go-technical-design.md` ("Library choices" and "Saves and replays"), by the `/decide` run.

## Spec

The options:

1. **Ark, with one generic component per value kind** (a numbers slice, a tag bit set, an IDs slice), laid out per template by the registry.
   - A small change, and ark-serde saves stay.
   - Every read indexes a slice inside a component, and Ark's archetypes and queries stop meaning much.
2. **A column store of our own.** One dense column per declared field, rows recycled through a free list, and a UID-to-row map at the boundary.
   - The fastest reads: one array index, no reflection.
   - Saves are plain slices.
   - Costs about 600 lines and their tests, and drops Ark and ark-serde. Reuse first gives way here because the shape is declared at run time, and Ark's is fixed at compile time.
3. **Ark with generated components:** one Go struct per declared field, generated from content at build time.
   - Fast.
   - A content change needs a rebuild, which breaks hot reload and content as data.

**Recommendation:** option 2.

**Decided by the owner:** "Column store of our own, but ECS is clearly suited for this problem space." The store is an own column store (option 2): one dense column per declared field, rows recycled through a free list, a UID-to-row map at the boundary, and plain-slice saves. Ark and ark-serde go. It stays an ECS in shape: entities are rows, state is components, and systems query columns, so the design should keep the ECS's strengths (queries over the entities that have a field or tag, dense iteration) rather than become a bag of maps. C2-13 builds it with that in mind.

## Acceptance criteria

- [x] The owner has chosen, and the answer is recorded here, in the proposal and in the tech design.

## Out of scope

- Building it: C2-13.

## Notes

- The owner's answer was already in this file's Spec, the proposal's part 6 (choice 1) and the tech design's "Library choices" and "Saves and replays" (commit 6fdab1d, #271). This task ticked the criterion and fixed the one stale line left: the tech design's Saves row still named ark-serde.
- The `save` package row in the tech design also named ark-serde; fixed too.
- No follow-ups. Other `docs/` passages that describe Ark stay until C2-13 builds the store.

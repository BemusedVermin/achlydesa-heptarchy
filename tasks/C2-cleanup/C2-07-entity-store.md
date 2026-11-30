---
id: C2-07
title: "How does the store hold content-declared state?"
status: proposed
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

## Acceptance criteria

- [ ] The owner has chosen, and the answer is recorded here, in the proposal and in the tech design.

## Out of scope

- Building it: C2-13.

## Notes

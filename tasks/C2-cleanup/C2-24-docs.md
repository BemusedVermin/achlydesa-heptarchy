---
id: C2-24
title: Rewrite the docs to the simulation core
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-23-reuse-check]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: M
---

# C2-24 · Rewrite the docs to the simulation core

## Goal

The design docs describe the code as C2 left it.

## Context

- The [proposal](proposal.md), all of it, as approved and as the questions' answers changed it.
- `docs/go-technical-design.md`, `docs/glossary.md` and `docs/content-guide.md`.

## Deliverables

- `docs/go-technical-design.md`:
  - the overview, the repository layout and "Core packages" rewritten to the model and the 12 components;
  - "Designing for pivots" rewritten, including the two positions the proposal's part 5.8 reverses, and the pivot test in terms of verbs, content and components;
  - "Content pipeline" with the rule language;
  - "Simulation loop and determinism" with C2-05's answer.
- `docs/glossary.md`: the model's terms (field, value kind, schema, channel, legal set, mask, action space, percept, signal, outcome, epoch, move profile, sight profile, engine verb, content library), and the renames C2 made. The glossary's own entries for action and pending gain the engine's meaning, which is the same concept.
- `docs/content-guide.md`: declaring state, writing rules in the chosen language, the library and the setting, and the engine vocabulary reference.

## Spec

- Every term is defined where it first appears, as the proposal does.
- Describe the code as it is after C2-23, not the proposal. Where they differ, the code wins, and Notes lists the differences.

## Acceptance criteria

- [ ] No doc names a package under `internal/core` that no longer exists.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- AGENTS.md and `.claude/`: C2-25.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

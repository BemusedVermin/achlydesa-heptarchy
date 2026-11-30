---
id: C2-05
title: "When several agents are ready on one tick, does each see the ones before it?"
status: done
milestone: C2
kind: question
depends_on: ["[[C2-04-map-and-propose]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: S
---

# C2-05 · When several agents are ready on one tick, does each see the ones before it?

## Goal

Decide how agents that are ready on the same tick decide. The answer changes outcomes, so it is the owner's (AGENTS.md rule 9). C2-21 builds whichever is chosen.

## Context

- The [proposal](proposal.md), part 3.8 (simultaneity), part 5.4 (the learning interface) and part 8.4 (what runs in parallel).
- Today `timeline.Run` (`internal/core/timeline/timeline.go:408`) decides one body at a time, in UID order, and each decision changes the world before the next body looks.

## Deliverables

- The answer, recorded in this file, in the proposal's part 3.8, and in `docs/go-technical-design.md` "Simulation loop and determinism", by the `/decide` run.

## Spec

The options:

1. **In turn** (today). Each ready agent observes, decides and starts its action before the next, in UID order.
   - Costs nothing to keep, and every replay and golden stays as it is.
   - Lower UIDs act on a fresher world than higher ones, a small systematic bias: an older creature always steps first into a contested cell.
   - Observation and decisions can't run in parallel.
2. **Together.** Every agent ready on the tick observes the same state and decides; then their actions start in UID order. An action that has become illegal by then (the cell is now taken) is rejected, and that agent decides again, in turn.
   - Percepts and decisions run on a worker pool: the biggest speed-up the model allows with about 1,000 agents.
   - It matches PettingZoo's parallel API for research agents.
   - It changes outcomes, so every replay golden changes once, and the C2-03 tests that pin who moves first may need new expectations.
   - Collisions need the re-decide rule above.
3. **Together for far agents only.** In turn for near agents, together for far ones, which already plan from snapshots (`internal/core/agents/lod.go`).
   - No golden changes, and the far system keeps its parallelism.
   - Two rules to explain, and research agents near the focus still decide in turn.

**Recommendation:** option 3 for C2, so the refactor changes no outcome, with option 2 behind a content switch (`timeline.simultaneous: true`) to try with the harness after C2.

**Decided by the owner:** All together (option 2). Every agent ready on one tick observes the same state and decides; then their actions start in UID order, and an action that has become illegal by then is rejected and its agent decides again, in turn. This changes outcomes, so every replay golden changes once and the C2-03 tests that pin who moves first get new expectations. C2-21 builds it, with percepts and decisions on a worker pool.

## Acceptance criteria

- [x] The owner has chosen, and the answer is recorded here, in the proposal and in the tech design.

## Out of scope

- Building it: C2-21.

## Notes

- The owner answer (option 2, together) was already recorded here, in the proposal part 3.8 and in `docs/go-technical-design.md` "Simulation loop and determinism". Checked each; no edit needed.
- No code changed. No follow-ups filed.

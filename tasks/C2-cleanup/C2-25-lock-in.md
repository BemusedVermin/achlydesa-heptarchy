---
id: C2-25
title: Lock in the simulation core (owner's session)
status: todo
milestone: C2
kind: debt
depends_on: ["[[C2-05-simultaneity]]", "[[C2-06-rule-language]]", "[[C2-07-entity-store]]", "[[C2-08-kernel-and-registry]]", "[[C2-09-space-owns-the-cells]]", "[[C2-10-space-owns-positions-and-sight]]", "[[C2-11-generation-pipeline]]", "[[C2-12-timeline-owns-time]]", "[[C2-13-declared-state]]", "[[C2-14-rule-language-runtime]]", "[[C2-15-engine-verbs]]", "[[C2-16-observe]]", "[[C2-17-rules-legal-sets]]", "[[C2-18-library-movement]]", "[[C2-19-library-bodies]]", "[[C2-20-library-minds-and-things]]", "[[C2-21-control-and-detail]]", "[[C2-22-session-and-env]]", "[[C2-23-reuse-check]]", "[[C2-24-docs]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: M
---

# C2-25 · Lock in the simulation core (owner's session)

## Goal

The protected files enforce the new shape, so the next agent can't undo it. This runs in the owner's session, because it changes `AGENTS.md`, `.golangci.yml` and `.claude/`.

## Context

- The [proposal](proposal.md), part 5.6 (the new rule 2) and part 5.7 (the depguard rules).
- C2-01's Notes and C2-01.F4: the Style line on test content.
- `.claude/rules/core.md`, the audit lenses and `/audit`'s area list.

## Deliverables

- `AGENTS.md`:
  - rule 2 as in the proposal's part 5.6;
  - rule 3's wording for the kernel's streams;
  - the Style line from C2-01's Notes, if C2-01.F4 hasn't landed it;
  - "Reuse first" naming the rule language;
  - every place that names a package that moved.
- `.golangci.yml`: the depguard rules of the proposal's part 5.7, written out in full, and the forbidigo rule for Expr pointed at the registry.
- `internal/engine/imports_test.go` deleted, now that depguard covers it.
- `.claude/rules/core.md` rewritten to the components, and a rules file for `content/lib` and the rule language.
- The audit lenses and `/audit`'s area list naming the components.
- `Taskfile.yml`: a `vocab` task that regenerates `docs/engine-vocabulary.md`.

## Spec

- Each component's depguard rule denies the components above it; the proposal's part 5.7 gives the shape.
- Run `golangci-lint run` on master first: every finding is a bug in an earlier C2 task, to fix here or to file.

## Acceptance criteria

- [ ] depguard fails a branch where `internal/engine/store` imports `internal/engine/rules`, and one where a package under `internal/engine` imports `internal/core/api`.
- [ ] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- The first speed pass: `/optimize`, after C2.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

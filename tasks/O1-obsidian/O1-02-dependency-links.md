---
id: O1-02
title: Dependencies as links in front matter
status: done
milestone: O1
kind: debt
depends_on: ["[[O1-01-generate-index]]"]
discovered_by: null
size: M
---

# O1-02 · Dependencies as links in front matter

## Goal

A task's `depends_on` and `discovered_by` hold links to the task files they name. Obsidian's graph then shows the dependency tree, and each task's backlinks show what waits on it and which follow-ups it led to. The tools read the links and still work in IDs.

**Run this in the owner's session.** It changes `internal/tools/agentkit/` and `.claude/`. It also rewrites the front matter of every task file, so run it when no other task's pull request is open.

## Context

- The O1 brief, Decisions. Obsidian resolves links in front matter only as quoted `[[wikilinks]]`, and never by alias, so a link names the file: `"[[M6-28-golden-and-budget]]"`.
- `internal/tools/agentkit`: the front-matter parsing behind `ready` and `check-pr`, and its tests.
- The generator from O1-01.
- `tasks/TEMPLATE.md`, `tasks/README.md` and `.claude/rules/tasks.md`.
- The skills that write `depends_on` or `discovered_by`: `file-followup`, `plan-milestone`, `audit`, `optimize`, `triage` and `decide`.
- Placeholder dependencies on a whole milestone, such as `depends_on: [M7]` on a proposed task.
- `tasks/tasks.base`.

## Deliverables

- Every task file's `depends_on` and `discovered_by`, rewritten as links by a one-off script. Don't commit the script.
- agentkit and the generator, reading the link form. agentkit's tests are updated to match.
- The template, rules, README and skills, writing the link form.
- `tasks/tasks.base`: a "Ready to start" view, if Bases can express it.

## Spec

1. **The form** (firm). Each link is a quoted wikilink to the task file's name without `.md`. For example: `depends_on: ["[[M6-17-far-agents]]", "[[M6-21-monster-families]]"]`, and `discovered_by: "[[M1-11-tui]]"`, or `null`. A placeholder on a whole milestone links to that milestone's brief by path. Suggestion: `"[[tasks/M7-seats/README]]"`.
2. **One format** (firm). The tools accept only the link form. A link resolves to exactly one task file, and the tools take its `id`. `check-pr` and `index --check` fail on a link that doesn't resolve, naming the file and the link.
3. **IDs everywhere else** (firm). The index's Depends-on column, `ready`'s output, branch names and task IDs in prose stay as IDs.
4. **Renames** (firm). `tasks/README.md` says that renaming a task file means updating the links to it. Obsidian does this when the file is renamed inside it, and the check catches anything missed.
5. **Ready to start** (suggestion). A view of `todo` tasks whose dependencies are all `done`, built from a formula over the links. If Bases can't express it, say so in Notes. `agentkit ready` stays the authority either way. The owner checks the view by hand, since no agent can run Obsidian.

## Acceptance criteria

- [ ] Every `depends_on` and `discovered_by` in `tasks/` is a link, or `[]` or `null`, and every link resolves.
- [x] `go run ./internal/tools/agentkit ready` gives the same output before and after the rewrite.
- [x] `go tool task index` gives the same `INDEX.md` before and after the rewrite.
- [x] A link to a file that doesn't exist makes `go tool task check-pr` fail, with a message naming it.
- [ ] Opened in Obsidian, the graph shows dependency edges between task files (owner, by hand).
- [ ] `go tool task check` passes.

## Out of scope

- Links anywhere else in front matter.
- Renaming task files.

## Notes

- Done in the same setup pull request as O1-01, in the owner's session. A one-off script rewrote 206 task files and wasn't committed.
- **Links resolve in loadTasks,** so `ready`, `check-pr` and `index` all see IDs. A link names a task file by its name, or any file by its path from the repository root. A path link to a milestone brief stands for that milestone's ID, which is how the one placeholder (M4-03.F1's `depends_on`) now reads. An unresolved link stays a link, and `index --check` (run by `check-pr`) names it.
- **The parser also reads block lists** (`depends_on:` then `  - "[[...]]"` lines), which Obsidian writes when a list property is edited there. Without that, an edit in Obsidian would have silently emptied a task's dependencies.
- **One reference stays a plain ID:** M4-03.F1's `discovered_by: M4-03`, since there is no task M4-03 to link to. So the first criterion holds for every other file but isn't ticked.
- **Ready to start:** not added to `tasks/tasks.base`. The Bases docs I could read don't show how to read a linked file's properties in a formula. `agentkit ready` stays the authority.
- **Not run here:** `go tool task check` (see O1-01's Notes). The Obsidian graph is for the owner to check.

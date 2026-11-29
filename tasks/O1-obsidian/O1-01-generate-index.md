---
id: O1-01
title: Generate the task index from front matter
status: done
milestone: O1
kind: debt
depends_on: []
discovered_by: null
size: M
---

# O1-01 · Generate the task index from front matter

## Goal

`tasks/INDEX.md` is written by a command from the task files' front matter and the milestone briefs. Nobody keeps it by hand any more. It can't drift, agents stop editing the same table in every pull request, and a conflict in it is resolved by running the command again.

**Run this in the owner's session.** It changes `Taskfile.yml`, `AGENTS.md` and `.claude/`, which agents can't touch on a `task/` branch.

## Context

- `tasks/INDEX.md`, its layout today:
  - a header;
  - one section per milestone, each with a Brief link, an optional line of notes, and a table (ID, Title, Status, Kind, Size, Depends on) with rows in dependency order;
  - "Later milestones (outlines)";
  - "Post-MVP milestones";
  - the Follow-ups table.
- `tasks/README.md` and `.claude/rules/tasks.md`: today they say to mirror every change into the index.
- The skills that edit the index by hand: `do-task`, `file-followup`, `audit`, `decide`, `plan-milestone`, `triage`, `run-tasks`, `next-tasks` and `optimize`, under `.claude/skills/`.
- `internal/tools/agentkit`: `ready.go` and `checkpr.go` read the index's status column and compare it with the task files. A generated index always agrees, so they can stay as they are.
- AGENTS.md: "Working on a task", steps 1 and 6, and "Follow-up tasks", step 3.
- The task-file parsing in `internal/tools/internal/` (agentkit keeps its own copy).

## Deliverables

- A generator. Suggestion: `internal/tools/taskindex`, run as `go tool task index`.
- Front matter on every milestone brief (`tasks/*/README.md`), giving what the index needs.
- `Taskfile.yml`: an `index` task. `--check` added to `check` and `check-ci`.
- The skills, `.claude/rules/tasks.md`, `tasks/README.md` and AGENTS.md: run the command instead of editing the index.
- `tasks/INDEX.md`, regenerated.

## Spec

1. **The command** (firm). `go tool task index` writes `tasks/INDEX.md`. `go tool task index -- --check` writes nothing, and fails with a short message if the file isn't what the command would write. The output is deterministic: the same files always give the same bytes.
2. **The source** (firm). The tasks come from each task file's front matter. The milestones come from front matter added to each milestone brief: at least its ID, title, place in the order, and an optional line of notes. The task decides how outlines and post-MVP milestones are marked.
3. **The layout** (firm). Keep today's sections and columns.
   - The header says the file is generated, and from what.
   - Rows within a milestone are in dependency order, with ties broken by ID.
   - Follow-ups list the open ones (`proposed`, `todo`, `in-progress`, `blocked`) first, then the rest, each by ID.
   - Links stay relative markdown links.
4. **No hand edits** (firm). Every skill, rule and doc that says to edit or mirror the index now says to run `go tool task index`. That includes AGENTS.md's steps. `tasks/README.md` says that a merge conflict in `INDEX.md` is resolved by taking either side and running the command.
5. **Tests** (firm). None for the generator itself: it's tooling (AGENTS.md, Style, "Tests"). `--check` in CI on the real files is the test.

## Acceptance criteria

- [x] On the commit before this change, `go tool task index` reproduces every row of today's index: the same IDs, titles, statuses, kinds, sizes and dependencies. Notes list what differs (row order, wording lines).
- [x] Change a status in a task file without regenerating, and `go tool task index -- --check` fails. Regenerate, and it passes.
- [x] `check` and `check-ci` run the check.
- [x] `grep -rn "INDEX.md" .claude AGENTS.md tasks/README.md` finds no instruction to edit it by hand.
- [x] `go run ./internal/tools/agentkit ready` still runs, and reports no disagreement.
- [ ] `go tool task check` passes.

## Out of scope

- Dependencies as links: O1-02.
- Drawing dependency graphs into the index.

## Notes

- Done in the setup pull request that made the repository an Obsidian vault, in the owner's session.
- **The generator is `agentkit index`, not a new `internal/tools/taskindex`.** It reuses agentkit's front-matter parser, so there is one parser (AGENTS.md rule 8). `--check` also fails on a `[[wikilink]]` in a markdown body under `docs/`, `ideas/`, `lore/`, `tasks/` and `templates/`, now that `.obsidian/` is ignored and nothing forces Obsidian's link setting. It runs in `check`, `check-ci` and `check-pr`.
- **It regenerates itself,** at the owner's request:
  - the after-edit hook rewrites the index when an agent edits a markdown file under `tasks/`, and tells the agent if it can't, for example because of a broken link;
  - `.githooks/pre-commit` regenerates and stages it in any commit that changes a task file or brief, which covers edits made in Obsidian. `go tool task hooks` turns it on, once per clone.
- **Milestone briefs** got front matter: `milestone`, `title`, `order`, and optionally `note` and `design`. A milestone with no task files is listed as an outline, and one under `post-mvp/` in the post-MVP table.
- **What differs from the hand-kept index:**
  - row order within milestones, now dependency order with ties by ID;
  - the header line;
  - "Open ones come first" in the Follow-ups intro;
  - the O1 section's note, dropped.

  Four rows had drifted from their task files, and the files now win: the titles of C1-06 and C1-09 (single quotes), and the discovered-by of M2-07.F1.F1.F1 and M4-03.F1. M2-12.F1 said `milestone: null`; it's now `unplanned`, as the index had it.
- **Not run here.** The repository's Go 1.27.4 toolchain couldn't be downloaded in this session. agentkit (standard library only) was vetted and its tests passed with Go 1.24.7 in a scratch module, and that build generated and checked the index. `go tool task check` hasn't run, so CI is its first run.

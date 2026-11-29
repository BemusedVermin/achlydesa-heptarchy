---
paths:
  - "tasks/**"
---

# Editing task files

- A task file's front matter is the source of truth. `tasks/INDEX.md` is generated from it and the milestone briefs: after changing either, run `go tool task index`, and never edit the index by hand.
- Statuses are `proposed`, `todo`, `in-progress`, `blocked`, `done` and `obsolete`. Agents set `in-progress`, `blocked` and `done` on their own task, and `proposed` on the follow-ups they file. `todo` and `obsolete` are the owner's, set when triaging (`tasks/README.md`, "How a follow-up is triaged"). The exceptions are triage the owner starts: a triage task he assigned, such as M2-15, or the `/triage` and `/decide` skills run in his session. They set these statuses, and merging their pull request is his approval.
- Quote a title that contains a colon. `depends_on` is a flow list of quoted links to task files by name without `.md`, such as `["[[M2-05-triggers]]", "[[M2-08-act-options-controller]]"]`, or `[]` for none. `discovered_by` is one such link, or `null`. Obsidian resolves no other form in front matter.
- Follow-up IDs are `<parent ID>.F<n>`, numbered from F1 within the parent. Their files go in `tasks/followups/`, and the index lists them. The file-followup skill has the steps.
- When implementing a task, tick a criterion (`- [x]`) only after running the test or command that shows it holds. Don't rewrite the task's Goal, Deliverables, Spec or acceptance criteria to match what you built: record the deviation in Notes.
- `go tool task index -- --check` fails when `INDEX.md` is stale, a front-matter link names nothing, or a markdown body holds a `[[wikilink]]`.

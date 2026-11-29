# O1 · Obsidian

**Goal:** the repository works as an Obsidian vault for tasks, ideas and lore. Each task file's front matter is the only record of the task: the index is generated from it, and dependencies are links, so Obsidian's graph and backlinks show what each task waits on and what waits on it. GitHub, agents and the tools keep working.

The setup pull request already added these:
- the shared vault settings in `.obsidian/app.json`;
- the views in `tasks/tasks.base`;
- the `lore/` and `ideas/` folders, each with a README and a base;
- the note templates in `templates/`.

## Decisions (owner, 2026-11-28)

- The repository is the vault.
- **Links in bodies** stay ordinary relative markdown links, which keeps them backwards compatible. Obsidian is set to write links that way, and its backlinks, graph and link updates on rename all work with them.
- **Links in front matter** are quoted `[[wikilinks]]`, because Obsidian only resolves that form there. It doesn't resolve a link by alias, so a dependency links to the task's file name: `"[[M6-28-golden-and-budget]]"`.
- `tasks/INDEX.md` is generated from the front matter, and nobody edits it by hand.
- Ideas live in `ideas/` and lore in `lore/`, one note per subject.

## Order

**O1-01, then O1-02.** Both run in the owner's session, because they change `Taskfile.yml`, `.claude/` and `internal/tools/agentkit/`, which agents can't touch on a `task/` branch. O1 touches no game code, so it doesn't wait for M6. O1-02 rewrites the front matter of every task file, so run it when no other task's pull request is open.

**Exit criteria:** both tasks are done, nobody edits `INDEX.md` by hand, and every dependency in front matter is a link that resolves.

## Tasks

| ID | Title | Kind | Size | Depends on |
| --- | --- | --- | --- | --- |
| [O1-01](O1-01-generate-index.md) | Generate the task index from front matter | debt | M | none |
| [O1-02](O1-02-dependency-links.md) | Dependencies as links in front matter | debt | M | O1-01 |

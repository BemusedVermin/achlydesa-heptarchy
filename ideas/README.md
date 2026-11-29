# Ideas

The owner's undecided ideas, one per note: a mechanic, a system, a tool, a change of direction. An idea isn't a decision. Agents never build from one: only tasks are work.

## An idea note

Make one from `templates/idea.md` (in Obsidian: **Templates: Insert template**). Name the file in lowercase words joined by hyphens.

| Property | What it holds |
| --- | --- |
| `tags` | `[idea]`, which puts the note in `ideas.base` |
| `status` | `raw`, then `exploring`, and finally `became-task` or `dropped` |
| `area` | A word for what it touches, such as `combat`, `minds`, `world`, `engine` or `tooling` |
| `created` | The date it was written |
| `task` | Once it becomes a task, a quoted link to the task file's name without `.md`, such as `"[[<task file name>]]"` |

Link to tasks, docs and lore from the body with ordinary markdown links.

## From idea to task

Ask Claude to turn an idea into a task. It files the task (`proposed`, or `todo` if you say so), sets the idea's `status` to `became-task`, and links the task in `task`. A dropped idea keeps its note, with a line saying why.

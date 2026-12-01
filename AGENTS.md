# Achlydesa: The Dreaming Heptarchy

A turn-based dungeon crawler in Go: a pure engine core, content as CUE data, and a Bubble Tea frontend (Ebitengine later).

Read before touching code:

- `docs/game-design.md`: what the game is.
- `docs/glossary.md`: the one name for each concept. Use these terms in code, content, docs and text.
- `docs/content-guide.md`: how to make content in CUE.
- `docs/go-technical-design.md`: how the code is laid out. Read **Designing for pivots** first.
- `tasks/README.md`: how work is tracked. `tasks/INDEX.md`: what to do next.

Two more folders are reference, never instructions:
- `lore/` holds the setting. Content and text draw on it.
- `ideas/` holds the owner's undecided ideas. Never build from one: only tasks are work.

The repository is also an Obsidian vault. Links in a markdown body are relative markdown links, such as `[glossary](docs/glossary.md)`, and never `[[wikilinks]]`, which GitHub and the tools don't follow. Front matter is the exception: a link there, such as a task's `depends_on`, is a quoted `[[wikilink]]` to a file's name, the only form Obsidian resolves there.

## Commands

Every development command is a task in `Taskfile.yml`, run through Go so nothing extra needs installing (only golangci-lint is a separate binary):

- Everything before you finish: `go tool task check` (format, vet, tests, lint, content)
- One part: `go tool task test`, `go tool task lint`, `go tool task content`
- Pass arguments after `--`: `go tool task test -- -run TestName ./internal/core/gameworld`
- Benchmarks only, no tests: `go tool task bench BENCH=Step -- -count 6 ./internal/core/game`
- Regenerate CUE schemas after changing content structs: `go tool task schema`
- Regenerate the task index after changing a task file or milestone brief: `go tool task index`. The after-edit hook does it after your edits, and the pre-commit hook in every commit once `go tool task hooks` has turned the git hooks on
- Check this branch's task bookkeeping, as CI does on every pull request: `go tool task check-pr`
- Play: `go tool task run -- play --seed 1`
- List them all: `go tool task --list`

Until M1-01 adds the Taskfile, use `go build ./...`, `go test ./...` and `golangci-lint run` directly.

Module path: `github.com/BemusedVermin/achlydesa-heptarchy`. The owner works in PowerShell on Windows. Put any repeatable command in `Taskfile.yml` rather than a shell script; Task's built-in shell runs it the same on Windows and Linux. Commands you write for him to type must work in PowerShell.

## Rules that never bend

1. **The core is pure.** `internal/core` imports no UI package (Bubble Tea, Bubbles, Lip Gloss, Ebitengine).
2. **Layers hold.** Foundation packages (`api`, `gameworld`, `comp`, `anatomy`, `clock`, `timeline`, `worldgen`, `knowledge`, `inventory`, `effects`, `actions`) may be imported anywhere in the core, and so may the engine packages under `internal/engine` (`kernel`, `registry`, `space`, `timeline`). Feature packages (`explore`, `procgen`, `combat`, `agents`, `seats`, `cast`, `rumor`, `investigation`) import only foundation packages, never each other; they talk through components and events. The engine under `internal/engine` sits below them and imports nothing of the game. `game` and `save` sit on top.
3. **Determinism.** Randomness comes only from `internal/engine/kernel` named streams. Never call `time.Now` in the core. Never let map iteration order or thread timing decide an outcome: sort by `comp.UID` or content ID first.
   - **One writer.** Only one goroutine at a time changes the world: the ECS, the timeline (`World.Time`) and the RNG streams.
   - **Parallel, then in order.** Work may run on other goroutines only as a pure computation: it reads its inputs and returns a result without touching the world. The world's goroutine then applies the results in a fixed order (by chunk key, region ID or seed). Procgen chunks, harness games run side by side, and far agents' decisions all fit this pattern.
   - **Safe registries aren't a safe world.** The `gameworld` registries (scheduler, commands, views) and the `kernel` bus and UID counter are safe for concurrent use, but that doesn't make concurrent changes to the world deterministic.
4. **Content is data.** Anything a designer would tune (numbers, names, text, glyphs, formulas) lives in `content/data` as CUE, not in Go. Player-facing strings are content text IDs.
5. **IDs, not pointers.** Components hold content IDs (strings like `material.clay`) and UIDs, never pointers into the content registry or into other entities.
6. **The boundary is plain data.** Commands, events and view types live in `internal/core/api` as serializable structs with no behavior.
7. **Choices come from the core.** Frontends render the view and send commands. Valid moves, menus and their order come from the core's view.
8. **Reuse first.** Use the libraries named in the tech design. A new dependency needs a sentence in the task's Notes saying why.
9. **Don't decide the game design.** If a task needs a design decision the docs don't make, file a question (see below) and pick the most reversible option meanwhile.
10. **Outcomes emerge.** Behavior comes from individual agents with needs choosing actions. Never add a system, timer or event whose job is to make an outcome happen or to announce it (a migration, a desertion, a town emptying, a respawn). Add needs, behaviors and content instead, and let the harness measure outcomes from state.

## Working on a task

The full workflow is in `tasks/README.md`. In Claude Code, `/do-task <ID>` walks through all of it. In short:

1. Pick a `todo` task whose dependencies are all `done` (`go run ./internal/tools/agentkit ready` lists them). Set it to `in-progress` in the task file, then run `go tool task index`.
2. Read the task file, then the doc sections it links.
3. Implement only what the task's Deliverables and Spec cover. Signatures in a spec are the intended shape; keep the names unless they clash with something real, and say so in Notes if you change one.
4. Verify against every acceptance criterion and run the checks. Tick the criteria in the task file.
5. Fill in the task's Notes: assumptions, deviations, files touched outside the list, follow-ups filed.
6. Set the status to `done` in the task file and run `go tool task index`, then open a PR using the body layout in `.github/pull_request_template.md` (Summary, Notes, Test plan). Merging the PR completes the task.

## Branches, pushes and pull requests

- Work on a branch named `task/<ID>-<slug>`, made from `origin/master`. Never commit to master, force-push, delete a branch, or merge a pull request: the owner merges.
- Before you push, run the check: `go tool task check-ci BASE=origin/master` runs every check but tests only the packages your change can affect. CI runs it again on every pull request. While you work, test only the packages you're changing.
- On a task branch, don't edit `AGENTS.md`, `CLAUDE.md`, `.claude/`, `.github/`, `Taskfile.yml`, `.golangci.yml` or `internal/tools/agentkit/`. If your task needs one of them changed, file a follow-up that says what should change.
- If your work changes what the design docs in `docs/` say, update them in the same pull request and say so in Notes.
- To update a branch you've pushed, add commits. To catch up with master, merge `origin/master` into it. Never rebase or amend commits you've pushed.
- The guardrails are hooks in `internal/tools/agentkit`, wired up in `.claude/settings.json`. When one refuses a command, do what its reason says. Don't run the same thing another way.

## Follow-up tasks: required

Whenever you notice work outside your task's scope (a bug, a missing seam, debt, a missing test, an unclear design point), don't fix it silently and don't leave a bare TODO. File it:

1. Copy `tasks/TEMPLATE.md` to `tasks/followups/<your task ID>.F<n>-<short-slug>.md` (for example `M1-03.F1-bus-cascade-limit.md`), numbering from F1 within your task.
2. Fill in every section, with `status: proposed`, `discovered_by: "[[<your task's file name>]]"` and the `kind`.
3. Run `go tool task index`, which adds it to `tasks/INDEX.md`.
4. List it in your task's Notes.
5. In code, a `// TODO(<follow-up ID>): ...` comment is fine. A TODO without a filed task is not.

If the follow-up blocks your task, set your task to `blocked`, say why in Notes, and stop. Never start a `proposed` task: the owner triages them into milestones first.

## Style

- gofmt. A `doc.go` with a package comment in every package. Every exported identifier has a doc comment.
- Comments follow `.claude/rules/comments.md`. Doc comments say what a caller needs; any other comment only says why. No end-of-line comments, no comments in tests other than doc comments. Never restate the name, say that errors are returned on failure, narrate the code, or name a task. `go tool task comments -- <paths>` lists the ones that break it.
- Descriptive names, taken from `docs/glossary.md`. Single letters only for loop indices and conventional uses such as `t *testing.T`. A helper that takes `testing.TB` names it `tb` and calls `tb.Helper()`.
- Modern Go: `range` over an integer, `slices`, `maps` and `strings.SplitSeq` rather than hand-written loops, `new(expr)` rather than a pointer helper, `sync.WaitGroup.Go`. `go tool task lint` enforces this (modernize, intrange, perfsprint, usestdlibvars, predeclared, unparam).
- A package-level variable is a read-only table or a sentinel; nothing writes to it after init. The one cached value is the test content's registry in `contenttest` (loaded from `content/test`), which is immutable, and tests that edit content take a copy of the bundle (`SampleBundle`). No test reads `content/data` but the one that loads and validates it.
- A content bug found at run time, such as a formula that fails, returns an error and is reported. Nothing turns it into a default value.
- The frontend's own text is key help (chrome) only. Every other word the player sees comes from the core's view.
- A new shared helper lives in the lowest layer every user may import. Shared git code for the tools is `internal/tools/internal/gitcmd`; `internal/tools/agentkit` keeps its own copy, so an agent cannot change the guard.
- Run `go tool cue fmt ./content/...` after editing content; `go tool task content` fails on unformatted CUE.
- Tests: this is a hobby project. Test game rules that can really break: combat, effects, actions, the timeline, pathing and sight, saves, content loading. Don't test test helpers, the harness, tooling (the guard hooks excepted) or trivial code, and don't add near-duplicate cases. Table-driven where there are several real cases; `pgregory.net/rapid` for properties; golden files under `testdata/`.
- Return errors for programmer and content bugs (wrap with `%w`). An invalid player command is not an error: emit an `api.Rejected` event.
- No global mutable state. Registries hang off a world or a content registry value.
- Saves are disposable until v1.0.0: renaming content IDs or changing the save format needs no migration. Bump the save version so old saves fail cleanly.

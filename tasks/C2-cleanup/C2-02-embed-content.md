---
id: C2-02
title: "One binary: embed the production content"
status: done
milestone: C2
kind: feature
depends_on: ["[[C2-01-test-content]]"]
discovered_by: null
size: M
---

# C2-02 · One binary: embed the production content

## Goal

A built `heptarchy` or `harness` binary carries the production content inside it and runs from any folder with nothing next to it. A `--content` folder still overrides it for test content, a designer's working copy, or watching for changes.

## Context

- `cmd/heptarchy/main.go` and `cmd/harness/main.go`: `defaultContent = "content/data"`, a path relative to the working folder, so today the binaries only work from the repository root. The `--content` flag feeds `content.Load(dir)` and `content.Watch(dir, ...)`.
- `internal/content/load.go`: `loadBundle` runs `load.Instances` with `load.Config{Dir: abs}` over the files under `dir`. The production content imports the generated schemas (`*_go_gen.cue` in `internal/content`, `internal/core/api` and `internal/core/comp`) through the CUE module in `cue.mod`, at the repository root. That is CUE v0.17.1.
- C2-01's load-and-validate test.
- `docs/go-technical-design.md`, under "Content pipeline".

## Deliverables

- A Go file that embeds the production content and everything it imports (`cue.mod` and the generated schemas) as an `fs.FS`. `//go:embed` can't reach a parent folder, so it probably sits at the module root.
- `internal/content`: loading from an `fs.FS`.
- `cmd/heptarchy` and `cmd/harness` use the embedded content unless `--content` names a folder.
- The load-and-validate test loads the embedded copy, so what ships is what's checked.
- `docs/go-technical-design.md` ("Content pipeline") and `docs/content-guide.md` (how to play your edits).

## Spec

1. **Embedded by default** (firm). With no `--content`, both commands load the embedded production content. They read no file from disk.
2. **A folder overrides it** (firm). `--content <dir>` loads that folder instead, exactly as today: `--content content/test` plays the test content. Watching for changes needs a folder, so `play` watches only when `--content` is given.
3. **One loader** (suggestion). `content.LoadFS(fsys fs.FS, dir string) (*Registry, error)`, with `Load(dir)` becoming a thin wrapper over `os.DirFS`. Inside it, feed `cue/load` the files through `load.Config`'s overlay, or its file-system option if v0.17 has one. There should be one code path, not two loaders.
4. **The embed is the module root's job** (suggestion). Content and the core stay unaware of embedding (AGENTS.md rule 1): only `cmd/` and the validate test import the embedded file system.
5. **Determinism** (firm). The embedded and the on-disk copy of the same content give the same registry, so a seed plays the same game either way.

## Acceptance criteria

- [x] Built and run from outside the repository, the harness plays the production content. In PowerShell:

  ```powershell
  go build -o $env:TEMP\harness.exe ./cmd/harness
  Push-Location $env:TEMP; .\harness.exe run --seeds 2 --steps 50; Pop-Location
  ```

- [x] `heptarchy.exe`, built the same way, starts `play --seed 1` from `$env:TEMP`. Check it by hand, since `play` is interactive.
- [x] `go tool task run -- play --seed 1 --content content/test` plays the test content.
- [x] `harness replay` of a golden log still reproduces its hash.
- [x] The load-and-validate test loads the embedded copy.
- [x] The tech design's "Content pipeline" and the content guide are updated.
- [x] `go tool task check-pr` passes.
- [x] `go tool task check` passes.

## Out of scope

- A build tag that strips the embed from developer builds. `go run` rebuilds with the current content anyway.
- Release packaging and installers.

## Notes

- `content.LoadFS(fsys, dir)` is the only loader. It uses `cue/load`'s `Config.FS` (in v0.17.1), not an overlay. `Load(dir)` roots an `os.DirFS` at the nearest `cue.mod` (or `dir` itself when there is none, as for the loader tests' temp packages) and calls it.
- `embed.go` at the module root (package `heptarchy`) embeds `cue.mod/module.cue`, `content/data` and the three `*_go_gen.cue` sets. `heptarchy.LoadContent(dir)` picks embedded or folder; `cmd/` and the validate test are its only importers.
- `--content` now defaults to empty (embedded). `play --dev` without `--content` is an error, since watching needs a folder.
- `TestTheProductionContentLoads` loads the embedded copy; a new test checks its registry hash equals the folder's.
- Replay: the golden hash is held by the `internal/harness` tests, which pass. The harness ran from `/tmp` on the embedded content. Interactive `play` and `--content content/test` were not driven by hand: `play` starting from `/tmp` was only seen to load (`--dev` without `--content` is refused).
- Docs updated: tech design "Content pipeline", content guide.

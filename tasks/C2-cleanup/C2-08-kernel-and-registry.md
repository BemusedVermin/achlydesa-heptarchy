---
id: C2-08
title: The kernel and the registry
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-03-pin-behavior-and-benchmark]]", "[[C2-04-map-and-propose]]"]
discovered_by: "[[C2-04-map-and-propose]]"
size: L
renames: [sim.World=gameworld.World, sim.Bus=kernel.Bus, sim.Subscribe=kernel.Subscribe, rng.Streams=kernel.Streams, rng.Generator=kernel.Stream, rng.New=kernel.NewStreams, rng.NewGenerator=kernel.NewStream]
---

# C2-08 · The kernel and the registry

## Goal

Create `internal/engine` with its two lowest components. `kernel` holds the world handle, UIDs, named streams, the event bus and the shared plain types. `registry` holds the content loader and compiler. The game keeps its paths through aliases and facades, so nothing above them changes.

## Context

- The [proposal](proposal.md), parts 3 to 5, and the rows of parts 9 and 10 that name this task.
- `internal/core/sim`, `internal/core/rng`, the plain types in `internal/core/api`, and `internal/content`.
- C1's rename practice (`tasks/C1-cleanup/README.md`): `gopls rename`, and a `renames:` list in front matter.

## Deliverables

- `internal/engine/kernel`: the world handle, bus, streams and plain types, with their tests, moved from `sim` and `rng`.
- `internal/engine/registry`: the loader, compiler and schema types moved from `internal/content`.
- `internal/core/api`: type aliases to the kernel's plain types.
- `internal/content`: `Registry`, `Load` and `LoadFS` as facades over `registry`.
- `internal/engine/imports_test.go`: fails if a package under `internal/engine` imports `internal/core`, `internal/content`, `internal/frontend` or `internal/harness`. `.golangci.yml` is protected, so depguard takes this over in C2-25.

## Spec

- The kernel API in the proposal's part 5.2 (firm), except that `Emit` may stay `Publish` until C2-15 moves events to declared kinds.
- `sim.World` keeps its exported fields for now, through `kernel.World`, so the feature packages change only their imports. Later tasks take each field away as its owner arrives: `Map` in C2-09, `Now` in C2-12.
- The registry interns no names yet: that is C2-13. This task only moves code.

## Acceptance criteria

- [x] `go list ./internal/engine/...` lists `kernel` and `registry`, and `internal/engine/imports_test.go` passes.
- [x] `internal/core/sim` and `internal/core/rng` are gone.
- [x] No file of a C2-03 game-level test changed: `git diff --name-only origin/master...HEAD` lists none of them.
- [x] Every golden is unchanged.
- [x] The C2-03 benchmarks are no more than 10% slower than before this task: the median of `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness`, before and after on the same machine, with both sets of numbers in Notes. A task the proposal's cost model (part 8.8) says a later task wins back names that task in Notes instead.
- [x] `go tool task check-pr` and `go tool task check` pass.

## Out of scope

- Interning names as dense indices: C2-13.

## Notes

Triaged 2026-11-29: todo, because the owner accepted the C2-04 proposal's implementation tasks.

**Deviation: the world handle is split, and the rest of `sim` is `internal/core/gameworld`** (the owner should check this one). The spec asks for `kernel.World` to keep every exported field of `sim.World`, but those fields hold `*hexmap.Map`, `*content.Registry`, `*api.Codec` and spawning state built on `comp`, and the kernel may import none of them (the imports test, and the registry depends on the kernel, so the kernel can't hold the registry either). So:

- `kernel.World` is the engine's handle: the UID counter and the named streams (`NewWorld`, `NewUID`, `NextUID`, `SetNextUID`, `Stream`).
- `gameworld.World` embeds `*kernel.World` and keeps every other field of `sim.World` (`ECS`, `Bus`, `Systems`, `Commands`, `Views`, `Codec`, `Map`, `Content`, `Now`, `ExportCount`, `NextExportDay`) and the spawning methods, so callers changed only their imports: `sim.X` became `gameworld.X`. `gameworld` also holds the scheduler, the command and view registries, spawning and `NameOf`, which the move table gives to C2-12, C2-13 and C2-22. `internal/core/sim` is gone, but its contents mostly moved under a new name; each later task takes its part out.
- The bus is generic over the world it hands subscribers, `kernel.Bus[W]`, so its handlers still get `*gameworld.World`. `sim.Subscribe` is `kernel.Subscribe`. `Publish` stays (the spec allows it until C2-15). `MaxCascade` moved with it.
- The `renames:` front matter now lists the renames as made.

**The registry.** Every file of `internal/content` but `doc.go` and `production_test.go` moved to `internal/engine/registry`, with `api` types read as `kernel` types. `internal/content/registry.go` aliases every exported type and constant and wraps every exported function, so the game, `contenttest` and the C2-03 tests compile unchanged. Error messages keep their `content:` prefix. `production_test.go` stays in `content`: it imports `game` and the module root, which the engine must not.

**Plain types.** `UID`, `ContentID`, `Hex`, `Text`, `Dir` (with its constants), `Cell`, `Fact`, `Params` and `Event` are defined in `kernel/types.go` and aliased in `api`. `KnowledgeTextID` moved with `Fact`, and `api` wraps it. The registry used three `hexmap` functions (`Distance`, `FromOffsetOddR`, `ToOffsetOddR`). They now live in `kernel/hex.go`, and `hexmap` keeps its names as one-line wrappers.

**`comp.Grant` and `comp.Appearance`.** The registry used both. `Grant` is now `registry.Grant`, and `comp.Grant` aliases it. `Appearance` is a component, and ark-serde writes a component's Go type name into saves, so aliasing it would have changed every save and hash. So the registry has its own `Appearance`, and the two places that copy one into a body convert it (`gameworld/spawn.go`, `combat/effects.go`). No save changed: every game-level test and golden passes as it was.

**Schemas.** Regenerated with `cue get go --local ./internal/engine/kernel ./internal/engine/registry ./internal/core/api ./internal/core/comp ./internal/content` and `cuefix`. The `content` CUE package is now a set of aliases to `registry`'s definitions, so no content file changed its import. `embed.go` embeds the kernel and registry schemas too. `Taskfile.yml`'s `schema` task doesn't list the two new packages yet (protected): C2-08.F1.

**Protected config.** `.golangci.yml` still names `internal/core/rng` as the one home of `math/rand`, and `internal/content/compile.go` as the one place `expr.Compile` may run. I added one scoped `nolint` for each (the import block of `kernel/streams.go`, the call in `registry/compile.go`), each with a `TODO(C2-08.F1)`. C2-08.F1 also covers the Taskfile, AGENTS.md (the foundation list still names `sim` and `rng`) and `.claude/rules`.

**Tests moved** with their code: the rng and bus tests to `kernel` (the bus tests on a small test world), a new UID test in `kernel` replacing the UID half of `sim`'s concurrency test, the content tests to `registry` (paths one level deeper), and the rest of `sim`'s tests to `gameworld`. `internal/engine/imports_test.go` parses every Go file under `internal/engine`, tests included.

**Docs.** `docs/go-technical-design.md` (the tree, the package table, the layer rule and the content pipeline), `docs/glossary.md` (`sim.` to `gameworld.`) and `docs/content-guide.md` (the schema and env paths) now name the new packages. C2-24 rewrites them in full.

**Files outside the Deliverables:** `internal/core/gameworld/` (from `sim`), `internal/core/comp/comp.go`, `internal/core/hexmap/offset.go` and `sight.go`, `internal/core/combat/effects.go`, `embed.go`, every `*_go_gen.cue` under `internal/`, the three docs, and the import lines of about 120 files that used `sim` or `rng`. None of the C2-03 game-level tests, and no golden, changed.

**Checks.** I ran `go tool task check-ci BASE=origin/master` rather than `check`: every package imports `api`, so it tested every package, plus lint, content and the index.

**Follow-ups filed:** C2-08.F1 (point the protected config at the kernel and the registry).

**Benchmarks.** `go test -run '^$' -bench . -benchmem -count 6 -timeout 180m ./internal/core/game ./internal/harness` (what `go tool task bench` runs), before on `origin/master` and after on this branch, one after the other on the same otherwise idle machine. CPU: Intel(R) Xeon(R) Processor @ 2.30GHz, 4 threads, linux/amd64. Medians:

| Benchmark | Before | After | Change |
| --- | --- | --- | --- |
| `BenchmarkNewGame` | 8.43 s | 8.72 s | +3.5% |
| `BenchmarkStep/explore` | 65.9 ms | 68.4 ms | +3.9% |
| `BenchmarkStep/combat` | 166.2 ms | 171.8 ms | +3.4% |
| `BenchmarkExplore` | 14.24 s | 14.67 s | +3.0% |
| `BenchmarkHarnessGame` | 22.85 s | 22.90 s | +0.2% |
| `BenchmarkHarnessRun` | 48.10 s | 48.24 s | +0.3% |

Every one is within 10%. Allocations are unchanged; the 3 to 4% on the single-game benchmarks is within the run-to-run spread C2-03 recorded.

Before:

```
BenchmarkNewGame-4         8518185873 ns/op     5543922888 B/op    37135320 allocs/op
BenchmarkNewGame-4         8327843786 ns/op     5543594320 B/op    37135148 allocs/op
BenchmarkNewGame-4         8391974794 ns/op     5544156664 B/op    37135163 allocs/op
BenchmarkNewGame-4         8458370084 ns/op     5543875720 B/op    37135113 allocs/op
BenchmarkNewGame-4         7916402709 ns/op     5543875688 B/op    37135120 allocs/op
BenchmarkNewGame-4         8626558182 ns/op     5543873416 B/op    37135082 allocs/op
BenchmarkStep/explore-4      69172010 ns/op       39476102 B/op      740880 allocs/op
BenchmarkStep/explore-4      62235716 ns/op       35668693 B/op      666914 allocs/op
BenchmarkStep/explore-4      96406106 ns/op       51050170 B/op      973633 allocs/op
BenchmarkStep/explore-4      66204931 ns/op       38003834 B/op      712174 allocs/op
BenchmarkStep/explore-4      47635257 ns/op       30873532 B/op      576442 allocs/op
BenchmarkStep/explore-4      65560150 ns/op       37333996 B/op      699157 allocs/op
BenchmarkStep/combat-4      174501897 ns/op       93423759 B/op     1599226 allocs/op
BenchmarkStep/combat-4      167030399 ns/op       93423716 B/op     1599226 allocs/op
BenchmarkStep/combat-4      171122704 ns/op       93423659 B/op     1599225 allocs/op
BenchmarkStep/combat-4      164580595 ns/op       93423704 B/op     1599226 allocs/op
BenchmarkStep/combat-4      163418614 ns/op       85845252 B/op     1440770 allocs/op
BenchmarkStep/combat-4      165364578 ns/op       93424759 B/op     1599227 allocs/op
BenchmarkExplore-4        14322687996 ns/op     1965800112 B/op    29021521 allocs/op
BenchmarkExplore-4        13870438480 ns/op     1965802640 B/op    29021563 allocs/op
BenchmarkExplore-4        14410610450 ns/op     1965799464 B/op    29021529 allocs/op
BenchmarkExplore-4        14164373900 ns/op     1965804448 B/op    29021575 allocs/op
BenchmarkExplore-4        14770784898 ns/op     1965799800 B/op    29021523 allocs/op
BenchmarkExplore-4        14068134705 ns/op     1965802624 B/op    29021570 allocs/op
BenchmarkHarnessGame-4    22458701228 ns/op     7833485592 B/op    68254610 allocs/op
BenchmarkHarnessGame-4    22427384642 ns/op     7832722104 B/op    68250262 allocs/op
BenchmarkHarnessGame-4    22977633565 ns/op     7843475680 B/op    68250207 allocs/op
BenchmarkHarnessGame-4    22724179391 ns/op     7843592496 B/op    68250215 allocs/op
BenchmarkHarnessGame-4    23223427019 ns/op     7843552912 B/op    68250231 allocs/op
BenchmarkHarnessGame-4    23643349772 ns/op     7843377640 B/op    68250244 allocs/op
BenchmarkHarnessRun-4     48318817274 ns/op    31488926816 B/op   279363328 allocs/op
BenchmarkHarnessRun-4     47845759450 ns/op    31477501192 B/op   279362842 allocs/op
BenchmarkHarnessRun-4     47894483222 ns/op    31488561280 B/op   279363031 allocs/op
BenchmarkHarnessRun-4     48295675025 ns/op    31467310800 B/op   279362950 allocs/op
BenchmarkHarnessRun-4     49352614128 ns/op    31499261656 B/op   279363109 allocs/op
BenchmarkHarnessRun-4     47688969006 ns/op    31488542616 B/op   279363023 allocs/op
```

After:

```
BenchmarkNewGame-4         8281397073 ns/op     5543662160 B/op    37135305 allocs/op
BenchmarkNewGame-4         8701853654 ns/op     5543543848 B/op    37135138 allocs/op
BenchmarkNewGame-4         8248834474 ns/op     5544104880 B/op    37135134 allocs/op
BenchmarkNewGame-4         8942296699 ns/op     5543885968 B/op    37135132 allocs/op
BenchmarkNewGame-4         9399288110 ns/op     5543793768 B/op    37135134 allocs/op
BenchmarkNewGame-4         8730717720 ns/op     5543881624 B/op    37135113 allocs/op
BenchmarkStep/explore-4      67771378 ns/op       37617525 B/op      704546 allocs/op
BenchmarkStep/explore-4      64746276 ns/op       35668673 B/op      666913 allocs/op
BenchmarkStep/explore-4      72434502 ns/op       39527693 B/op      740882 allocs/op
BenchmarkStep/explore-4      69118131 ns/op       39299849 B/op      737140 allocs/op
BenchmarkStep/explore-4      93434448 ns/op       51140588 B/op      975378 allocs/op
BenchmarkStep/explore-4      64578870 ns/op       37678299 B/op      705571 allocs/op
BenchmarkStep/combat-4      171066915 ns/op       89747136 B/op     1527024 allocs/op
BenchmarkStep/combat-4      169677567 ns/op       96025061 B/op     1644115 allocs/op
BenchmarkStep/combat-4      175105908 ns/op       93423725 B/op     1599226 allocs/op
BenchmarkStep/combat-4      173162476 ns/op       93423690 B/op     1599225 allocs/op
BenchmarkStep/combat-4      172521037 ns/op       93423728 B/op     1599226 allocs/op
BenchmarkStep/combat-4      166126216 ns/op       93423712 B/op     1599226 allocs/op
BenchmarkExplore-4        14239424240 ns/op     1965801888 B/op    29021554 allocs/op
BenchmarkExplore-4        14894070150 ns/op     1965802888 B/op    29021570 allocs/op
BenchmarkExplore-4        14548863289 ns/op     1965802112 B/op    29021560 allocs/op
BenchmarkExplore-4        14787529614 ns/op     1965801144 B/op    29021541 allocs/op
BenchmarkExplore-4        14190961361 ns/op     1965801672 B/op    29021555 allocs/op
BenchmarkExplore-4        14849578619 ns/op     1965799360 B/op    29021533 allocs/op
BenchmarkHarnessGame-4    22787724833 ns/op     7832967080 B/op    68254654 allocs/op
BenchmarkHarnessGame-4    22351483744 ns/op     7832779600 B/op    68250181 allocs/op
BenchmarkHarnessGame-4    22976678028 ns/op     7832973616 B/op    68250182 allocs/op
BenchmarkHarnessGame-4    23215123844 ns/op     7843337824 B/op    68250235 allocs/op
BenchmarkHarnessGame-4    23552727758 ns/op     7832611584 B/op    68250145 allocs/op
BenchmarkHarnessGame-4    22833034113 ns/op     7843506560 B/op    68250183 allocs/op
BenchmarkHarnessRun-4     48646564525 ns/op    31488610128 B/op   279363398 allocs/op
BenchmarkHarnessRun-4     48490257732 ns/op    31488149816 B/op   279363027 allocs/op
BenchmarkHarnessRun-4     47821981882 ns/op    31478064832 B/op   279362931 allocs/op
BenchmarkHarnessRun-4     47995885928 ns/op    31488573200 B/op   279362801 allocs/op
BenchmarkHarnessRun-4     48577429954 ns/op    31457633840 B/op   279362882 allocs/op
BenchmarkHarnessRun-4     47607223793 ns/op    31478095792 B/op   279362865 allocs/op
```

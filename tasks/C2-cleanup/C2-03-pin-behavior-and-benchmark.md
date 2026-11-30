---
id: C2-03
title: Pin every behavior with a game-level test, and benchmark the slow paths
status: done
milestone: C2
kind: debt
depends_on: ["[[C2-02-embed-content]]"]
discovered_by: null
size: L
---

# C2-03 · Pin every behavior with a game-level test, and benchmark the slow paths

## Goal

Before the refactor moves packages around, every behavior the game has today gets a test that drives the game from the outside: commands in through `game.Game.Apply`, events and views out. The refactor can then change everything underneath without touching those tests, and a broken behavior shows up as a failing test. This task also adds benchmarks for the three paths to speed up (a game step, building the world, and harness runs), so the refactor can show it made nothing slower and `/optimize` has something to measure.

## Context

- `docs/game-design.md`, section by section: what the game is meant to do. The code is what it does today.
- `internal/core/game`: `New`, `Apply`, `View`, `Hash`, `Replay`. `internal/core/game/gametest`: `Start` and `Reload`. `internal/harness`: `Step`, `Play`, `Run`, the random policy, and the replay goldens.
- The test content from C2-01, and the embedded production content from C2-02.
- AGENTS.md, Style, "Tests": this is a hobby project, so test the rules that can really break and add no near-duplicates.
- The two benchmarks that exist today: `internal/core/agents/sense_test.go` and `internal/core/hexmap/sight_test.go`.
- `go tool task bench`.

## Deliverables

- `tasks/C2-cleanup/coverage.md`: the coverage map.
- New game-level tests (`_test.go`) in `internal/core/game` and `internal/harness`, with goldens under `testdata/` where output is large.
- Additions to `content/test` that those tests need.
- Benchmarks (`_test.go`) in `internal/core/game` and `internal/harness`.

## Spec

1. **The coverage map** (firm). `coverage.md` has one row per behavior the code implements today, grouped by the `game-design.md` section it comes from. That covers exploration (steps, climbing, drops and the fall injury, sight and memory, the plan view, reachability), combat (forms, types, timing, lethality, grafts, crawling parts, being downed and the wipe), actions and the action menu, the pack, the timeline and turns, minds (drives, goals, both planners, far agents, hearsay, fleeing and engaging), towns and residents, hiring and recruits, procgen (chunks, regions, settlements, the populated deep), saves, replay, and the frontend's plan view. Each row has these columns:
   - the behavior;
   - its doc section;
   - the tests that pin it, as file and test name;
   - whether one of them is game-level.
2. **What "game-level" means** (firm). A test is game-level when it imports only `game`, `game/gametest`, `api`, `content`, `content/contenttest` and `harness`, and no feature or foundation package. Package-level tests stay. They move with their packages, and the refactor may rewrite them. Game-level tests must not need to change.
3. **Fill the gaps** (firm). Every behavior with no game-level test gets one. Prefer one test per behavior, table-driven where several real cases exist, with a golden for large output. Edge cases stay in the package tests. Every test runs on the test content. Add to `content/test` what a test needs, and never read `content/data`.
4. **Benchmarks** (firm). They run on the embedded production content, because they measure the game players get. A benchmark never fails, so tuning production values breaks nothing. This is the one place besides C2-01's validate test where code under test loads production content. Use `b.Loop`. Put them in `game` and `harness`, where they survive the refactor. Suggested names:
   - `BenchmarkStep/explore` and `BenchmarkStep/combat`: one player step at a fixed seed, after enough warm-up steps that the deep is populated and far agents run. The second is with an encounter under way.
   - `BenchmarkNewGame`: starting a game at a fixed seed, which builds and populates the world.
   - `BenchmarkExplore`: the party walking across several chunk boundaries, so new chunks are built.
   - `BenchmarkHarnessGame`: one headless game of a fixed number of steps. `BenchmarkHarnessRun` runs several games side by side.
5. **The baseline** (firm). Run `go tool task bench BENCH=. -- -count 6 ./internal/core/game ./internal/harness` and put the output in Notes, with the CPU line. The refactor tasks compare against runs on their own machine, so this is a reference, not a gate.
6. **Code stays as it is** (firm). This task changes only `_test.go` files, `testdata/`, `content/test/` and `tasks/`. If a behavior is broken, file a follow-up and pin the current behavior with a test named to say so.

## Acceptance criteria

- [x] `coverage.md` lists every behavior, and each row names at least one game-level test.
- [x] No new test imports a package outside the game-level list (check the import blocks).
- [x] No new test reads `content/data`.
- [x] `go tool task bench BENCH=. -- ./internal/core/game ./internal/harness` runs every new benchmark, and the baseline is in Notes.
- [ ] `git diff --name-only origin/master...HEAD` lists only `_test.go` files, `testdata/`, `content/test/` and `tasks/`.
- [x] `go tool task check-pr` passes.
- [x] `go tool task check` passes.

## Out of scope

- Fixing behavior the tests show is broken: file a follow-up.
- Speeding anything up: `/optimize`, after C2.
- Deleting or merging the existing package tests: the refactor tasks do that as their packages move.

## Notes

**The tests.** 71 new game-level tests in `internal/core/game/*_behavior_test.go` and `internal/harness/run_test.go`; every row of [coverage.md](coverage.md) names at least one. They drive the game only through commands, events and views: `scene_test.go` holds the helpers (a `scene` wrapping the game, an `arena` content edit that replaces every place with one room drawn in the test, and goldens). Every scene is set up by editing a copy of the test content's bundle, so `content/test` needed no additions, and no golden of another package changed. Goldens: `internal/core/game/testdata/plan_view.txt` (the plan view on the descent) and `internal/harness/testdata/run.golden` (a two-seed run).

**What the refactor must keep for these tests to pass unchanged** (assumptions, worth the owner's eye):

- `gametest.New` and `Reload`, `game.Load`, `Replay`, `SwapContent`, `Hash`, `History`, `Codec`, and `Game.PositionOf`. The minds and world tests read positions through `PositionOf(uid).At.Hex` and `.At.Depth`, the one place they lean on a `comp` type's shape. A refactor that changes `PositionOf`'s result keeps the fields or adds an `api` view of positions.
- `api.PlanMade` with `agents.trace_plans` (content). The minds tests read goals and steps from it, since a windup-0 action such as a take or a consume publishes no event.
- The test content's IDs, names and numbers the scenes use (templates, the descent, `drive.*`, option ID shapes such as `step/e`, `consume/item.lake_water`, `graft/<piece>/<uid>`).

**Bugs found, and fixed here.** The tests found four bugs. The owner asked for their fixes in this pull request, which departs from spec 6 ("code stays as it is"). Each follow-up is done, its Notes say how, and its test now checks the fixed behavior:

- C2-03.F1: a graft acting on its own cut its host's ally. `act_alone` (`internal/core/combat/graft.go`) now aims only at the host's foes. This narrows M2-09's "either side". It is the most reversible choice, one condition to drop, and **the owner should confirm it**. `docs/game-design.md`, Grafts, says so. It also fixes the grafted guard that never walked off: the graft had downed the Reaper, and the guard, then leading, could not quit.
- C2-03.F2: a GOAP mind planned a drink and never walked. GOAP steps carried no target. `goap.Plan` now binds them as HTN does (`internal/core/agents/goap.go`, test in `goap_test.go`).
- C2-03.F3: an export failed whenever the party's pocket walled in another place's opening. The pocket's fixed layer now leaves such openings out (`internal/core/explore/export.go`).
- C2-03.F4: no recipe met `goal.flee`, so a terrified creature froze. `recipe.flee` is now in `recipes/fight.cue` of both content sets.

The criterion on `git diff --name-only` held until these fixes, and is unticked because the owner asked for code changes here.

None of the fixes is on a hot path (an extra target lookup per GOAP plan, a filter on a graft's rare autonomous swing, an export's opening list, one recipe), so the benchmarks were not run again. Files touched outside the Deliverables for the fixes: `internal/core/combat/graft.go`, `internal/core/agents/goap.go` and `goap_test.go`, `internal/core/explore/export.go`, `content/data/recipes/fight.cue`, `docs/game-design.md`.

**Rows I could not pin as directly as the package tests do,** and pinned through a wider outcome instead (coverage.md says which): chunk loading and unloading (a benchmark walks over chunk boundaries, and the same-seed test covers rebuilding), decay (an export runs it), reservations (the town scene where haulers and a resident share the water), a remnant seeking old ground (remnants live on in the populated deep). The package tests keep the edge cases.

**Benchmarks** run on the embedded production content through `heptarchy.LoadContent("")`, so `bench_test.go` in both packages imports the module root. That is the one import outside the game-level list, and the spec asks for it. They are heavy on production content: `game.New` takes about 9 s, and `BenchmarkStep/combat` plays the random policy until an alert (about 150 steps at seed 1) before it measures. With `-count 6` the run needs more than go test's default 10-minute timeout, so I passed `-timeout 180m`. `BenchmarkHarnessRun` plays four games on goroutines, each its own world; they share only the immutable registry.

**Helpers the tests leave behind**: `unknownCommand` and friends in the older `game_test.go` are not used by the new tests, so the refactor may rewrite those files freely.

**Test time.** The new tests add about 12 s to `internal/core/game` on this machine. Two run past a second: TestTheAlertEndsAfterTheCalmSpellAndOnlyAnAlertsModeIsUndone (the hall's world for a calm spell, twice) and the haulers' case of TestAResidentDrinksFromTheCisternHaulersFillAndGoesToTheLakeWhenNobodyDoes (a day of hauling before the resident is thirsty). Both need that much game time to show the behavior. The fight-policy harness test I tried took 6 s and only tested the harness, so I dropped it.

**Follow-ups filed:** C2-03.F1, C2-03.F2, C2-03.F3, C2-03.F4, all done here.

**Baseline** (`go tool task bench BENCH=. -- -count 6 -timeout 180m ./internal/core/game ./internal/harness`, on a machine otherwise near idle). CPU: Intel(R) Xeon(R) Processor @ 2.30GHz, 4 threads, linux/amd64. `BenchmarkExplore` is 24 steps an op; the harness benchmarks are 20 steps a game, including `game.New`.

```
pkg: github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game
cpu: Intel(R) Xeon(R) Processor @ 2.30GHz
BenchmarkNewGame-4              1   9669923281 ns/op   5543667232 B/op   37135313 allocs/op
BenchmarkNewGame-4              1   9302384052 ns/op   5543860480 B/op   37135171 allocs/op
BenchmarkNewGame-4              1   9408195856 ns/op   5544139520 B/op   37135140 allocs/op
BenchmarkNewGame-4              1   9056752140 ns/op   5543875752 B/op   37135119 allocs/op
BenchmarkNewGame-4              1   8969917210 ns/op   5543584272 B/op   37135142 allocs/op
BenchmarkNewGame-4              1   9097411534 ns/op   5543531456 B/op   37135078 allocs/op
BenchmarkStep/explore-4        88     73297888 ns/op     39155635 B/op     734809 allocs/op
BenchmarkStep/explore-4        84     75536978 ns/op     39527741 B/op     740882 allocs/op
BenchmarkStep/explore-4        79     68881328 ns/op     36549149 B/op     683716 allocs/op
BenchmarkStep/explore-4        78     69116276 ns/op     36892704 B/op     690657 allocs/op
BenchmarkStep/explore-4        91     81712545 ns/op     43853204 B/op     829642 allocs/op
BenchmarkStep/explore-4        97    102425745 ns/op     51050156 B/op     973633 allocs/op
BenchmarkStep/combat-4         94    189777552 ns/op    107185334 B/op    1867240 allocs/op
BenchmarkStep/combat-4         94    195887581 ns/op    107185276 B/op    1867239 allocs/op
BenchmarkStep/combat-4         91    178120969 ns/op     99410466 B/op    1721373 allocs/op
BenchmarkStep/combat-4         88    183882052 ns/op    101211227 B/op    1752499 allocs/op
BenchmarkStep/combat-4         72    161524498 ns/op     96687048 B/op    1661958 allocs/op
BenchmarkStep/combat-4         90    170792290 ns/op    100464371 B/op    1740092 allocs/op
BenchmarkExplore-4              1  14625163623 ns/op   1965802872 B/op   29021576 allocs/op
BenchmarkExplore-4              1  14258254078 ns/op   1965800720 B/op   29021525 allocs/op
BenchmarkExplore-4              1  14597995028 ns/op   1965800584 B/op   29021538 allocs/op
BenchmarkExplore-4              1  14228732012 ns/op   1965800080 B/op   29021519 allocs/op
BenchmarkExplore-4              1  14802369923 ns/op   1965803160 B/op   29021566 allocs/op
BenchmarkExplore-4              1  14270042073 ns/op   1965802336 B/op   29021553 allocs/op
ok   github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game   760.026s

pkg: github.com/BemusedVermin/achlydesa-heptarchy/internal/harness
BenchmarkHarnessGame-4          1  22031413881 ns/op   7833015024 B/op   68254676 allocs/op
BenchmarkHarnessGame-4          1  23096679560 ns/op   7832796088 B/op   68250191 allocs/op
BenchmarkHarnessGame-4          1  23356428285 ns/op   7843298064 B/op   68250274 allocs/op
BenchmarkHarnessGame-4          1  22984316070 ns/op   7832440976 B/op   68250229 allocs/op
BenchmarkHarnessGame-4          1  22883283340 ns/op   7832436816 B/op   68250202 allocs/op
BenchmarkHarnessGame-4          1  22658023863 ns/op   7843329032 B/op   68250206 allocs/op
BenchmarkHarnessRun-4           1  47062518168 ns/op  31488642776 B/op  279363541 allocs/op
BenchmarkHarnessRun-4           1  46888421445 ns/op  31457546816 B/op  279362905 allocs/op
BenchmarkHarnessRun-4           1  47353100001 ns/op  31488052536 B/op  279362725 allocs/op
BenchmarkHarnessRun-4           1  48064847237 ns/op  31488841240 B/op  279363010 allocs/op
BenchmarkHarnessRun-4           1  48105756837 ns/op  31488230472 B/op  279362868 allocs/op
BenchmarkHarnessRun-4           1  48521057483 ns/op  31487884120 B/op  279363058 allocs/op
ok   github.com/BemusedVermin/achlydesa-heptarchy/internal/harness   423.761s
```

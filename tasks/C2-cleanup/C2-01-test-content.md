---
id: C2-01
title: Test content apart from production content
status: done
milestone: C2
kind: debt
depends_on: ["[[M6-27-exotic-recruits]]", "[[M6-28-golden-and-budget]]", "[[M1-11.F2-height-glyphs-drop-prompt]]"]
discovered_by: null
size: L
---

# C2-01 · Test content apart from production content

## Goal

Tests and goldens run on test content of their own, in `content/test`. The production content in `content/data` is what the game ships. Tuning a production value then breaks no test and changes no golden. Today every test plays the real content through `contenttest.Fixture`, and that has been a big source of churn.

## Context

- `internal/content/contenttest/contenttest.go`. `Sample` and `SampleBundle` load `content/data`, and `Fixture` shrinks its world and moves the three test places side by side. `Full` loads the real world, and only `internal/core/game/large_world_test.go` calls it.
- The test places live in the production content today: `content/data/places/test_hall.cue`, `test_descent.cue` and `test_den.cue`.
- The goldens live in `internal/core/combat/testdata`, `internal/core/game/testdata`, `internal/core/worldgen/testdata`, `internal/frontend/tui/testdata` and `internal/harness/testdata`.
- `docs/content-guide.md`, and `docs/go-technical-design.md` under "Content pipeline" and under "Harness and testing", "Tests".
- AGENTS.md, Style: the cached sample registry and `SampleBundle`.
- `go tool task content` runs `cue vet ./content/...` and `cue fmt --check ./content/...`, so it already covers a new folder under `content/`.

## Deliverables

- `content/test/`: the test content, a complete bundle that `content.Load` accepts.
- `content/data/places/`: the three test places move out.
- `internal/content/contenttest/`: `Sample` and `SampleBundle` load `content/test`. `Fixture` goes away.
- One test that loads and validates `content/data`.
- Every test that plays production content today moves to the test content.
- Every golden, regenerated on the test content.
- `docs/content-guide.md`, `docs/go-technical-design.md` and `docs/glossary.md`.

## Spec

1. **Two content sets, one schema** (firm). Production content is `content/data`, and test content is `content/test`. They share the generated schema and the content kinds, and each is a complete bundle on its own.
2. **The test content stands alone** (firm). It doesn't import production files or take values from them. It holds only what the tests need: a small world, the test places, and the materials, bodies, forms, terrains, items, actions, text and so on that the tests use, with values chosen for the tests. IDs may match production IDs where a test reads better that way (suggestion), but the values belong to the test set.
3. **The test world is the fixture** (firm). The test content defines the small world and places the test places directly, so `Fixture` is no longer needed. `Sample` and `SampleBundle` keep their contract: `Sample` returns one cached, read-only registry, and `SampleBundle` returns a copy a test may edit.
4. **Tests only load and validate the production content** (firm, owner decision 2026-11-27). Exactly one test loads `content/data`, with `content.Load`, which compiles formulas and checks references. It fails only on a load or validation error.
5. **Production-content tests move** (firm). Every test that plays the production content today moves onto the test content, for example `large_world_test.go` and the step budget from M6-28. If what it checks is production tuning, it becomes a benchmark instead, or is dropped. Notes list each one and where it went.
6. **Goldens** (firm). Regenerate every golden on the test content. This pull request changes goldens, and that is expected. After it, changing a production value changes no golden.
7. **Go that names content IDs** (firm). If engine code names a content ID that the test content must therefore also define, list each one in Notes, with `file:line`. C2-04 decides where those rules go.
8. **Docs** (firm):
   - The content guide gets a section on test content and production content: what goes where; that tuning `content/data` never breaks a test; that a test needing a value sets it in `content/test`; and that a new content kind used by tests needs entries in both sets.
   - The tech design's "Tests" section says goldens run on the test content.
   - The glossary gets **production content** and **test content**, and retires "sample content".
   - AGENTS.md is protected on a task branch. Put the wording its Style line on the sample registry should take in Notes, and the C2 lock-in applies it.

## Acceptance criteria

- [x] `content/test` loads with `content.Load`, and `go tool task content` passes on both sets.
- [x] `content/data` has no `place.test.*` places.
- [x] Only the load-and-validate test reads `content/data` (search the tests for the path and for the production loader).
- [x] Change a few production values, then run `go tool task test`. Every test passes, and no golden changes. Use `plan_range` in `content/data/party.cue`, one body's numbers in `bodies.cue` and one terrain's numbers. Revert them after, and record what you changed in Notes.
- [x] `go tool task run -- play --seed 1` still starts a game on the production content.
- [x] The content guide, tech design and glossary are updated.
- [x] `go tool task check-pr` passes.
- [x] `go tool task check` passes.

## Out of scope

- Embedding the content in the binary: C2-02.
- New game-level tests and benchmarks: C2-03.
- Moving rules from Go into content: the C2 implementation tasks, filed by C2-04.

## Notes

**The test content.** `content/test` (`package test`) started as a copy of `content/data` with the old `Fixture` written into it: a 70 by 30 world, depths 0 to 7, no world geography, the three test places side by side at columns 4, 30 and 56 on row 4 at depth 0, the hall as the start, no settlements, and no geography landmarks. "for tuning" was dropped from its comments. Its values are now its own. I did not prune records no test reads (the most reversible choice: pruning would change the options lists and goldens for no gain); a later pass may.

**Goldens.** Regenerated on the test content, and they came out byte-identical: the test content reproduces exactly the world `Fixture` built, so no golden file changes in this pull request. From now on, changing `content/data` changes none.

**`contenttest`.** `Sample` and `SampleBundle` load `content/test` with the same contract. `Fixture` and `Full` are gone. New: `contenttest.Deep(bundle)` grows a copy to 200 by 200 hexes and 32 depths with `geography.deep`, for the tests that need a world too large to load whole.

**The one production test.** `TestTheProductionContentLoads` in `internal/content/production_test.go` calls `content.Load("../../content/data")`, then `game.Validate` (added by C2-01.F2), which runs the checks a new game makes without playing anything. It keeps `internal/tools/affected` selecting `internal/content` on a production change.

**Production-content tests, and where each went** (spec 5):

- `internal/content` tests (`export_test.go` sample, `schema_test.go`'s copied tree): now the test content. `TestSettlementsAreChecked/on a place` puts the town on the hall's new spot; `TestGeographyLandmarksAreChecked` defines its own settlement instead of `settlement.reaper`.
- `internal/core/game/large_world_test.go` (three tests): onto `contenttest.Deep`; the chunk total is read from the world, and the sampled block and the edited cell moved inside the smaller world.
- `internal/core/agents/budget_test.go`, `BenchmarkPopulatedWorldPhase`: onto `contenttest.Deep`. `TestAThousandMindsStepWithinTheBudget` already ran on the test content.
- `internal/core/explore/populate_test.go`, `TestTheRealWorldStartsWithAboutAThousandIndividuals`: dropped. It checked production spawn density, which is tuning.
- `internal/core/worldgen/towns_test.go`: `TestTheRealTownsGenerateWithTheirLandmarks` and `TestEveryRealTownLaysOnManySeeds` dropped (production town tuning; `settlement_test.go` already lays the test town with its landmark minimums over many seeds). `TestTheReapersCrawlspaceHoldsNoWaterSource` became `TestALandmarkStandsInTheDeepOutsideItsTown`, and `TestEveryRealTownConnectsToTheDeep` became `TestATownAndItsLandmarkConnectToTheDeep`, both on the test town with a lake landmark. Landmark placement had no other test.

**Production content.** The three `place.test.*` places and `_#TestPlace` left `content/data`. So did the other test-only records, which the game never plays: `template.test.dummy`, `template.test.crawler`, `body.test.crawler` and its three `part.test.crawler_*` parts, with their text. They live on in `content/test`.

**Tuning check** (criterion 4): I set `plan_range` 12 to 5 in `party.cue`; `part.human_head` integrity 3 to 7, `part.human_arm` 3 to 9 and `part.human_legs` speed grant 2 to 1 in `bodies.cue`; `terrain.packed_clay` `move_cost` "1" to "3" and `floor_glyph` "." to "+" in `terrains.cue`. `go test ./...` passed with no golden diff, then I reverted all of them. (`internal/tools/agentkit`'s lint test failed in that run only because the machine's `/usr/local/bin/golangci-lint` was built with an older Go; with the CI-pinned v2.15.0 on the PATH, `go tool task check` passes.)

**Go that names content IDs** (spec 7). No engine code names a non-text record; the test content must define these engine message IDs (a trailing `.` is a prefix the code completes):

  - `internal/content/registry.go`: 57 `text.template.unknown`, 59 `text.template.`
  - `internal/content/types_check.go`: 172 `text.actions.requires`
  - `internal/core/actions/actions.go`: 56 `text.actions.`, 519 `text.actions.started_alone`, 522 `text.actions.started`, 580 `text.actions.missed`, 658 `text.actions.lands`, 660 `text.actions.lands_on`
  - `internal/core/actions/install.go`: 114 `text.timeline.not_current`
  - `internal/core/actions/options.go`: 311 `text.actions.dir.`, 348 `text.actions.dir.`, 361 `text.actions.option`, 363 `text.actions.option_with`
  - `internal/core/agents/recruits.go`: 26 `text.agents.not_in_party`, 27 `text.agents.party_full`, 28 `text.agents.cannot_pay`, 29 `text.agents.cannot_quit`, 30 `text.agents.price`
  - `internal/core/api/agents.go`: 29 `text.agents.plan_made`
  - `internal/core/api/clock.go`: 23 `text.clock.`, 36 `text.clock.day_started`
  - `internal/core/api/combat.go`: 147 `text.combat.alert_started`, 160 `text.combat.alert_ended`, 175 `text.combat.body_died`, 191 `text.combat.body_downed`, 213 `text.combat.party_wiped`
  - `internal/core/api/explore.go`: 60 `text.explore.control_changed.`, 76 `text.explore.leader_changed`, 90 `text.explore.party_woke`, 132 `text.explore.fell`
  - `internal/core/api/knowledge.go`: 61 `text.knowledge.`
  - `internal/core/clock/install.go`: 36 `text.clock.label`
  - `internal/core/combat/death.go`: 14 `text.combat.actor_gone`
  - `internal/core/combat/effects.go`: 25 `text.combat.severed`, 26 `text.combat.inventory_short`, 27 `text.combat.no_severed_part`, 58 `text.combat.part_severed`, 635 `text.combat.part_damaged_plain`, 637 `text.combat.part_damaged`, 651 `text.combat.status_added`
  - `internal/core/combat/view.go`: 143 `text.combat.lands_at`, 190 `text.combat.channel.ready`, 193 `text.combat.channel.locked`, 196 `text.combat.channel.free_in`, 201 `text.combat.channel.graft`
  - `internal/core/effects/timing.go`: 18 `text.effects.interrupted`
  - `internal/core/explore/control.go`: 67 `text.explore.bad_party`, 70 `text.explore.bad_mode`, 82 `text.explore.bad_party`, 87 `text.explore.not_member`, 91 `text.explore.out_of_fight`, 96 `text.explore.already_leads`, 181 `text.explore.control_individual`, 188 `text.explore.control_follow`, 201 `text.explore.lead_with`
  - `internal/core/explore/install.go`: 82 `text.explore.broken`, 87 `text.explore.broken`, 92 `text.explore.occupied`, 107 `text.explore.confirm_drop`
  - `internal/core/explore/moves.go`: 16 `text.explore.bump`, 26 `text.explore.too_high`, 32 `text.explore.too_far`, 43 `text.actions.dir.`, 58 `text.explore.move.`, 61 `text.explore.move.occupied`, 68 `text.explore.move.solid`, 71 `text.explore.move.too_high`, 75 `text.explore.move.too_far`
  - `internal/core/explore/project.go`: 73 `text.explore.status.alert`, 78 `text.explore.status.`, 189 `text.explore.elevation`
  - `internal/core/explore/rest.go`: 16 `text.explore.no_rest`
  - `internal/core/game/game.go`: 148 `text.game.content_reloaded`, 154 `text.game.reload_failed`, 177 `text.game.lost`
  - `internal/core/game/labels.go`: 12 `text.game.actions`, 13 `text.game.look`, 14 `text.game.look_empty`
  - `internal/core/game/wipe.go`: 15 `text.game.cannot_wake`, 38 `text.game.wipe.lost`, 41 `text.game.wipe.wake`, 44 `text.game.wipe.option_wake`, 50 `text.game.wipe.title`
  - `internal/core/timeline/install.go`: 85 `text.timeline.not_current`, 97 `text.timeline.bad_wait`, 136 `text.timeline.ready`, 163 `text.timeline.tick`, 182 `text.timeline.wait_event`, 189 `text.timeline.wait_phase`
  - `internal/core/timeline/pending.go`: 18 `text.timeline.canceled.gone`, 86 `text.timeline.canceled_line`, 185 `text.timeline.lands`

Test helpers also name records: `contenttest` (`template.creature.moving_clay`, `template.person.reaper`, `template.person.salken`, `template.party.main`, `item.ration`, `item.lake_water`, `action.step`, `geography.deep`).

**AGENTS.md wording** (spec 8): the Style sentence on the sample registry should read: "The one cached value is the test content's registry in `contenttest` (loaded from `content/test`), which is immutable, and tests that edit content take a copy of the bundle (`SampleBundle`). No test reads `content/data` but the one that loads and validates it." C2-01.F4 carries it, with the matching `.claude/rules/tests.md` and `content.md` wording.

**Docs.** `docs/content-guide.md` (new "Test content and production content" section; layout, IDs, the place how-to and "Checking your work"), `docs/go-technical-design.md` (Content pipeline step 3, Tests), `docs/glossary.md` (production content, test content; "sample content" retired). Comments that said "sample content" now say test content.

**Files outside the Deliverables:** `internal/content/types.go` and `types_go_gen.cue` (the `Bundle` doc), `internal/core/actions/options.go` (a comment), and the comment-only edits in `gametest`, `actions_test.go`, `explore_test.go`, `save_test.go`, `forms_test.go`, `verify_test.go`.

**For the owner:** `M6-28.F1` (todo) names `contenttest.Full`, which is gone, and measures the real world's phase; its benchmark now plays the test content's deep world (about 0.5 s a phase here). It needs re-scoping before anyone starts it.

**Follow-ups filed.** The owner asked for the first three on this pull request, and they are done here; their files' Notes have the details:

- C2-01.F1 (done): a landmark laid two depths below its town was cut off from the deep, because caves carved the ground under it. The ground right below every open cell a place or piece draws now keeps the fill. No golden changed.
- C2-01.F2 (done): the production test also runs `game.Validate`, so a bad effect param in `content/data` fails it.
- C2-01.F3 (done): `check-ci` runs the packages that play `content/test` when it changes.
- C2-01.F4 (proposed): the AGENTS.md and `.claude/rules` wording. Edits to `.claude/` were refused by the session's permission check, so it waits for the owner's session.

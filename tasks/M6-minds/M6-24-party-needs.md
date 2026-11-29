---
id: M6-24
title: "The party eats, drinks and rests"
status: done
milestone: M6
kind: feature
depends_on: ["[[M6-03-drives]]", "[[M6-07-landmarks]]", "[[M6-13-thing-actions]]"]
discovered_by: null
size: M
---

# M6-24 · The party eats, drinks and rests

## Goal

Party members have the same hunger, thirst and fatigue drives as anyone, met by the same take and consume actions; resting in town heals integrity and sets where the party wakes after a wipe.

## Context

- `docs/game-design.md` → "Party" → "Food and water"; "What to do in town" → "Healing"; "Three tiers" (party wipe).
- Added back from the reverted M3: `tasks/M3-agents/M3-13-party-food-water.md` and `M3-14-rest-heal.md`.
- `comp.RestPlace` and `explore.SetRestPlace` exist; the `heal` and `set_rest_place` primitives were reverted.

## Deliverables

- `content/data/templates.cue`: the party templates gain `drive.water`, `drive.food`, `drive.rest` with weights; the party's body is player-controlled, so drives only rise and apply their threshold effects (slowed first, then integrity lost from vital parts).
- The player eats and drinks from the party's inventory with M6-13's actions in the action menu.
- `internal/core/effects` or `combat`: `heal` (restores a damaged part's integrity at a content rate, never regrows a severed one) and `set_rest_place`.
- `content/data/`: a `rest` action on a bed landmark (M6-07) that moves time on, heals over days, and sets the rest place.
- Tests: a party member who goes without water is slowed and later loses integrity; drinking lake water spends the item Soak uses; resting heals a damaged part, never a severed one, and a wipe wakes the party at the bed.

## Spec

- **Firm:** the thresholds and rates are content, first values for tuning.
- **Firm:** the wipe screen (M5-14) is unchanged; only where it wakes the party can change.

## Acceptance criteria

- [x] The tests above pass.
- [x] `go tool task check` passes, and the save version is bumped.

## Out of scope

- Recruits: M6-25.

## Notes

- **Content.** The party members carry `drive.water`, `drive.food` and `drive.rest`. Each need gained a lower threshold that puts `status.slowed` on the body (120 ticks, renewed each phase it holds): water at 8, food at 20, rest at 12; the existing damage thresholds stay. Residents and beasts share the drives, so they are slowed too. `rule.slowed` doubles `action.step`'s recovery. Lake water is now `drinkable` and satisfies thirst like water; rations are in the party's starting inventory (6). Numbers are first values.
- **Primitives.** `heal` is in combat: it restores attached parts only, so a severed part never regrows. `set_rest_place` (`affordance`, `range`) is in explore: it puts the nearest landmark giving the affordance within range as the party's rest place, and `Impossible` hides any action carrying it where there is none, so Rest is offered only near a bed (the beds M6-07 puts in houses). `action.rest` takes a day (240 ticks), heals each attached part by 1, clears the rest drive.
- **Fix outside the list.** `timeline.Run` crashed when a drive threshold downed the body it had just popped while opening its decision (the clock advanced through a phase). It now skips a body that has left the timeline.
- **Tests outside the list.** `contenttest.NoPartyNeeds` and `NoPartyMeals` (and `StepOnlyParty` now drops needs) keep long-walking and menu-counting tests unchanged by the new drinks, meals and starvation; the replay and tui tests use them; the readiness test strips meals; the save migration test lists version 17; `internal/harness/testdata/trace.golden` is regenerated (the menu has new options). The wipe wake itself is covered by the existing wake tests: it already reads `RestPlace`.
- **Docs.** `docs/content-guide.md` and `docs/game-design.md` primitive lists. Save version 18.
- **Follow-up filed:** M6-24.F1 (refuse rest on alert).

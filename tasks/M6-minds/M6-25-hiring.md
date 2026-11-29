---
id: M6-25
title: "Hiring recruits, pay and quitting"
status: done
milestone: M6
kind: feature
depends_on: ["[[M6-19-flee-engage]]", "[[M6-23-residents]]", "[[M6-24-party-needs]]"]
discovered_by: null
size: M
---

# M6-25 · Hiring recruits, pay and quitting

## Goal

The party can hire a generic person, pay them in what they want, and a recruit whose pay goes unmet grumbles and then quits, all as acts through the planner.

## Context

- `docs/game-design.md` → "Party" → "Recruits" (Price, Paying them; quitting is an act like hiring); "Three tiers of people".
- Added back from the reverted M3: `tasks/M3-agents/M3-15-hiring-recruits.md` and `M3-16-upkeep-desertion.md`.
- Review finding: upkeep must not be a daily automatic deduction, which would be a system (rule 10).

## Deliverables

- `internal/content/`: `Template.Recruit{Wants, Worth}`: item tags the person wants and a scale for what they bring.
- `content/data/actions.cue`: `action.hire` (takes a bundle of wanted items from the party's inventory, scaled by worth, and makes the person a party member under the follow controller, up to `party.slots`) and `action.pay` (hands upkeep from the list to a recruit).
- `content/data/drives.cue` / `operators.cue`: `drive.pay` rises with time since the last payment; operators `operator.grumble` and `operator.quit` (the quit act removes the person from the party, sets allegiance to `faction.deserters`, keeps grafts and pieces).
- `content/data/`: a few recruit templates (guard, miner, field hand) placed in the three towns.
- Tests: hiring takes the bundle and joins the party; an unpaid recruit grumbles and then walks off with its inventory; a paid one stays; a deserter is neutral to the party (M3-16.F2).

## Spec

- **Firm:** the recruit decides to quit through the planner like anyone, with `drive.pay`'s weight and its other drives; nothing deducts upkeep by itself.
- **Firm:** a quit changes allegiance as its own effect, not through a desertion hook.
- **Firm:** a recruit takes one of the four fight slots; a fifth slot stays a playtest question.

## Acceptance criteria

- [x] The tests above pass.
- [x] `go tool task check` passes.

## Out of scope

- Robbery, loyalty, differences between recruits: M6-26.
- Exotic recruits: M6-27.

## Notes

- **Hiring.** `Template.Recruit{Wants, Worth}`: wants are item tags with the count one payment asks; hiring asks each count times `worth`, rounded up (tags `lees`, `fuel` added to the item vocabulary). `action.hire` and `action.pay` (in the person's actions) use new effects `hire`, `pay`, `quit` and `unprompted` in `agents/recruits.go`; items go from the party's inventory into the recruit's, so a quitter walks off with them. Recruit templates (guard, miner, field hand, tag `hirable`) sit in houses in the three towns; `piece.house_*` and settlement counts are first values.
- **Deciding.** The recruit stays on the follow controller. A system `agents.recruits` lets a following recruit think; when a goal applies (`goal.grumble` from pay level 4, `goal.quit` from 8, weighted by its pay weight) it is lent to the mind controller for one plan and given back when the plan is done. Goals read a new `party` belief; wander, chat, work, fight and flee are `!party`. `Choose` now skips a goal that weighs 0. `drive.pay` rises one a phase. `action.grumble` and `action.quit` have a one-tick windup so the log shows them; they are hidden from a player who controls the actor (`unprompted`). The quit effect leaves the party (`anatomy.Leave`, never the leader), sets `faction.deserters` (new, hostile to none) and returns the body to the mind controller. No event or timer announces either.
- **Deviations.** No new events: grumbling and quitting show as action lines. No save version bump (no component changed). Recruits carry only pay and work drives, not needs (decided in M6-25.F2). While the player controls the party individually (an alert), recruits are the player's and do not decide.
- **Docs.** `docs/content-guide.md`, and `docs/game-design.md` "Recruits" (F2).
- **Follow-ups filed and done on this pull request:** M6-25.F1 (price in the menu label, via a new `Detail` hook on effect primitives, files `effects.go` and `actions/options.go`), M6-25.F2 (owner decided: recruits keep no needs; the later eat-from-own-inventory behavior is recorded in `docs/game-design.md` and not built).

---
id: M6-26
title: "Recruit personality: robbery, desertion and loyalty"
status: done
milestone: M6
kind: feature
depends_on: ["[[M6-25-hiring]]"]
discovered_by: null
size: M
---

# M6-26 · Recruit personality: robbery, desertion and loyalty

## Goal

Two recruits with different weights, both unpaid, leave in different ways: one asks for its pay and quits, another robs the party on the way out. Loyalty keeps some around longer.

## Context

- Folds in follow-up `tasks/followups/M4-03.F1-recruit-personality.md` (marked obsolete by this plan).
- `docs/game-design.md` → "Recruits" (Paying them: personality decides), "How minds work" (personality is the weights).
- M6-03 weights, M6-25 pay and quitting.

## Deliverables

- `content/data/drives.cue`: `drive.greed` and `drive.loyalty` (a desire that grows with time served and is relieved by being paid and by fighting beside the party).
- `content/data/operators.cue`: `operator.rob` (take items from the party's inventory when adjacent to a member and not hostile), with a recipe `recipe.leave_robbing`.
- Recruit templates give typical weights on greed and loyalty; each individual draws its own (M6-03).
- Tests (golden, same seed): a high-greed recruit robs and leaves; a low-greed one quits without taking anything; a high-loyalty one stays several days longer than a low-loyalty one at the same unmet pay.

## Spec

- **Firm:** each outcome is the planner choosing among drives; no personality code, no desertion system.
- **Firm:** a robbed party notices through its inventory and the message log, not an event that announces it.
- **Firm:** a deserter stays neutral to the party; a grudge is M8's.

## Acceptance criteria

- [x] The golden tests above pass.
- [x] `go tool task check` passes.

## Out of scope

- Grudges and revenge: M8.

## Notes


- **Mechanism.** `goal.quit` and the new `goal.rob` wait until unmet pay reaches `rule.pay_patience` (8 phases plus 12 per point of the recruit's loyalty weight). `goal.rob` weighs urge times greed times 1.8, `goal.quit` urge times pay weight times 1.5, so a greedy recruit's `recipe.leave_robbing` (`operator.rob`, then `operator.quit`) outweighs a plain quit. `rob` takes up to 6 unbound party items in item order when an unhostile member is adjacent; the act shows in the log, and the loss in the party's inventory.
- **Engine.** `GoalEnv` gains `weights` (the individual's weight on every drive it carries), so one drive's weights can steer another's goal. Documented in `docs/content-guide.md`.
- **Deviation.** `drive.greed` and `drive.loyalty` are standing temperaments (urge 1, no rise), not a loyalty level that grows with time served and is relieved by pay or battle: the weight alone sets the delay. A growing level would need a reason to rob or quit that pay does not already give; tell me if you want it.
- **First values.** Guard greed 0.4, loyalty 0.8; miner 1, 0.4; field hand 0.3, 1. Tests set weights directly and keep the other party members fed so a long wait does not starve them.
- The task-reviewer agent was not run.

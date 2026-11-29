---
id: M6-23
title: "Residents: roles, jobs and a town that can run dry"
status: done
milestone: M6
kind: content
depends_on: ["[[M6-15-goap]]", "[[M6-16-htn]]", "[[M6-18-hearsay]]", "[[M6-22-settlements]]"]
discovered_by: null
size: M
---

# M6-23 · Residents: roles, jobs and a town that can run dry

## Goal

Towns have people with needs. Haulers carry water into the cistern and larder, residents drink and eat from them, and when the haulers die or the source fails, people go looking for what they need.

## Context

- `docs/game-design.md` → "People with needs" (needs, behaviors, what falls out); "Three tiers of people".
- M6-22 (towns), M6-13 (take, put, consume), M6-15 and M6-16 (planners), M6-18 (hearsay).
- Rule 10: no system makes a town empty or announces it.

## Deliverables

- `content/data/templates.cue`: `template.person.resident`, `.hauler`, `.farmer` (a role is a template with a recipe list and drive weights), using the shared `agents` package.
- `content/data/recipes.cue`: `recipe.haul_water` (go to a believed source, take, go to the believed cistern, put), `recipe.haul_food`, `recipe.work`, `recipe.worship`.
- Settlements (M6-22) list how many of each role to spawn through their pieces' marks.
- Tests (golden, a small generated town): a hauler fills the cistern from the remote source; residents drink from it; kill the haulers and the cistern empties, the residents' thirst rises, and they leave the town toward water they believe in, with no event announcing it.

## Spec

- **Firm:** nothing counts or announces an emptied town. The golden test measures it from state (who stands where).
- **Firm:** important residents (named cast later) use GOAP and generics use HTN, by template (M6-15).
- **Provisional:** first values for the sizes of populations and the cistern are for tuning in M9.

## Acceptance criteria

- [x] The golden test above passes.
- [x] `go tool task check` passes.

## Out of scope

- Births, arrivals, new crawlspaces, rumors that drift: M8.
- The named cast: M7.

## Notes

- The golden test is two ordinary tests in `internal/core/agents/residents_test.go` on a hand-placed town (cistern, lake out of sight, two residents, two haulers) with first values; no golden file. The haulers die by effect, the residents drain the cistern by drinking, and state alone (thirst, distance to the lake, no event kind) is measured.
- Engine change: `Affordance.item` (an item tag). A source or container is sensed giving such an affordance only while it holds an item with the tag, and a stocked thing seen to give nothing replaces the old belief (`sense.go`). Without it nobody could learn a cistern had run dry. Water and food carry it. Schema regenerated; docs: `docs/content-guide.md`.
- New affordances `water_source` (the lake), `water_store`, `food_source`, `food_store`, `work`; the well gives only `water`. Haulers go source to store; `operator.go_to_*` clears `near` on the other end. Roles are `_#Resident` templates (resident works at a coal pile or field, hauler hauls water, farmer food), carrying desire drives `haul_water`, `haul_food`, `work` at weight 0.3 and the need `faith` (shrine). New actions `worship` and `work` (work makes nothing yet). All roles use HTN; GOAP is for the named cast (M7).
- Pieces `piece.house` (resident), `piece.house_hauler`, `piece.house_farmer`; Reaper and lake towns get 7 residents and 3 haulers, the village 7 and 3 farmers. A hauler knows no source at the start and wanders to find one, so the Reaper's cistern starts dry until it does.
- `faction.town` is hostile to nobody. Follow-ups: M6-23.F1 (fight and flee), M6-23.F2 (question: what ends hauling).

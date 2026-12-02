package agents

import (
	"fmt"
	"strings"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/observe"
)

type sighting struct {
	subject api.UID
	at      api.Cell
	dead    bool
	gives   []api.ContentID
	// landmark is set when the thing gives anything at all, so that a stocked thing that has run
	// out is believed to give nothing rather than left as it was remembered.
	landmark bool
}

// ObserveRule is the library rule that turns a percept into beliefs.
const ObserveRule = "observe.sense"

// sense has a living body learn what it sees within the content's agent sight, by the library's
// observation rule: where each other body and each landmark stands, which bodies are dead, what
// each landmark gives, and how decayed the ground is where it stands and at the open cells it sees.
// A mind calls it from its own timeline entry, so that an agent looks only when it decides and never
// on every entry of the world. What it saw before and no longer sees stays believed until a new
// sighting replaces it.
func sense(w *gameworld.World, body ecs.Entity) error {
	cfg := w.Content.Agents()
	deaths := ecs.NewMap[comp.Dead](w.ECS)
	_, placed := w.Position(body)
	if !w.Space().HasCells() || !w.Alive(body) || !placed || deaths.Has(body) {
		return nil
	}
	if err := w.Observe().Prepare(w.UIDOf(body)); err != nil {
		return fmt.Errorf("agents: sense: %w", err)
	}
	keywords := map[string]any{
		"at_claim": string(cfg.AtClaim), "dead_claim": string(cfg.DeadClaim),
		"gives_claim": string(cfg.GivesClaim), "ground_claim": string(cfg.GroundClaim),
		"origin": string(cfg.SeenOrigin), "confidence": cfg.SeenConfidence,
	}
	ctx := &actions.EffectContext{World: w, Source: body}
	if _, err := actions.CallRule(ctx, false, ObserveRule, []any{w.UIDOf(body)}, keywords); err != nil {
		return fmt.Errorf("agents: sense: %w", err)
	}
	return nil
}

// learnSighting records a far body's arrival at a landmark, as the observation rule records one seen.
//
// TODO(C2-16.F3): record it through a library rule.
func learnSighting(w *gameworld.World, body ecs.Entity, cfg content.AgentsConfig, s sighting) {
	fact := api.Fact{Subject: s.subject, Origin: cfg.SeenOrigin, Confidence: cfg.SeenConfidence}
	if cfg.AtClaim != "" {
		fact.Claim, fact.Value = cfg.AtClaim, observe.CellValue(s.at)
		w.Learn(body, fact)
	}
	if s.dead && cfg.DeadClaim != "" {
		fact.Claim, fact.Value = cfg.DeadClaim, ""
		w.Learn(body, fact)
	}
	if (len(s.gives) > 0 || s.landmark) && cfg.GivesClaim != "" {
		fact.Claim, fact.Value = cfg.GivesClaim, givesValue(s.gives)
		w.Learn(body, fact)
	}
}

// givenNow is the tags the thing gives at this moment: one whose affordance names an item tag is
// given only while the thing, if it holds stock at all, holds an item with it, and one with room
// only while the thing has room.
func givenNow(w *gameworld.World, thing ecs.Entity, tags []api.ContentID) []api.ContentID {
	var out []api.ContentID
	stocked := ecs.NewMap[comp.Source](w.ECS).Has(thing) || ecs.NewMap[comp.Inventory](w.ECS).Has(thing)
	for _, tag := range tags {
		def, _ := w.Content.Affordance(tag)
		holdsItem := def.Item == "" || !stocked || len(stockedWith(w, thing, def.Item)) > 0
		if holdsItem && (!def.Room || inventory.HasRoom(w, thing)) {
			out = append(out, tag)
		}
	}
	return out
}

// givesSeparator joins the affordance IDs of a gives fact's value; an ID never holds one.
const givesSeparator = ","

func givesValue(tags []api.ContentID) string {
	parts := make([]string, len(tags))
	for i, tag := range tags {
		parts[i] = string(tag)
	}
	return strings.Join(parts, givesSeparator)
}

// ringSteps walks a hex ring's six sides, in axial coordinates.
var ringSteps = [6]api.Hex{{Q: 1, R: -1}, {Q: 1, R: 0}, {Q: 0, R: 1}, {Q: -1, R: 1}, {Q: -1, R: 0}, {Q: 0, R: -1}}

// appendRing appends the cells of center's layer exactly radius hexes from it.
func appendRing(cells []api.Cell, center api.Cell, radius int) []api.Cell {
	if radius == 0 {
		return append(cells, center)
	}
	at := api.Hex{Q: center.Hex.Q - radius, R: center.Hex.R}
	for _, step := range ringSteps {
		for range radius {
			cells = append(cells, api.Cell{Hex: at, Depth: center.Depth})
			at = api.Hex{Q: at.Q + step.Q, R: at.R + step.R}
		}
	}
	return cells
}

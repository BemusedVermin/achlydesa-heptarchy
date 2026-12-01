package explore

import (
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

const noRestReason api.ContentID = "text.explore.no_rest"

func restPlacePrimitive() effects.Primitive {
	return effects.Primitive{
		Name: "set_rest_place", Params: []string{"affordance", "range"},
		Kinds: map[string]effects.Kind{"affordance": effects.KindText},
		VerifyContent: func(reg *content.Registry, raw map[string]string) error {
			return effects.KnownIDs(
				raw,
				map[string]func(api.ContentID) bool{"affordance": effects.Known(reg.Affordance)},
			)
		},
		Apply: applySetRestPlace,
		Check: func(ctx *effects.Context, p effects.Params) (bool, api.Text) {
			if _, found, err := nearestLandmark(ctx, p); err != nil || !found {
				return false, api.Text{ID: noRestReason}
			}
			return true, api.Text{}
		},
		Impossible: func(ctx *effects.Context, p effects.Params) (bool, api.Text) {
			if _, found, err := nearestLandmark(ctx, p); err != nil || !found {
				return true, api.Text{ID: noRestReason}
			}
			return false, api.Text{}
		},
	}
}

// nearestLandmark finds the landmark giving the affordance that is nearest the source and within
// range, the lowest UID first among equals.
func nearestLandmark(ctx *effects.Context, p effects.Params) (api.Cell, bool, error) {
	affordance, err := p.String("affordance")
	if err != nil {
		return api.Cell{}, false, err
	}
	reach, err := p.Int("range")
	if err != nil {
		return api.Cell{}, false, err
	}
	w := ctx.World
	from, placed := w.Position(ctx.Source)
	if !placed {
		return api.Cell{}, false, nil
	}
	affordances, bodies := ecs.NewMap[comp.Affordance](w.ECS), ecs.NewMap[comp.Body](w.ECS)
	m := w.Space()
	best, found := api.Cell{}, false
	bestDistance := reach + 1
	for _, uid := range m.Placed() {
		landmark, ok := w.ByUID(uid)
		if !ok || bodies.Has(landmark) || !affordances.Has(landmark) ||
			!slices.Contains(affordances.Get(landmark).Tags, api.ContentID(affordance)) {
			continue
		}
		at, _ := m.Position(uid)
		if distance := space.CellDistance(from, at); distance < bestDistance {
			best, found, bestDistance = at, true, distance
		}
	}
	return best, found, nil
}

// applySetRestPlace makes the nearest landmark the cell its source's party wakes at after a wipe.
func applySetRestPlace(ctx *effects.Context, p effects.Params) error {
	at, found, err := nearestLandmark(ctx, p)
	if err != nil || !found {
		return err
	}
	if party, ok := anatomy.PartyOf(ctx.World, ctx.Source); ok {
		SetRestPlace(ctx.World, party, at)
	}
	return nil
}

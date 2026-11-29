package explore

import (
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/hexmap"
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
	positions := ecs.NewMap[comp.Pos](w.ECS)
	if !positions.Has(ctx.Source) {
		return api.Cell{}, false, nil
	}
	from := positions.Get(ctx.Source).At
	var landmarks []ecs.Entity
	query := ecs.NewFilter2[comp.Pos, comp.Affordance](w.ECS).Without(ecs.C[comp.Body]()).Query()
	for query.Next() {
		_, given := query.Get()
		if slices.Contains(given.Tags, api.ContentID(affordance)) {
			landmarks = append(landmarks, query.Entity())
		}
	}
	best, found := api.Cell{}, false
	bestDistance := reach + 1
	for _, landmark := range w.SortByUID(landmarks) {
		at := positions.Get(landmark).At
		if distance := hexmap.CellDistance(from, at); distance < bestDistance {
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

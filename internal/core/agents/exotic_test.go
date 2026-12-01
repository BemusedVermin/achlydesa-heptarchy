package agents_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
)

func TestAGraftedDeserterTakesThePieceWithIt(t *testing.T) {
	fx := newRecruitFixture(t)
	fx.do("action.hire")
	guard := fx.entity(fx.guard)
	const piece = api.ContentID("item.serilmen_arm")
	inventory.Add(fx.w, inventory.HolderOf(fx.w, guard), comp.ItemStack{Item: piece, Count: 1})
	graft := content.EffectRef{Do: "attach_part", Params: map[string]string{"from": "inventory", "item": string(piece)}}
	if err := actions.ApplyEffects(
		&actions.EffectContext{World: fx.w, Source: guard, Target: guard},
		[]content.EffectRef{graft},
	); err != nil {
		t.Fatal(err)
	}
	fx.setWeights(0.1, 0)
	fx.setPay(9)
	fx.waitsUntilGone()
	grafts := ecs.NewMap[comp.Graft](fx.w.ECS)
	carried := false
	for _, part := range anatomy.Parts(fx.w, guard) {
		carried = carried || (grafts.Has(part) && grafts.Get(part).Piece == piece)
	}
	if !carried {
		t.Error("the deserter left without its grafted piece")
	}
}

func TestATamedClayConsumesACorpseForItsDrive(t *testing.T) {
	const tamed = api.ContentID("template.creature.tamed_clay")
	var clay, beast api.UID
	g, w := familyGame(t, nil, []api.ContentID{tamed}, func(w *gameworld.World, here, there api.Cell) error {
		body, err := w.Spawn(tamed, &here)
		if err != nil {
			return err
		}
		clay = w.UIDOf(body)
		other, err := w.Spawn(beastTemplate, &there)
		beast = w.UIDOf(other)
		return err
	})
	corpse, _ := w.ByUID(beast)
	kill := contenttest.Do("damage", "parts", "self:torso", "amount", "1000")
	if err := actions.ApplyEffects(
		&actions.EffectContext{World: w, Source: corpse},
		[]content.EffectRef{kill},
	); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Bus.Drain(w); err != nil {
		t.Fatal(err)
	}
	body, _ := w.ByUID(clay)
	ecs.NewMap[comp.Drives](w.ECS).Get(body).Levels["drive.the_dead"] = 4
	waitFor(t, g, 300, "the corpse is still there", func([]api.Event) bool {
		_, there := w.ByUID(beast)
		return !there
	})
	if level := ecs.NewMap[comp.Drives](w.ECS).Get(body).Levels["drive.the_dead"]; level >= 4 {
		t.Errorf("want of the dead is still %v after consuming", level)
	}
}

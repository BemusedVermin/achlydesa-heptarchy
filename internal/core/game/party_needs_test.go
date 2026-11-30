package game_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
)

type needsFixture struct {
	t      *testing.T
	g      *game.Game
	w      *gameworld.World
	member ecs.Entity
}

func newNeedsFixture(t *testing.T) *needsFixture {
	t.Helper()
	g, w, _ := gametest.Start(t, game.Config{Seed: 1, Content: contenttest.Sample(t)})
	member, ok := w.ByUID(g.Current())
	if !ok {
		t.Fatal("nobody is deciding")
	}
	return &needsFixture{t: t, g: g, w: w, member: member}
}

func (fx *needsFixture) setWater(level float64) {
	fx.t.Helper()
	levels := ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.member).Levels
	if _, ok := levels["drive.water"]; !ok {
		fx.t.Fatal("the member does not carry drive.water")
	}
	levels["drive.water"] = level
}

func (fx *needsFixture) waterLevel() float64 {
	return ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.member).Levels["drive.water"]
}

func (fx *needsFixture) waitPhase() {
	fx.t.Helper()
	if _, err := fx.g.Apply(api.Wait{Source: fx.g.Current(), Until: api.WaitPhase}); err != nil {
		fx.t.Fatal(err)
	}
}

func (fx *needsFixture) slowed() bool {
	statuses := ecs.NewMap[comp.Statuses](fx.w.ECS)
	if !statuses.Has(fx.member) {
		return false
	}
	return slices.ContainsFunc(statuses.Get(fx.member).Active, func(e comp.StatusEntry) bool {
		return e.Status == "status.slowed"
	})
}

func (fx *needsFixture) torso() *comp.Part {
	parts := ecs.NewMap[comp.Part](fx.w.ECS)
	for _, part := range anatomy.Parts(fx.w, fx.member) {
		if parts.Get(part).Slot == "torso" {
			return parts.Get(part)
		}
	}
	fx.t.Fatal("the member has no torso")
	return nil
}

func (fx *needsFixture) option(prefix string) api.Option {
	fx.t.Helper()
	view, err := fx.g.View()
	if err != nil {
		fx.t.Fatal(err)
	}
	for _, o := range view.Options {
		if strings.HasPrefix(o.ID, prefix) && o.Enabled {
			return o
		}
	}
	ids := []string{}
	for _, o := range view.Options {
		ids = append(ids, o.ID)
	}
	fx.t.Fatalf("no enabled option %q in %v", prefix, ids)
	return api.Option{}
}

func TestAMemberWithoutWaterIsSlowedThenLosesIntegrity(t *testing.T) {
	fx := newNeedsFixture(t)
	fx.setWater(6)
	fx.waitPhase()
	if fx.slowed() {
		t.Fatal("slowed before the first threshold")
	}
	fx.setWater(8)
	fx.waitPhase()
	if !fx.slowed() {
		t.Fatal("not slowed at the first threshold")
	}
	torso := fx.torso()
	if torso.Integrity != torso.MaxIntegrity {
		t.Fatalf("torso integrity %d fell before the second threshold", torso.Integrity)
	}
	fx.setWater(12)
	fx.waitPhase()
	if torso.Integrity >= torso.MaxIntegrity {
		t.Errorf("torso integrity %d, want a loss at the second threshold", torso.Integrity)
	}
}

func TestDrinkingLakeWaterQuenchesThirstAndSpendsTheSoakItem(t *testing.T) {
	fx := newNeedsFixture(t)
	fx.setWater(10)
	before := inventory.Count(fx.w, inventory.HolderOf(fx.w, fx.member), "item.lake_water", 0)
	option := fx.option("consume/item.lake_water/")
	if _, err := fx.g.Apply(option.Command); err != nil {
		t.Fatal(err)
	}
	if got := inventory.Count(fx.w, inventory.HolderOf(fx.w, fx.member), "item.lake_water", 0); got != before-1 {
		t.Errorf("lake water = %d, want %d", got, before-1)
	}
	if got := fx.waterLevel(); got >= 10 {
		t.Errorf("water level = %v, want it lowered from 10", got)
	}
}

func TestRestingByABedMendsAPartAndSetsTheRestPlaceButNeverRegrowsASeveredOne(t *testing.T) {
	fx := newNeedsFixture(t)
	view, err := fx.g.View()
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range view.Options {
		if o.ID == "rest" {
			t.Fatalf("rest is offered with no bed near: %v", o)
		}
	}
	at := ecs.NewMap[comp.Pos](fx.w.ECS).Get(fx.member).At
	bedAt := at
	bedAt.Hex.Q++
	bed := fx.w.NewIdentified("test.bed")
	ecs.NewMap[comp.Pos](fx.w.ECS).Add(bed, &comp.Pos{At: bedAt})
	ecs.NewMap[comp.Affordance](fx.w.ECS).Add(bed, &comp.Affordance{Tags: []api.ContentID{"affordance.rest"}})

	parts := ecs.NewMap[comp.Part](fx.w.ECS)
	var arms []ecs.Entity
	for _, part := range anatomy.Parts(fx.w, fx.member) {
		if parts.Get(part).Slot == "arm" {
			arms = append(arms, part)
		}
	}
	if len(arms) != 2 {
		t.Fatalf("%d arms, want 2", len(arms))
	}
	parts.Get(arms[0]).Integrity = 1
	parts.Get(arms[1]).Integrity = 1
	ecs.NewMap[comp.PartOf](fx.w.ECS).Remove(arms[1])

	if _, err := fx.g.Apply(fx.option("rest").Command); err != nil {
		t.Fatal(err)
	}
	if got := parts.Get(arms[0]).Integrity; got != 2 {
		t.Errorf("mended arm integrity = %d, want 2", got)
	}
	if got := parts.Get(arms[1]).Integrity; got != 1 {
		t.Errorf("severed arm integrity = %d, want it untouched at 1", got)
	}
	if slices.Contains(anatomy.Parts(fx.w, fx.member), arms[1]) {
		t.Error("the severed arm grew back")
	}
	party, _ := anatomy.PartyOf(fx.w, fx.member)
	if place := ecs.NewMap[comp.RestPlace](fx.w.ECS).Get(party); place.At != bedAt {
		t.Errorf("rest place = %v, want the bed at %v", place.At, bedAt)
	}
}

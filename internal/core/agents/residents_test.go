package agents_test

import (
	"strings"
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/clock"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/knowledge"
)

var (
	townCistern = api.Cell{Hex: api.Hex{Q: 40, R: 40}}
	townLake    = api.Cell{Hex: api.Hex{Q: 40, R: 54}}
)

type townFixture struct {
	tb        testing.TB
	g         *game.Game
	w         *gameworld.World
	cistern   api.UID
	lake      api.UID
	residents []api.UID
	haulers   []api.UID
	announced []string
}

func townContent(rise string) func(*content.Bundle) {
	return func(b *content.Bundle) {
		townEdits(b, rise)
	}
}

func townEdits(b *content.Bundle, rise string) {
	b.Agents.ThinkTicks = 2
	thirst := b.Drives["drive.water"]
	thirst.Thresholds = nil
	thirst.Rise = rise
	b.Drives["drive.water"] = thirst
	contenttest.Edit(b.Templates, "template.person.resident", func(t *content.Template) {
		t.Drives = map[string]float64{"drive.water": 1}
	})
	contenttest.Edit(b.Templates, "template.person.hauler", func(t *content.Template) {
		t.Drives = map[string]float64{"drive.water": 1, "drive.haul_water": 0.3}
	})
}

func learnLandmark(w *gameworld.World, body ecs.Entity, subject api.UID, at api.Cell, gives string) {
	cfg := w.Content.Agents()
	for claim, value := range map[api.ContentID]string{cfg.GivesClaim: gives, cfg.AtClaim: knowledge.CellValue(at)} {
		knowledge.Learn(w, body, api.Fact{
			Subject: subject, Claim: claim, Value: value, Origin: cfg.SeenOrigin, Confidence: 1,
		})
	}
}

// newTownFixture is a cistern of a little water with two residents and two haulers beside it, a lake out of
// sight beyond it that all of them know, and the party standing in the town.
func newTownFixture(tb testing.TB, thirstRise string) *townFixture {
	tb.Helper()
	fx := &townFixture{tb: tb}
	fx.g, fx.w, _ = gametest.New(tb, 1, townContent(thirstRise), func(cfg *game.Config) {
		cfg.Install = func(w *gameworld.World, _ *clock.Clock) error {
			setGround(w, floorGround())
			return nil
		}
		cfg.Spawn = func(w *gameworld.World, _ *clock.Clock) error {
			placeParty(w, api.Cell{Hex: api.Hex{Q: 40, R: 44}})
			cistern, err := w.Spawn("template.container.cistern", &comp.Pos{At: townCistern})
			if err != nil {
				return err
			}
			inventory.Add(w, cistern, comp.ItemStack{Item: waterItem, Count: 4})
			fx.cistern = w.UIDOf(cistern)
			lake, err := w.Spawn("template.source.lake", &comp.Pos{At: townLake})
			if err != nil {
				return err
			}
			fx.lake = w.UIDOf(lake)
			spawn := func(template api.ContentID, q int, into *[]api.UID) error {
				at := api.Cell{Hex: api.Hex{Q: q, R: 41}}
				body, err := w.Spawn(template, &comp.Pos{At: at})
				if err != nil {
					return err
				}
				learnLandmark(w, body, fx.cistern, townCistern,
					"affordance.store,affordance.water,affordance.water_store")
				learnLandmark(w, body, fx.lake, townLake, "affordance.water,affordance.water_source")
				*into = append(*into, w.UIDOf(body))
				return nil
			}
			for q := range 2 {
				if err := spawn("template.person.resident", 42+q, &fx.residents); err != nil {
					return err
				}
				if err := spawn("template.person.hauler", 38+q, &fx.haulers); err != nil {
					return err
				}
			}
			return nil
		}
	})
	return fx
}

func (fx *townFixture) entity(uid api.UID) ecs.Entity {
	fx.tb.Helper()
	e, ok := fx.w.ByUID(uid)
	if !ok {
		fx.tb.Fatalf("no entity %d", uid)
	}
	return e
}

func (fx *townFixture) wait(ticks int64) {
	fx.tb.Helper()
	events, err := fx.g.Apply(api.Wait{Source: fx.g.Current(), Until: api.WaitTicks, Ticks: ticks})
	if err != nil {
		fx.tb.Fatal(err)
	}
	for _, event := range events {
		fx.announced = append(fx.announced, event.EventKind())
	}
}

func (fx *townFixture) stored() int {
	return inventory.Count(fx.w, fx.entity(fx.cistern), waterItem, 0)
}

func (fx *townFixture) thirst(uid api.UID) float64 {
	return ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.entity(uid)).Levels[water]
}

func (fx *townFixture) distanceToLake(uid api.UID) int {
	at := ecs.NewMap[comp.Pos](fx.w.ECS).Get(fx.entity(uid)).At
	return space.CellDistance(at, townLake)
}

func TestHaulersFillTheCisternAndResidentsDrinkFromIt(t *testing.T) {
	fx := newTownFixture(t, "0")
	for range 60 {
		if fx.stored() >= 8 {
			break
		}
		fx.wait(50)
	}
	if got := fx.stored(); got < 8 {
		t.Fatalf("cistern holds %d water after hauling, want at least 8", got)
	}
	resident := fx.residents[0]
	ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.entity(resident)).Levels[water] = 11
	before := fx.stored()
	for range 20 {
		if fx.thirst(resident) < 6 {
			break
		}
		fx.wait(20)
	}
	if got := fx.thirst(resident); got >= 6 {
		t.Errorf("resident's thirst = %v, want it drunk down from 11", got)
	}
	if fx.stored() >= before+fx.hauled() {
		t.Errorf("cistern holds %d, want it lowered by the drinking", fx.stored())
	}
}

func (fx *townFixture) hauled() int {
	total := 0
	for _, uid := range fx.haulers {
		total += inventory.Count(fx.w, fx.entity(uid), waterItem, 0)
	}
	return total
}

func TestWhenTheHaulersDieTheCisternEmptiesAndResidentsGoForTheLake(t *testing.T) {
	fx := newTownFixture(t, "1")
	for range 60 {
		if fx.stored() >= 3 {
			break
		}
		fx.wait(50)
	}
	for _, uid := range fx.haulers {
		kill := contenttest.Do("damage", "parts", "self:torso", "amount", "1000")
		if err := effects.Apply(
			&effects.Context{World: fx.w, Source: fx.entity(uid)},
			[]content.EffectRef{kill},
		); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := fx.w.Bus.Drain(fx.w); err != nil {
		t.Fatal(err)
	}
	fx.announced = nil
	levels := func(uid api.UID) map[api.ContentID]float64 {
		return ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.entity(uid)).Levels
	}
	for range 80 {
		if fx.stored() == 0 {
			break
		}
		for _, uid := range fx.residents {
			levels(uid)[water] = 12
		}
		fx.wait(20)
	}
	if got := fx.stored(); got != 0 {
		t.Fatalf("cistern still holds %d water", got)
	}
	peak := 0.0
	for range 120 {
		for _, uid := range fx.residents {
			peak = max(peak, fx.thirst(uid))
		}
		fx.wait(20)
	}
	if peak < 6 {
		t.Errorf("residents' thirst peaked at %v with the cistern empty, want it to rise", peak)
	}
	for _, uid := range fx.residents {
		if got := fx.distanceToLake(uid); got > 3 {
			t.Errorf("resident %d stands %d from the lake, want them gone there for water", uid, got)
		}
	}
	for _, kind := range fx.announced {
		if strings.Contains(kind, "empt") || strings.Contains(kind, "abandon") || strings.Contains(kind, "leave") {
			t.Errorf("an event %q announced the town running dry", kind)
		}
	}
}

func TestResidentsCanTellEachOtherAFact(t *testing.T) {
	fx := newTownFixture(t, "0")
	speaker, hearer := fx.entity(fx.residents[0]), fx.entity(fx.residents[1])
	const subject = api.UID(901)
	cfg := fx.w.Content.Agents()
	knowledge.Learn(fx.w, speaker, api.Fact{
		Subject: subject, Claim: spokenClaim, Value: spokenValue, Origin: cfg.SeenOrigin, Confidence: 1,
	})
	intent := actions.Intent{Actor: speaker, Action: cfg.ChatAction, Target: hearer}
	if err := actions.Start(fx.w, intent); err != nil {
		t.Fatal(err)
	}
	fx.wait(6)
	if facts := knowledge.About(fx.w, hearer, subject); len(facts) != 1 || facts[0].Origin != cfg.ToldOrigin {
		t.Errorf("hearer facts = %v, want one told fact", facts)
	}
}

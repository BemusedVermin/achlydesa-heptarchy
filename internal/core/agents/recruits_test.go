package agents_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/clock"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

const (
	payDrive = "drive.pay"
	lees     = "item.lees"
)

type recruitFixture struct {
	tb      testing.TB
	g       *game.Game
	w       *gameworld.World
	guard   api.UID
	started []api.ContentID
}

func newRecruitFixture(tb testing.TB) *recruitFixture {
	tb.Helper()
	fx := &recruitFixture{tb: tb}
	fx.g, fx.w, _ = gametest.New(tb, 1, nil, func(cfg *game.Config) {
		cfg.Install = func(w *gameworld.World, _ *clock.Clock) error {
			setGround(w, floorGround())
			kernel.Subscribe(w.Bus, "test.started", func(_ *gameworld.World, e api.ActionStarted) {
				if e.Source == fx.guard {
					fx.started = append(fx.started, e.Action)
				}
			})
			return nil
		}
		cfg.Spawn = func(w *gameworld.World, _ *clock.Clock) error {
			placeParty(w, api.Cell{Hex: api.Hex{Q: 40, R: 44}})
			guard, err := w.Spawn("template.person.guard", &comp.Pos{At: api.Cell{Hex: api.Hex{Q: 41, R: 44}}})
			fx.guard = w.UIDOf(guard)
			return err
		}
	})
	return fx
}

func (fx *recruitFixture) entity(uid api.UID) ecs.Entity {
	fx.tb.Helper()
	e, ok := fx.w.ByUID(uid)
	if !ok {
		fx.tb.Fatalf("no entity %d", uid)
	}
	return e
}

func (fx *recruitFixture) leader() ecs.Entity { return fx.entity(fx.g.Current()) }

func (fx *recruitFixture) party() ecs.Entity {
	party, ok := anatomy.PartyOf(fx.w, fx.leader())
	if !ok {
		fx.tb.Fatal("the leader has no party")
	}
	return party
}

func (fx *recruitFixture) member() bool {
	_, ok := anatomy.PartyOf(fx.w, fx.entity(fx.guard))
	return ok
}

func (fx *recruitFixture) pay() float64 {
	level := ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.entity(fx.guard)).Levels[payDrive]
	return level
}

func (fx *recruitFixture) setPay(level float64) {
	ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.entity(fx.guard)).Levels[payDrive] = level
}

func (fx *recruitFixture) do(action api.ContentID) {
	fx.tb.Helper()
	intent := actions.Intent{Actor: fx.leader(), Action: action, Target: fx.entity(fx.guard)}
	if ok, reason := actions.Validate(fx.w, intent); !ok {
		fx.tb.Fatalf("%s refused: %s", action, reason.ID)
	}
	if err := actions.Start(fx.w, intent); err != nil {
		fx.tb.Fatal(err)
	}
	fx.wait()
}

func (fx *recruitFixture) wait() {
	fx.tb.Helper()
	if _, err := fx.g.Apply(api.Wait{Source: fx.g.Current(), Until: api.WaitTicks, Ticks: 10}); err != nil {
		fx.tb.Fatal(err)
	}
}

func (fx *recruitFixture) held() int {
	total := 0
	for _, stack := range ecs.NewMap[comp.Inventory](fx.w.ECS).Get(fx.party()).Stacks {
		total += stack.Count
	}
	return total
}

func (fx *recruitFixture) did(action api.ContentID) bool {
	return slices.Contains(fx.started, action)
}

func TestHiringTakesTheBundleAndJoinsTheParty(t *testing.T) {
	fx := newRecruitFixture(t)
	before := fx.held()
	fx.do("action.hire")
	if !fx.member() {
		t.Fatal("the guard did not join the party")
	}
	if got := before - fx.held(); got != 2 {
		t.Errorf("hire took %d lees, want 2", got)
	}
	guard := fx.entity(fx.guard)
	if got := inventory.Count(fx.w, guard, lees, 0); got != 2 {
		t.Errorf("recruit holds %d lees, want the bundle", got)
	}
	if got := ecs.NewMap[comp.Allegiance](fx.w.ECS).Get(guard).Faction; got != "faction.party" {
		t.Errorf("recruit faction %q, want the party's", got)
	}
	if got := ecs.NewMap[comp.Actor](fx.w.ECS).Get(guard).Controller; got != "follow" {
		t.Errorf("recruit controller %q, want follow", got)
	}
}

func TestAFullPartyCannotHire(t *testing.T) {
	fx := newRecruitFixture(t)
	fx.w.Content.Party()
	state := ecs.NewMap[comp.Party](fx.w.ECS).Get(fx.party())
	if _, err := fx.w.Spawn("template.person.guard", &comp.Pos{At: api.Cell{Hex: api.Hex{Q: 40, R: 43}}}); err != nil {
		t.Fatal(err)
	}
	for range fx.w.Content.Party().Slots - len(state.Order) {
		extra, err := fx.w.Spawn("template.person.salken", &comp.Pos{At: api.Cell{Hex: api.Hex{Q: 40, R: 44}}})
		if err != nil {
			t.Fatal(err)
		}
		anatomy.Join(fx.w, fx.party(), extra)
	}
	intent := actions.Intent{Actor: fx.leader(), Action: "action.hire", Target: fx.entity(fx.guard)}
	if ok, _ := actions.Validate(fx.w, intent); ok {
		t.Error("a full party hired")
	}
}

func TestAnUnpaidRecruitGrumblesThenWalksOffWithItsInventory(t *testing.T) {
	fx := newRecruitFixture(t)
	fx.do("action.hire")
	fx.setWeights(0.1, 0)
	fx.setPay(5)
	for range 20 {
		fx.wait()
		if fx.did("action.grumble") {
			break
		}
	}
	if !fx.did("action.grumble") {
		t.Fatal("the recruit never grumbled")
	}
	if !fx.member() {
		t.Fatal("the recruit quit before it had grumbled out")
	}
	fx.setPay(9)
	for range 20 {
		fx.wait()
		if !fx.member() {
			break
		}
	}
	if fx.member() {
		t.Fatal("the recruit never quit")
	}
	guard := fx.entity(fx.guard)
	if got := ecs.NewMap[comp.Allegiance](fx.w.ECS).Get(guard).Faction; got != "faction.deserters" {
		t.Errorf("deserter faction %q", got)
	}
	if got := inventory.Count(fx.w, guard, lees, 0); got != 2 {
		t.Errorf("deserter holds %d lees, want what it was given", got)
	}
	if anatomy.Hostile(fx.w, fx.leader(), guard) {
		t.Error("a deserter is hostile to the party")
	}
	if got := ecs.NewMap[comp.Actor](fx.w.ECS).Get(guard).Controller; got != "mind" {
		t.Errorf("deserter controller %q, want mind", got)
	}
}

func TestTheHireOptionNamesItsPrice(t *testing.T) {
	fx := newRecruitFixture(t)
	view, err := fx.g.View()
	if err != nil {
		t.Fatal(err)
	}
	for _, option := range view.Options {
		if cmd, ok := option.Command.(api.Do); ok && cmd.Action == "action.hire" {
			if !strings.Contains(option.Label, "2 lees") {
				t.Errorf("hire label %q does not name its price", option.Label)
			}
			return
		}
	}
	t.Fatal("no hire option in the view")
}

func TestAPaidRecruitStays(t *testing.T) {
	fx := newRecruitFixture(t)
	fx.do("action.hire")
	fx.setPay(9)
	fx.do("action.pay")
	if got := fx.pay(); got >= 2 {
		t.Errorf("pay drive %v after paying, want it met", got)
	}
	for range 10 {
		fx.wait()
	}
	if !fx.member() {
		t.Error("a paid recruit quit")
	}
	if fx.did("action.quit") {
		t.Error("a paid recruit planned to quit")
	}
}

func (fx *recruitFixture) setWeights(greed, loyalty float64) {
	weights := ecs.NewMap[comp.Drives](fx.w.ECS).Get(fx.entity(fx.guard)).Weights
	weights["drive.greed"] = greed
	weights["drive.loyalty"] = loyalty
	weights[payDrive] = 1
}

func (fx *recruitFixture) feedParty() {
	carriers := ecs.NewMap[comp.Drives](fx.w.ECS)
	for _, member := range anatomy.Members(fx.w, fx.party()) {
		if member == fx.entity(fx.guard) || !carriers.Has(member) {
			continue
		}
		for id := range carriers.Get(member).Levels {
			carriers.Get(member).Levels[id] = 0
		}
	}
}

func (fx *recruitFixture) waitsUntilGone() int {
	for i := range 400 {
		fx.feedParty()
		fx.wait()
		if !fx.member() {
			return i
		}
	}
	fx.tb.Fatal("the recruit never left")
	return 0
}

func TestAGreedyRecruitRobsTheParty(t *testing.T) {
	fx := newRecruitFixture(t)
	fx.do("action.hire")
	fx.setWeights(1.5, 0)
	before := fx.held()
	fx.setPay(9)
	fx.waitsUntilGone()
	if !fx.did("action.rob") {
		t.Fatal("the recruit left without robbing")
	}
	if fx.held() >= before {
		t.Errorf("the party holds %d items, want fewer than %d", fx.held(), before)
	}
	robber := ecs.NewMap[comp.Inventory](fx.w.ECS).Get(fx.entity(fx.guard))
	total := 0
	for _, stack := range robber.Stacks {
		total += stack.Count
	}
	if total <= 2 {
		t.Errorf("the robber holds %d items, want more than its hire bundle", total)
	}
}

func TestAnUngreedyRecruitQuitsWithoutTaking(t *testing.T) {
	fx := newRecruitFixture(t)
	fx.do("action.hire")
	fx.setWeights(0.1, 0)
	before := fx.held()
	fx.setPay(9)
	fx.waitsUntilGone()
	if fx.did("action.rob") {
		t.Error("an ungreedy recruit robbed")
	}
	if got := fx.held(); got != before {
		t.Errorf("the party holds %d items, want %d", got, before)
	}
}

func TestALoyalRecruitStaysLonger(t *testing.T) {
	waits := func(loyalty float64) int {
		fx := newRecruitFixture(t)
		fx.do("action.hire")
		fx.setWeights(0.1, loyalty)
		fx.setPay(0)
		return fx.waitsUntilGone()
	}
	low := waits(0.1)
	high := waits(1)
	if high-low < 48 {
		t.Errorf("loyal recruit left after %d waits, disloyal after %d, want a gap of days", high, low)
	}
}

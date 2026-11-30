package game_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// hiring starts the Reaper alone beside a person of the template ("x"), carrying the stacks.
func hiring(t *testing.T, template api.ContentID, stacks []content.StackDef, edits ...func(*content.Bundle)) *scene {
	t.Helper()
	all := append([]func(*content.Bundle){
		soloParty, contenttest.NoPartyNeeds, ring(template), carrying(stacks...),
	}, edits...)
	return newScene(t, 1, all...)
}

// recruitOption is the option that starts the action on the body.
func (s *scene) recruitOption(action api.ContentID, target api.UID) (api.Option, bool) {
	s.tb.Helper()
	for _, o := range s.view().Options {
		if do, ok := o.Command.(api.Do); ok && do.Action == action && do.Target == target {
			return o, true
		}
	}
	return api.Option{}, false
}

func (s *scene) member(uid api.UID) bool {
	s.tb.Helper()
	return slices.ContainsFunc(s.view().Party.Members, func(m api.MemberView) bool { return m.UID == uid })
}

// hire hires the person and waits for the hire to land.
func (s *scene) hire(uid api.UID) {
	s.tb.Helper()
	o, ok := s.recruitOption("action.hire", uid)
	if !ok || !o.Enabled {
		s.tb.Fatalf("hire = %+v, want it offered", o)
	}
	s.apply(o.Command)
	s.wait(6)
	if !s.member(uid) {
		s.tb.Fatal("the hired person did not join the party")
	}
}

// unpaid waits phase by phase until the recruit has left the party, and returns how many phases that took.
func (s *scene) unpaid(uid api.UID) int {
	s.tb.Helper()
	for phase := range 80 {
		if !s.member(uid) {
			return phase
		}
		s.toMember(s.leader())
		s.choose(api.OptionWaitPhase)
	}
	s.tb.Fatal("the unpaid recruit never left")
	return 0
}

func TestHiringNamesThePriceTakesItAndJoinsTheParty(t *testing.T) {
	s := hiring(t, "template.person.guard", []content.StackDef{{Item: "item.lees", Count: 2}})
	guard := s.body("A guard").UID
	o, _ := s.recruitOption("action.hire", guard)
	if !strings.Contains(o.Label, "for 2 lees") {
		t.Errorf("hire label %q, want it to name the price", o.Label)
	}
	s.hire(guard)
	if o, ok := s.recruitOption("action.hire", guard); ok && o.Enabled {
		t.Errorf("hire is still offered for a member: %+v", o)
	}
	if _, ok := s.recruitOption("action.pay", guard); !ok {
		t.Error("paying the recruit is not offered")
	}
}

func TestHiringIsRefusedWithoutThePriceOrAFreePlace(t *testing.T) {
	for _, tt := range []struct {
		name   string
		stacks []content.StackDef
		slots  int
		reason string
	}{
		{"too poor", []content.StackDef{{Item: "item.lees", Count: 1}}, 4, "The party lacks"},
		{"full", []content.StackDef{{Item: "item.lees", Count: 2}}, 1, "The party has no free place."},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := hiring(t, "template.person.guard", tt.stacks, func(b *content.Bundle) { b.Party.Slots = tt.slots })
			o, _ := s.recruitOption("action.hire", s.body("A guard").UID)
			if o.Enabled || !strings.HasPrefix(o.Reason, tt.reason) {
				t.Errorf("hire = %+v, want it refused: %s", o, tt.reason)
			}
		})
	}
}

func TestAnUnpaidRecruitGrumblesThenQuitsAndAPaidOneStays(t *testing.T) {
	s := hiring(t, "template.person.guard", []content.StackDef{{Item: "item.lees", Count: 12}})
	guard := s.body("A guard").UID
	s.hire(guard)
	for range 12 {
		s.toMember(s.leader())
		if o, ok := s.recruitOption("action.pay", guard); ok && o.Enabled {
			s.apply(o.Command)
		}
		s.toMember(s.leader())
		s.choose(api.OptionWaitPhase)
	}
	if !s.member(guard) {
		t.Fatal("a recruit paid every phase left")
	}
	s.unpaid(guard)
	if !started(s.events, "action.grumble", 0) || !started(s.events, "action.quit", 0) {
		t.Errorf("the recruit left without grumbling and quitting: %v", all[api.ActionStarted](s.events))
	}
	if body, seen := findBody(s.view(), "A guard"); seen && (body.Member || body.Hostile) {
		t.Errorf("the deserter is %+v, want neither a member nor an enemy", body)
	}
}

func TestAGreedyRecruitRobsThePartyAndALoyalOneStaysLonger(t *testing.T) {
	phases := func(template api.ContentID, loyalty float64) (int, bool) {
		s := hiring(t, template, []content.StackDef{{Item: "item.lees", Count: 6}, {Item: "item.coal", Count: 9}},
			func(b *content.Bundle) {
				contenttest.Edit(b.Templates, string(template), func(r *content.Template) {
					r.Drives["drive.loyalty"] = loyalty
				})
			})
		uid := s.view().Bodies.Bodies[1].UID
		s.hire(uid)
		return s.unpaid(uid), started(s.events, "action.rob", 0)
	}
	if _, robbed := phases("template.person.miner", 0.4); !robbed {
		t.Error("the greedy miner left without robbing the party")
	}
	disloyal, robbed := phases("template.person.guard", 0.1)
	loyal, _ := phases("template.person.guard", 1)
	if robbed {
		t.Error("the guard, who is not greedy, robbed the party")
	}
	if loyal <= disloyal {
		t.Errorf(
			"the loyal guard left after %d phases, the disloyal one after %d; want the loyal to stay longer",
			loyal,
			disloyal,
		)
	}
}

func TestAGraftedDeserterTakesThePieceWithIt(t *testing.T) {
	s := hiring(t, "template.person.guard", []content.StackDef{
		{Item: "item.lees", Count: 2}, {Item: "item.serilmen_arm", Count: 1},
	}, func(b *content.Bundle) {
		contenttest.Edit(b.Items, "item.serilmen_arm", func(item *content.Item) { item.Triggers = nil })
	})
	guard := s.body("A guard").UID
	s.hire(guard)
	s.readyTo(s.leader())
	o, ok := s.recruitOption("action.graft", guard)
	if !ok || !o.Enabled {
		t.Fatalf("graft = %+v, want it offered", o)
	}
	s.apply(o.Command)
	s.wait(8)
	s.unpaid(guard)
	deserter, seen := findBody(s.view(), "A guard")
	if !seen {
		t.Fatal("the deserter walked out of sight")
	}
	if !slices.ContainsFunc(deserter.Channels, func(c api.ChannelView) bool { return c.Graft }) {
		t.Error("the deserter left without its graft")
	}
}

func TestATamedClayTakesThePartItSeversAndOnlyHumansTakeAGraft(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, dummyRing,
		carrying(content.StackDef{Item: "item.bone", Count: 3}, content.StackDef{Item: "item.lees", Count: 2},
			content.StackDef{Item: "item.serilmen_arm", Count: 1}),
		arena(map[string]api.ContentID{
			"t": "template.creature.tamed_clay", "g": "template.person.guard", "d": "template.test.dummy",
		}, []string{
			"#########",
			"#..t....#",
			"#..@d...#",
			"#..g....#",
			"#########",
		}))
	clay, guard, dummy := s.body("A tamed moving clay").UID, s.body("A guard").UID, s.body("Dummy").UID
	s.hire(clay)
	s.readyTo(s.leader())
	s.hire(guard)
	s.readyTo(s.leader())
	if _, ok := s.recruitOption("action.graft", clay); ok {
		t.Error("a graft onto the tamed clay is offered")
	}
	if o, ok := s.recruitOption("action.graft", guard); !ok || !o.Enabled {
		t.Errorf("a graft onto the guard = %+v, want it offered", o)
	}
	s.choose(api.ControlOption(api.ControlIndividual))
	s.toMember(clay)
	before := len(bodyByUID(t, s.view(), clay).Channels)
	s.attack("sever", "type.cut", dummy, "arm")
	s.wait(4)
	if !has(s.events, func(e api.PartAttached) bool { return e.From == api.AttachedFromSevered }) ||
		len(bodyByUID(t, s.view(), clay).Channels) != before+1 {
		t.Errorf("the tamed clay did not take the arm it cut: %v", s.events)
	}
}

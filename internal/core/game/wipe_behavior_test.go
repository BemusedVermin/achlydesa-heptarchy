package game_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// beastPit starts both members under the player's hand beside a hunting beast, with the members'
// plot armor as given.
func beastPit(t *testing.T, reaperProtected, salkenProtected bool) (s *scene, reaper, salken api.UID) {
	t.Helper()
	s = newScene(t, 1, contenttest.NoPartyNeeds, arena(
		map[string]api.ContentID{"b": "template.creature.beast"}, []string{
			"#########",
			"#.......#",
			"#..@..b.#",
			"#.......#",
			"#########",
		}), func(b *content.Bundle) {
		contenttest.Edit(
			b.Templates,
			"template.person.reaper",
			func(p *content.Template) { p.Protected = reaperProtected },
		)
		contenttest.Edit(
			b.Templates,
			"template.person.salken",
			func(p *content.Template) { p.Protected = salkenProtected },
		)
	})
	s.choose(api.ControlOption(api.ControlIndividual))
	members := s.view().Party.Members
	return s, members[0].UID, members[1].UID
}

// cutDown has the Reaper strike the Salken's torso until it is out of the fight.
func (s *scene) cutDown(reaper, salken api.UID) {
	s.tb.Helper()
	out := func() bool {
		return has(s.events, func(e api.BodyDowned) bool { return e.Body == salken }) ||
			has(s.events, func(e api.BodyDied) bool { return e.Body == salken })
	}
	for range 10 {
		if out() {
			return
		}
		s.readyTo(reaper)
		s.attack("strike", "type.cut", salken, "torso")
		s.wait(3)
	}
	s.tb.Fatalf("the Salken never went down: %v", s.events)
}

// beaten waits while the beast takes the Reaper out of the fight.
func (s *scene) beaten() {
	s.tb.Helper()
	wiped := func() bool { return has(s.events, anyEvent[api.PartyWiped]) }
	for range 400 {
		if wiped() {
			return
		}
		s.apply(api.Wait{Source: s.g.Current(), Until: api.WaitTicks, Ticks: 5})
	}
	s.tb.Fatalf("the beast never wiped the party out: %v", s.view().Log)
}

func TestAProtectedMemberIsDownedAndAWipedPartyWakesOnlyWhenThePlayerChooses(t *testing.T) {
	s, reaper, salken := beastPit(t, true, true)
	s.cutDown(reaper, salken)
	if has(s.events, anyEvent[api.BodyDied]) || has(s.events, anyEvent[api.PartyWiped]) {
		t.Fatalf("events = %v, want the Salken downed and the party standing", s.events)
	}
	if o, ok := s.option(api.LeadOption(salken)); ok && o.Enabled {
		t.Errorf("the downed member is offered the lead: %+v", o)
	}
	s.beaten()
	view := s.view()
	if view.Wipe == nil || !view.Wipe.CanWake || len(view.Options) != 1 || view.Options[0].ID != api.OptionWake {
		t.Fatalf("wipe = %+v, options = %v; want the wipe screen with the wake option alone", view.Wipe, view.Options)
	}
	wiped := view.Tick
	events := s.apply(api.Wait{Source: reaper, Until: api.WaitTicks, Ticks: 1})
	if len(events) != 1 || events[0].(api.Rejected).Reason.ID != "text.game.lost" {
		t.Errorf("events = %v, want a wait on the wipe screen refused", events)
	}
	if got := s.view().Tick; got != wiped {
		t.Errorf("time moved from %d to %d on the wipe screen", wiped, got)
	}
	if !has(s.apply(view.Options[0].Command), anyEvent[api.PartyWoke]) {
		t.Fatal("the wake option did not wake the party")
	}
	view = s.view()
	if view.Wipe != nil || view.Tick < wiped+600 {
		t.Errorf("wipe = %+v at tick %d, want it gone and the wake ticks spent after %d", view.Wipe, view.Tick, wiped)
	}
	for _, member := range []api.UID{reaper, salken} {
		for _, c := range bodyByUID(t, view, member).Channels {
			if c.Integrity != c.MaxIntegrity {
				t.Errorf(
					"member %d's %s is %d of %d after waking, want it mended",
					member,
					c.Slot,
					c.Integrity,
					c.MaxIntegrity,
				)
			}
		}
	}
}

func TestAPartyWithNobodyDownedStaysLost(t *testing.T) {
	s, reaper, salken := beastPit(t, false, false)
	s.cutDown(reaper, salken)
	if !has(s.events, func(e api.BodyDied) bool { return e.Body == salken }) {
		t.Fatal("the unprotected Salken was not killed")
	}
	s.beaten()
	view := s.view()
	if view.Wipe == nil || view.Wipe.CanWake || len(view.Options) != 0 {
		t.Errorf("wipe = %+v, options = %v; want a wipe nobody can wake from", view.Wipe, view.Options)
	}
	if events := s.apply(
		api.Wake{},
	); len(events) != 1 ||
		events[0].(api.Rejected).Reason.ID != "text.game.cannot_wake" {
		t.Errorf("events = %v, want the wake refused", events)
	}
}

func TestWakingWithADeadLeaderHandsTheLeadToTheLiving(t *testing.T) {
	s, reaper, salken := beastPit(t, false, true)
	s.cutDown(reaper, salken)
	s.beaten()
	if !has(s.events, func(e api.BodyDied) bool { return e.Body == reaper }) {
		t.Fatal("the unprotected Reaper did not die")
	}
	events := s.apply(s.view().Options[0].Command)
	if !has(events, func(e api.LeaderChanged) bool { return e.Leader == salken }) {
		t.Errorf("events = %v, want the Salken to lead", events)
	}
	if members := s.view().Party.Members; members[0].UID != salken || !members[0].Leader {
		t.Errorf("members = %+v, want the Salken first, leading", members)
	}
}

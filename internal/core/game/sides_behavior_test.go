package game_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// hall is the test content's start in the hall with its moving clay standing still, the party free of
// needs.
func hall(edits ...func(*content.Bundle)) []func(*content.Bundle) {
	return append([]func(*content.Bundle){contenttest.NoPartyNeeds, still("template.creature.moving_clay")}, edits...)
}

// walkEastUntilAlert steps the leader east until an alert starts, and returns it.
func (s *scene) walkEastUntilAlert() api.AlertStarted {
	s.tb.Helper()
	for range 8 {
		s.stepLeader("e")
		for _, started := range all[api.AlertStarted](s.events) {
			return started
		}
	}
	s.tb.Fatal("eight steps east never raised the alert")
	return api.AlertStarted{}
}

func TestAHostileInSightRaisesTheAlertAndTakesEachMemberInHand(t *testing.T) {
	s := newScene(t, 1, hall()...)
	if party := s.view().Party; party.Alert || party.Control != api.ControlFollow {
		t.Fatalf("party at the start = alert %v, control %q; want calm and following", party.Alert, party.Control)
	}
	started := s.walkEastUntilAlert()
	if clay, _ := findBody(s.view(), "Moving clay"); started.Hostile != clay.UID || !clay.Hostile {
		t.Errorf("the alert names %d, want the hostile clay %+v", started.Hostile, clay)
	}
	party := s.view().Party
	if !party.Alert || party.Control != api.ControlIndividual ||
		!slices.Contains(party.Status, "ALERT: hostile in sight") {
		t.Errorf("party = %+v, want alert, individual control and the alert on the status line", party)
	}
	if !has(s.events, func(c api.ControlChanged) bool { return c.By == api.ControlByAlert }) {
		t.Error("no control change by the alert")
	}
}

func TestTheAlertEndsAfterTheCalmSpellAndOnlyAnAlertsModeIsUndone(t *testing.T) {
	for _, tt := range []struct {
		name       string
		individual bool
		want       string
	}{
		{"lead and follow resume", false, api.ControlFollow},
		{"a chosen mode stays", true, api.ControlIndividual},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newScene(t, 1, hall(soloParty)...)
			if tt.individual {
				s.choose(api.ControlOption(api.ControlIndividual))
			}
			s.walkEastUntilAlert()
			for range 6 {
				if _, seen := findBody(s.view(), "Moving clay"); !seen {
					break
				}
				s.stepLeader("w")
			}
			start := s.view().Tick
			alertEnded := func() bool { return has(s.events, anyEvent[api.AlertEnded]) }
			if alertEnded() {
				t.Fatal("the alert ended with the clay in sight")
			}
			if !s.within(200, alertEnded) {
				t.Fatal("the alert never ended out of sight")
			}
			if waited := s.view().Tick - start; waited < 30 {
				t.Errorf("the alert ended %d ticks out of sight, want the calm spell of 30", waited)
			}
			if party := s.view().Party; party.Alert || party.Control != tt.want {
				t.Errorf("party = alert %v, control %q; want calm and %q", party.Alert, party.Control, tt.want)
			}
		})
	}
}

func TestThereIsNoSightThroughRock(t *testing.T) {
	s := newScene(t, 1, soloParty, still("template.creature.moving_clay"), arena(
		map[string]api.ContentID{"x": "template.creature.moving_clay"}, []string{
			"#########",
			"#...#...#",
			"#.@.#.x.#",
			"#...#...#",
			"#########",
		}))
	s.wait(5)
	if _, seen := findBody(s.view(), "Moving clay"); seen || s.view().Party.Alert {
		t.Error("the clay behind the wall is in sight")
	}
}

func TestAHunterClosesInAndItsSwingIsAThreatUntilItLands(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, arena(
		map[string]api.ContentID{"x": "template.creature.moving_clay"}, []string{
			"###########",
			"#.........#",
			"#.@.....x.#",
			"#.........#",
			"###########",
		}))
	reaper := s.leader()
	var threat api.ThreatView
	threatened := func() bool {
		threats := s.view().Bodies.Threats
		if len(threats) > 0 {
			threat = threats[0]
		}
		return len(threats) > 0
	}
	if !s.until(200, threatened) {
		t.Fatal("the clay never swung at the Reaper")
	}
	clay := s.body("Moving clay").UID
	if !has(s.events, func(m api.Moved) bool { return m.Source == clay }) {
		t.Error("the clay swung without closing in")
	}
	if threat.Attacker != clay || threat.Target != reaper || threat.Tick <= s.view().Tick {
		t.Errorf("threat = %+v, want the clay's swing at the Reaper, still to land", threat)
	}
	s.wait(threat.Tick - s.view().Tick)
	if !has(s.events, func(e api.PartDamaged) bool { return e.Source == clay && e.Body == reaper }) {
		t.Error("the swing did not land on the Reaper")
	}
	if threats := s.view().Bodies.Threats; slices.ContainsFunc(
		threats,
		func(th api.ThreatView) bool { return th.Tick == threat.Tick },
	) {
		t.Errorf("threats = %+v, want the landed swing gone", threats)
	}
}

func TestASwingMissesATargetThatStepsOutOfReach(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, contenttest.StepOnlyParty, arena(
		map[string]api.ContentID{"x": "template.creature.moving_clay"}, []string{
			"###########",
			"#.........#",
			"#.@.....x.#",
			"#.........#",
			"###########",
		}))
	threatened := func() bool { return len(s.view().Bodies.Threats) > 0 }
	if !s.until(200, threatened) {
		t.Fatal("the clay never swung")
	}
	swing := s.view().Bodies.Threats[0]
	s.toMember(s.leader())
	s.choose(api.StepOption("w"))
	s.wait(swing.Tick - s.view().Tick)
	if !has(s.events, func(e api.ActionMissed) bool { return e.Source == swing.Attacker && e.Tick == swing.Tick }) {
		t.Errorf("the swing at tick %d did not miss: %v", swing.Tick, s.events)
	}
}

func TestInASoopOneCellWideOnlyTheFrontMemberReaches(t *testing.T) {
	s := newScene(t, 1, still("template.creature.moving_clay"), contenttest.NoPartyNeeds, arena(
		map[string]api.ContentID{"x": "template.creature.moving_clay"}, []string{
			"########",
			"#..@x..#",
			"########",
		}))
	clay := s.body("Moving clay").UID
	members := s.view().Party.Members
	for _, member := range members {
		s.toMember(member.UID)
		o, reaches := s.attackOption("strike", "type.cut", clay, "legs")
		if front := member.UID == members[0].UID; reaches != front || (reaches && !o.Enabled) {
			t.Errorf("member %s reaches the clay: %v, want %v", member.Name, reaches, front)
		}
	}
}

func TestLosingAVitalPartKillsABodyAndLeavesACorpse(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	s.attack("strike", "type.cut", dummy, "torso")
	s.wait(4)
	if !has(s.events, func(e api.BodyDied) bool { return e.Body == dummy }) {
		t.Fatalf("a Cut Strike through the torso did not kill: %v", s.events)
	}
	if !slices.ContainsFunc(
		s.view().Map.Entities,
		func(e api.EntityView) bool { return e.UID == dummy && e.Glyph == "%" },
	) {
		t.Error("the dead dummy is not drawn as a corpse")
	}
}

func TestHostileFactionsFightEachOtherOutOfTheirSight(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, arena(
		map[string]api.ContentID{"c": "template.creature.moving_clay", "b": "template.creature.beast"}, []string{
			"###########",
			"#...#.....#",
			"#.@.#.cb..#",
			"#...#.....#",
			"###########",
		}))
	reaper := s.leader()
	fought := func() bool {
		return has(
			s.events,
			func(e api.PartDamaged) bool { return e.Source != 0 && e.Source != reaper && e.Body != reaper },
		)
	}
	if !s.within(200, fought) {
		t.Error("the clay and the beast never fought")
	}
}

func TestACrawlingPartOfAPreEntropyThingFightsOnItsOwn(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, ring("template.creature.remnant"),
		still("template.creature.remnant"), func(b *content.Bundle) {
			contenttest.Edit(
				b.Templates,
				"template.creature.remnant",
				func(r *content.Template) { r.Triggers[0].If = "" },
			)
		})
	remnant := s.body("The remnant").UID
	s.attack("sever", "type.rot", remnant, "arm")
	s.wait(3)
	arm, crawled := findBody(s.view(), "A crawling arm")
	if !crawled || !arm.Hostile {
		t.Fatalf("no hostile crawling arm in sight after the Sever: %v", s.events)
	}
	attacked := func() bool { return has(s.events, func(e api.ActionStarted) bool { return e.Source == arm.UID }) }
	if !s.until(60, attacked) {
		t.Error("the crawling arm never swung")
	}
}

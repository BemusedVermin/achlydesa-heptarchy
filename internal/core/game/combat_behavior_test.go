package game_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// dummyRing is ring with the test dummy, which stands idle and is nobody's enemy.
func dummyRing(bundle *content.Bundle) {
	contenttest.Edit(bundle.Templates, "template.test.dummy", func(dummy *content.Template) {
		dummy.Faction = new(api.ContentID("faction.town"))
	})
	ring("template.test.dummy")(bundle)
}

// ring is a small room with the party on "@" and a body of the template on "x", next to it.
func ring(template api.ContentID) func(*content.Bundle) {
	return arena(map[string]api.ContentID{"x": template}, []string{
		"#########",
		"#.......#",
		"#..@x...#",
		"#.......#",
		"#########",
	})
}

// attackOption finds the option that starts the form ("action." + form) with the type, at the
// slot of the target; an empty type or slot matches any.
func (s *scene) attackOption(form, typ string, target api.UID, slot string) (api.Option, bool) {
	s.tb.Helper()
	view := s.view()
	var part api.UID
	if slot != "" {
		body := bodyByUID(s.tb, view, target)
		c, ok := channel(body, slot)
		if !ok {
			s.tb.Fatalf("%s has no %s", body.Name, slot)
		}
		part = c.UID
	}
	for _, o := range view.Options {
		do, ok := o.Command.(api.Do)
		if !ok || do.Action != api.ContentID("action."+form) || do.Target != target {
			continue
		}
		if (typ == "" || do.Choices["type"] == typ) && (slot == "" || do.TargetPart == part) {
			return o, true
		}
	}
	return api.Option{}, false
}

// attack starts the form at the target's slot and returns the events up to the next decision.
func (s *scene) attack(form, typ string, target api.UID, slot string) []api.Event {
	s.tb.Helper()
	o, ok := s.attackOption(form, typ, target, slot)
	if !ok || !o.Enabled {
		s.tb.Fatalf("%s %s at %d's %s is not offered: %+v", form, typ, target, slot, o)
	}
	return s.apply(o.Command)
}

func bodyByUID(tb testing.TB, view api.View, uid api.UID) api.BodyView {
	tb.Helper()
	if view.Bodies != nil {
		for _, b := range view.Bodies.Bodies {
			if b.UID == uid {
				return b
			}
		}
	}
	tb.Fatalf("no body %d in sight", uid)
	return api.BodyView{}
}

func (s *scene) integrity(uid api.UID, slot string) int {
	s.tb.Helper()
	c, ok := channel(bodyByUID(s.tb, s.view(), uid), slot)
	if !ok {
		return 0
	}
	return c.Integrity
}

func TestStrikeWearsAPartAndTakesItOffOnItsWeakness(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	events := s.attack("strike", "type.press", dummy, "torso")
	started := all[api.ActionStarted](events)
	if len(started) != 1 || started[0].Lands != started[0].Tick+3 {
		t.Errorf("started = %+v, want one Strike landing three ticks on", started)
	}
	s.wait(4)
	if got := s.integrity(dummy, "torso"); got != 2 {
		t.Errorf("torso integrity %d after a Press Strike, want 5-3", got)
	}
	s.until(10, func() bool { o, _ := s.attackOption("strike", "type.cut", dummy, "arm"); return o.Enabled })
	s.attack("strike", "type.cut", dummy, "arm")
	s.wait(4)
	if !has(s.events, func(e api.PartSevered) bool { return e.Cause == api.SeveredWorn }) {
		t.Errorf("a Cut Strike on a flesh arm did not wear it off: %v", s.events)
	}
	if has(s.events, func(e api.PartSevered) bool { return e.Cause == api.SeveredCut }) {
		t.Error("a Strike cut a part off")
	}
}

func TestSeverCutsOnAWeaknessAndOnlyWearsOtherwise(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	s.attack("sever", "type.press", dummy, "legs")
	s.wait(3)
	if got := s.integrity(dummy, "legs"); got != 2 || has(s.events, anyEvent[api.PartSevered]) {
		t.Errorf("legs integrity %d after a Press Sever, want 2 and still attached", got)
	}
	s.until(10, func() bool { o, _ := s.attackOption("sever", "type.cut", dummy, "legs"); return o.Enabled })
	s.attack("sever", "type.cut", dummy, "legs")
	s.wait(3)
	if !has(s.events, func(e api.PartSevered) bool { return e.Cause == api.SeveredCut }) {
		t.Errorf("a Cut Sever did not cut the flesh legs off: %v", s.events)
	}
	if _, ok := channel(s.body("Dummy"), "legs"); ok {
		t.Error("the severed legs still show on the body")
	}
}

func TestSweepTakesBothArmsGrazesEveryPartAndRevealsItsMaterial(t *testing.T) {
	s := newScene(t, 1, soloParty, ring("template.creature.moving_clay"), still("template.creature.moving_clay"))
	clay := s.body("Moving clay")
	for _, c := range clay.Channels {
		if c.Material != "?" {
			t.Fatalf("the clay's %s shows %q before any Sweep, want ?", c.Slot, c.Material)
		}
	}
	events := s.attack("sweep", "type.cut", clay.UID, "")
	reaper := bodyByUID(t, s.view(), s.leader())
	busy := 0
	for _, c := range reaper.Channels {
		if c.Slot == "arm" && c.FreeIn > 0 {
			busy++
		}
	}
	if busy != 2 {
		t.Errorf("%d arms busy after a Sweep starts, want both: %v", busy, events)
	}
	s.wait(6)
	clay = s.body("Moving clay")
	for _, c := range clay.Channels {
		if c.Material != "clay" || c.Integrity != c.MaxIntegrity-1 {
			t.Errorf("after the Sweep the %s is %+v, want clay, grazed by one", c.Slot, c)
		}
	}
	if len(all[api.FactNoticed](s.events)) < len(clay.Channels) {
		t.Errorf("the Sweep was noticed %d times, want once per part", len(all[api.FactNoticed](s.events)))
	}
}

func TestASweepIsNotOfferedWithOneArmBusy(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	s.attack("pin", "", dummy, "legs")
	if o, ok := s.attackOption("sweep", "type.cut", dummy, ""); ok && o.Enabled {
		t.Errorf("sweep = %+v with one arm winding up, want it not offered", o)
	}
}

// carrying gives the party only these stacks.
func carrying(stacks ...content.StackDef) func(*content.Bundle) {
	return func(bundle *content.Bundle) {
		contenttest.Edit(bundle.Templates, "template.party.main", func(party *content.Template) {
			party.Inventory = stacks
		})
	}
}

func TestSoakSpendsLakeWaterAndSeversClay(t *testing.T) {
	s := newScene(t, 1, soloParty, ring("template.creature.moving_clay"), still("template.creature.moving_clay"),
		carrying(content.StackDef{Item: "item.lake_water", Count: 1}))
	clay := s.body("Moving clay").UID
	s.attack("sever", "type.soak", clay, "legs")
	s.wait(3)
	if !has(s.events, func(e api.PartSevered) bool { return e.Cause == api.SeveredCut }) {
		t.Errorf("a Soak Sever did not cut the clay legs: %v", s.events)
	}
	s.until(10, func() bool { o, _ := s.attackOption("strike", "type.cut", clay, "head"); return o.Enabled })
	if o, ok := s.attackOption("strike", "type.soak", clay, "head"); ok && o.Enabled {
		t.Errorf("soak = %+v with the only lake water spent, want it not offered", o)
	}
}

func TestSoakAddsTwoToTheRecovery(t *testing.T) {
	recovery := func(typ string) int64 {
		s := newScene(t, 1, soloParty, ring("template.creature.moving_clay"), still("template.creature.moving_clay"))
		clay := s.body("Moving clay").UID
		s.attack("strike", typ, clay, "legs")
		s.toMember(s.leader())
		for {
			reaper := bodyByUID(t, s.view(), s.leader())
			if slices.ContainsFunc(
				reaper.Channels,
				func(c api.ChannelView) bool { return c.Slot == "arm" && c.FreeIn > 0 },
			) {
				s.wait(1)
				continue
			}
			return s.view().Tick
		}
	}
	if cut, soak := recovery("type.cut"), recovery("type.soak"); soak != cut+2 {
		t.Errorf("the arm was free at tick %d after Cut and %d after Soak, want two later", cut, soak)
	}
}

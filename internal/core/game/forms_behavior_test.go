package game_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// duo starts both members under the player's hand, the Reaper deciding, next to a body of the
// template.
func duo(t *testing.T, template api.ContentID, edits ...func(*content.Bundle)) (s *scene, reaper, salken api.UID) {
	t.Helper()
	s = newScene(t, 1, append([]func(*content.Bundle){ring(template), contenttest.NoPartyNeeds}, edits...)...)
	s.choose(api.ControlOption(api.ControlIndividual))
	members := s.view().Party.Members
	reaper, salken = members[0].UID, members[1].UID
	s.toMember(reaper)
	return s, reaper, salken
}

// busyArms counts the arms of the body that are not free.
func busyArms(body api.BodyView) int {
	busy := 0
	for _, c := range body.Channels {
		if c.Slot == "arm" && c.FreeIn > 0 {
			busy++
		}
	}
	return busy
}

func TestPinAndPressCancelASwingWindingUpAndCutDoesNot(t *testing.T) {
	for _, tt := range []struct {
		form, typ string
		canceled  bool
	}{
		{"pin", "", true},
		{"strike", "type.press", true},
		{"strike", "type.cut", false},
	} {
		t.Run(tt.form+tt.typ, func(t *testing.T) {
			s, reaper, salken := duo(t, "template.creature.moving_clay", still("template.creature.moving_clay"),
				func(b *content.Bundle) {
					contenttest.Edit(b.Actions, "action.sweep", func(sweep *content.ActionDef) { sweep.Windup = "8" })
				})
			s.choose(api.OptionWaitEvent)
			s.toMember(salken)
			s.attack("sweep", "type.cut", reaper, "")
			s.toMember(reaper)
			slot := "arm"
			if tt.form == "strike" {
				slot = "head"
			}
			s.attack(tt.form, tt.typ, salken, slot)
			s.events = nil
			s.wait(10)
			canceled := has(s.events, func(e api.ActionCanceled) bool { return e.Source == salken })
			hurt := has(s.events, func(e api.PartDamaged) bool { return e.Body == reaper })
			if canceled != tt.canceled || hurt == tt.canceled {
				t.Errorf("canceled %v, Reaper hurt %v; want canceled %v: %v", canceled, hurt, tt.canceled, s.events)
			}
		})
	}
}

func TestAPinnedPartIsLocked(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	s.attack("pin", "", dummy, "legs")
	s.wait(1)
	if legs, _ := channel(s.body("Dummy"), "legs"); !legs.Locked || legs.FreeIn == 0 {
		t.Errorf("the pinned legs are %+v, want locked", legs)
	}
}

func TestStandDelaysTheCrawlersAndReadiesTheStander(t *testing.T) {
	s, reaper, _ := duo(t, "template.test.crawler", func(b *content.Bundle) {
		contenttest.Edit(b.Templates, "template.test.crawler", func(c *content.Template) {
			c.Faction = new(api.ContentID("faction.town"))
		})
	})
	crawler := s.body("Crawler").UID
	s.attack("pin", "", crawler, "legs")
	s.wait(1)
	s.toMember(reaper)
	if busyArms(bodyByUID(t, s.view(), reaper)) == 0 {
		t.Fatal("the Pin's arm is not recovering, so the Stand has nothing to ready")
	}
	events := s.choose("stand")
	if !has(events, anyEvent[api.ChannelsDelayed]) {
		t.Errorf("events = %v, want the crawler delayed", events)
	}
	view := s.view()
	if busy := busyArms(bodyByUID(t, view, reaper)); busy != 0 {
		t.Errorf("%d of the stander's arms busy, want all ready", busy)
	}
	if !slices.Contains(bodyByUID(t, view, reaper).Statuses, "standing") {
		t.Errorf("statuses = %v, want standing", bodyByUID(t, view, reaper).Statuses)
	}
	for _, c := range bodyByUID(t, view, crawler).Channels {
		if c.FreeIn == 0 {
			t.Errorf("the crawler's %s is free after the Stand", c.Slot)
		}
	}
}

func TestGiveReadiesAnAlly(t *testing.T) {
	s, reaper, salken := duo(t, "template.creature.moving_clay", still("template.creature.moving_clay"))
	s.choose(api.OptionWaitEvent)
	s.toMember(salken)
	s.attack("pin", "", reaper, "legs")
	s.toMember(reaper)
	before := busyArms(bodyByUID(t, s.view(), salken))
	events := s.attack("give", "", salken, "")
	if !has(events, anyEvent[api.ChannelsReadied]) || busyArms(bodyByUID(t, s.view(), salken)) >= before {
		t.Errorf("Give readied nothing: %v", events)
	}
}

// grafting starts a duo carrying a piece of Serilmen and salk dust. Once grafted, the piece acts on
// its own whenever its host is ready when autonomous is set, and never otherwise.
func grafting(t *testing.T, template api.ContentID, autonomous bool) (s *scene, reaper, salken api.UID) {
	t.Helper()
	return duo(
		t,
		template,
		still(string(template)),
		carrying(
			content.StackDef{Item: "item.serilmen_arm", Count: 1},
			content.StackDef{Item: "item.salk_dust", Count: 2},
		),
		func(b *content.Bundle) {
			contenttest.Edit(b.Items, "item.serilmen_arm", func(item *content.Item) {
				if autonomous {
					item.Triggers[0].If = ""
				} else {
					item.Triggers = nil
				}
			})
		},
	)
}

// graftReaper has the Salken graft the piece onto the Reaper and returns the grafted arm.
func (s *scene) graftReaper(reaper, salken api.UID) api.ChannelView {
	s.tb.Helper()
	s.toMember(salken)
	o, ok := s.option("graft/item.serilmen_arm/" + uidText(reaper))
	if !ok {
		s.tb.Fatalf("no graft onto the Reaper in %v", s.view().Options)
	}
	s.apply(o.Command)
	s.wait(8)
	if !has(s.events, func(e api.PartAttached) bool { return e.From == api.AttachedFromInventory }) {
		s.tb.Fatalf("the graft did not fit: %v", s.events)
	}
	for _, c := range bodyByUID(s.tb, s.view(), reaper).Channels {
		if c.Graft {
			return c
		}
	}
	s.tb.Fatal("the Reaper shows no graft")
	return api.ChannelView{}
}

// readyTo waits until the member decides with both arms free.
func (s *scene) readyTo(member api.UID) {
	s.tb.Helper()
	for range 60 {
		if s.g.Current() == member && busyArms(bodyByUID(s.tb, s.view(), member)) == 0 {
			return
		}
		s.apply(api.Wait{Source: s.g.Current(), Until: api.WaitTicks, Ticks: 1})
	}
	s.tb.Fatalf("member %d never decided with both arms free: %v", member, s.events)
}

// TestAGraftNeedsAPieceFitsAGraftableAllyAndActsOnItsOwnEvenAtAnAlly pins that a graft acting on
// its own picks the host's ally first, though an enemy stands beside it.
func TestAGraftNeedsAPieceFitsAGraftableAllyAndActsOnItsOwnEvenAtAnAlly(t *testing.T) {
	s, _, _ := duo(t, "template.creature.moving_clay", still("template.creature.moving_clay"))
	if slices.ContainsFunc(
		s.view().Options,
		func(o api.Option) bool { return len(o.Path) > 0 && o.Path[0] == "Graft" },
	) {
		t.Fatal("Graft is offered with no piece carried")
	}
	s, reaper, salken := grafting(t, "template.creature.moving_clay", true)
	before := len(bodyByUID(t, s.view(), reaper).Channels)
	s.graftReaper(reaper, salken)
	if got := len(bodyByUID(t, s.view(), reaper).Channels); got != before+1 {
		t.Errorf("the Reaper has %d parts after the graft, want %d", got, before+1)
	}
	acted := func() bool {
		return has(s.events, func(e api.ActionStarted) bool { return e.Source == reaper && e.Autonomous })
	}
	if !s.until(40, acted) {
		t.Fatalf("the graft never acted on its own: %v", all[api.ActionStarted](s.events))
	}
	for _, started := range all[api.ActionStarted](s.events) {
		if started.Autonomous {
			if started.Target != salken {
				t.Errorf("the graft's first swing went at %d, want the ally %d", started.Target, salken)
			}
			break
		}
	}
}

func TestRelicIsOfferedOnlyWithAGraftAndDoesNothingToOldMatter(t *testing.T) {
	s, reaper, salken := grafting(t, "template.creature.remnant", false)
	remnant := s.body("The remnant").UID
	if o, ok := s.attackOption("strike", "type.relic", remnant, "arm"); ok {
		t.Errorf("Relic is offered before any graft: %+v", o)
	}
	s.graftReaper(reaper, salken)
	s.readyTo(reaper)
	before := s.integrity(remnant, "arm")
	s.attack("strike", "type.relic", remnant, "arm")
	s.wait(4)
	if got := s.integrity(remnant, "arm"); got != before {
		t.Errorf("a Relic Strike took old matter from %d to %d, want no change", before, got)
	}
}

func TestRotEatsAGraftHarderThanAnArm(t *testing.T) {
	s, reaper, salken := grafting(t, "template.creature.moving_clay", false)
	graft := s.graftReaper(reaper, salken)
	var arm api.ChannelView
	for _, c := range bodyByUID(t, s.view(), reaper).Channels {
		if c.Slot == "arm" && !c.Graft {
			arm = c
		}
	}
	lost := func(part api.ChannelView) int {
		s.readyTo(salken)
		for _, o := range s.view().Options {
			if do, ok := o.Command.(api.Do); ok && do.Action == "action.sever" && do.TargetPart == part.UID &&
				do.Choices["type"] == "type.rot" {
				s.apply(o.Command)
				s.wait(3)
				for _, c := range bodyByUID(t, s.view(), reaper).Channels {
					if c.UID == part.UID {
						return part.Integrity - c.Integrity
					}
				}
				return part.Integrity
			}
		}
		t.Fatalf("no Rot Sever at the Reaper's %s", part.Slot)
		return 0
	}
	if onGraft, onArm := lost(graft), lost(arm); onGraft != onArm+2 {
		t.Errorf("Rot took %d from the graft and %d from the arm, want two more from the graft", onGraft, onArm)
	}
}

func TestANameNeverRefusedLandsAndDoesNothingOnTheWrongBody(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	s.attack("strike", "type.name", dummy, "torso")
	s.wait(4)
	if got := s.integrity(dummy, "torso"); got != 5 {
		t.Errorf("a Name Strike with no name held took the torso to %d, want 5", got)
	}
}

func TestBurnHardensClay(t *testing.T) {
	s := newScene(t, 1, soloParty, ring("template.creature.moving_clay"), still("template.creature.moving_clay"))
	clay := s.body("Moving clay").UID
	s.attack("strike", "type.burn", clay, "legs")
	s.wait(4)
	legs, _ := channel(s.body("Moving clay"), "legs")
	if legs.MaxIntegrity != 12 || legs.Integrity != 7 {
		t.Errorf("burned clay legs = %d of %d, want 7 of 12", legs.Integrity, legs.MaxIntegrity)
	}
}

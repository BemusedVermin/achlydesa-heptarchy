package game_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// onlyThirst leaves the party's members thirst alone of their needs.
func onlyThirst(bundle *content.Bundle) {
	for _, id := range []string{"template.person.reaper", "template.person.salken"} {
		contenttest.Edit(bundle.Templates, id, func(p *content.Template) {
			p.Drives = map[string]float64{"drive.water": 1}
		})
	}
}

// slowed reports whether the member is under the slowed status.
func (s *scene) slowed(uid api.UID) bool {
	s.tb.Helper()
	return slices.Contains(bodyByUID(s.tb, s.view(), uid).Statuses, "slowed")
}

func TestThirstSlowsAMemberThenTakesItsTorsoUnlessItDrinks(t *testing.T) {
	for _, tt := range []struct {
		name   string
		water  int
		harmed bool
	}{
		{"nothing to drink", 0, true},
		{"lake water to drink", 3, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			stacks := []content.StackDef{{Item: "item.coal", Count: 1}}
			if tt.water > 0 {
				stacks = append(stacks, content.StackDef{Item: "item.lake_water", Count: tt.water})
			}
			s := newScene(t, 1, soloParty, onlyThirst, carrying(stacks...))
			reaper := s.leader()
			wasSlowed := false
			for range 16 {
				s.toMember(reaper)
				if s.slowed(reaper) {
					wasSlowed = true
					if o, ok := s.option("consume/item.lake_water"); ok && o.Enabled {
						s.apply(o.Command)
						s.toMember(reaper)
					}
				}
				s.choose(api.OptionWaitPhase)
			}
			harmed := s.integrity(reaper, "torso") < 5
			if !wasSlowed || harmed != tt.harmed {
				t.Errorf("slowed %v, torso harmed %v; want slowed and harmed %v", wasSlowed, harmed, tt.harmed)
			}
		})
	}
}

func TestRestingByABedMendsAPartButNeverRegrowsASeveredOne(t *testing.T) {
	bed := func(bundle *content.Bundle) {
		contenttest.Edit(bundle.Places, "place.test.arena", func(p *content.PlaceDef) {
			p.Marks["b"] = "bed"
			p.Affordances = map[string][]api.ContentID{"b": {"affordance.rest"}}
			p.Layers[0].Rows[3] = "#..b....#"
		})
	}
	s, reaper, salken := duo(t, "template.test.dummy", bed)
	s.choose(api.OptionWaitEvent)
	s.readyTo(salken)
	arms := []api.ChannelView{}
	for _, c := range bodyByUID(t, s.view(), reaper).Channels {
		if c.Slot == "arm" {
			arms = append(arms, c)
		}
	}
	for _, step := range []struct {
		typ  string
		part api.ChannelView
	}{{"type.press", arms[0]}, {"type.cut", arms[1]}} {
		s.readyTo(salken)
		for _, o := range s.view().Options {
			if do, ok := o.Command.(api.Do); ok && do.Action == "action.sever" && do.TargetPart == step.part.UID &&
				do.Choices["type"] == step.typ {
				s.apply(o.Command)
				break
			}
		}
		s.wait(3)
	}
	worn := arms[0].Integrity - 1
	if got := s.integrity(reaper, "arm"); got != worn {
		t.Fatalf("the Reaper's arms are at %d, want one worn to %d and the other cut off", got, worn)
	}
	s.readyTo(reaper)
	s.choose("rest")
	s.wait(250)
	var left []api.ChannelView
	for _, c := range bodyByUID(t, s.view(), reaper).Channels {
		if c.Slot == "arm" {
			left = append(left, c)
		}
	}
	if len(left) != 1 || left[0].Integrity != worn+1 {
		t.Errorf("arms after resting = %+v, want the worn one mended by one and the cut one still gone", left)
	}
}

func TestRestIsOfferedOnlyNearABed(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	if o, ok := s.option("rest"); ok && o.Enabled {
		t.Errorf("rest = %+v with no bed near, want it refused", o)
	}
}

package game_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// tracePlans publishes every plan an agent adopts, so a test can read how it reasons.
func tracePlans(bundle *content.Bundle) { bundle.Agents.TracePlans = true }

// thirsty leaves the templates' bodies only thirst, rising by rise and harming nobody, plus the extra
// drives given.
func thirsty(rise string, templates map[string]map[string]float64) func(*content.Bundle) {
	return func(bundle *content.Bundle) {
		bundle.Agents.ThinkTicks = 2
		contenttest.Edit(bundle.Drives, "drive.water", func(d *content.Drive) {
			d.Thresholds, d.Rise = nil, rise
		})
		for id, extra := range templates {
			contenttest.Edit(bundle.Templates, id, func(t *content.Template) {
				t.Drives = map[string]float64{"drive.water": 1}
				for drive, weight := range extra {
					t.Drives[drive] = weight
				}
			})
		}
	}
}

// entityGlyph is the UID of the first entity in sight drawn with the glyph.
func (s *scene) entityGlyph(glyph string) api.UID {
	s.tb.Helper()
	for _, e := range s.view().Map.Entities {
		if e.Glyph == glyph {
			return e.UID
		}
	}
	s.tb.Fatalf("no entity drawn %q in sight", glyph)
	return 0
}

// plans lists the plans the agent adopted, or every agent's when it is 0.
func plans(events []api.Event, agent api.UID) []api.PlanMade {
	var found []api.PlanMade
	for _, plan := range all[api.PlanMade](events) {
		if agent == 0 || plan.Agent == agent {
			found = append(found, plan)
		}
	}
	return found
}

func planned(events []api.Event, agent api.UID, goal api.ContentID) bool {
	for _, plan := range plans(events, agent) {
		if plan.Goal == goal {
			return true
		}
	}
	return false
}

// landed reports whether an action of the source, or of anyone when it is 0, landed on the target.
func landed(events []api.Event, source, target api.UID) bool {
	return has(events, func(e api.ActionLanded) bool {
		return (source == 0 || e.Source == source) && e.Target == target
	})
}

// town is a room with a lake ("~"), an empty cistern ("u"), a resident ("p") and, when asked, two
// haulers ("h"), all in the party's sight.
func town(withHaulers bool) func(*content.Bundle) {
	spawns := map[string]api.ContentID{
		"~": "template.source.lake", "u": "template.container.cistern", "p": "template.person.resident",
	}
	rows := []string{
		"###########",
		"#.........#",
		"#.u..@..~.#",
		"#.p.......#",
		"#.........#",
		"#.........#",
		"###########",
	}
	if withHaulers {
		spawns["h"] = "template.person.hauler"
		rows[4] = "#..h...h..#"
	}
	return arena(spawns, rows)
}

// hexDistance is the number of steps between two hexes on the plan.
func hexDistance(a, b api.Hex) int {
	dq, dr := a.Q-b.Q, a.R-b.R
	return (abs(dq) + abs(dr) + abs(dq+dr)) / 2
}

func abs(n int) int { return max(n, -n) }

// beside reports whether the body stands next to the entity.
func (s *scene) beside(body, entity api.UID) bool {
	s.tb.Helper()
	at, ok := s.g.PositionOf(body)
	there, found := s.g.PositionOf(entity)
	return ok && found && hexDistance(at.At.Hex, there.At.Hex) <= 1
}

// drankBeside reports whether the agent planned to take water where it stood and drink it in the last
// ten ticks, and still stands within two hexes of the entity: a wandering step at most from where it
// drank.
func (s *scene) drankBeside(agent, entity api.UID) bool {
	s.tb.Helper()
	now := s.view().Tick
	drank := slices.ContainsFunc(plans(s.events, agent), func(p api.PlanMade) bool {
		return p.Goal == "goal.drink" && len(p.Steps) == 2 && p.Tick >= now-10
	})
	at, ok := s.g.PositionOf(agent)
	there, found := s.g.PositionOf(entity)
	return drank && ok && found && hexDistance(at.At.Hex, there.At.Hex) <= 2
}

func TestAResidentDrinksFromTheCisternHaulersFillAndGoesToTheLakeWhenNobodyDoes(t *testing.T) {
	for _, tt := range []struct {
		name    string
		haulers bool
		drinkAt string
	}{
		{"haulers fill the cistern", true, "u"},
		{"no haulers, the lake", false, "~"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, tracePlans, town(tt.haulers),
				thirsty("1", map[string]map[string]float64{
					"template.person.resident": nil,
					"template.person.hauler":   {"drive.haul_water": 0.3},
				}))
			water, resident := s.entityGlyph(tt.drinkAt), s.entityGlyph("p")
			other := s.entityGlyph(map[string]string{"u": "~", "~": "u"}[tt.drinkAt])
			if !s.within(1200, func() bool { return s.drankBeside(resident, water) }) {
				t.Fatalf("the resident never drank at %s: %+v", tt.drinkAt, plans(s.events, resident))
			}
			if s.drankBeside(resident, other) {
				t.Errorf("the resident drank at the other water")
			}
			if tt.haulers && !planned(s.events, 0, "goal.haul_water") {
				t.Error("no hauler planned to haul water")
			}
		})
	}
}

// TestBothPlannersPlanADrinkButOnlyHTNWalksToTheWater pins that a GOAP mind plans the same drink as
// an HTN one, and then never takes its first step.
func TestBothPlannersPlanADrinkButOnlyHTNWalksToTheWater(t *testing.T) {
	for _, tt := range []struct {
		planner string
		walks   bool
	}{{"htn", true}, {"goap", false}} {
		planner := tt.planner
		t.Run(planner, func(t *testing.T) {
			s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, tracePlans, town(false),
				thirsty("8", map[string]map[string]float64{"template.person.resident": nil}),
				func(b *content.Bundle) {
					contenttest.Edit(b.Templates, "template.person.resident", func(r *content.Template) {
						r.Mind.Planner = planner
					})
				})
			lake, resident := s.entityGlyph("~"), s.entityGlyph("p")
			if !s.within(200, func() bool { return planned(s.events, resident, "goal.drink") }) {
				t.Fatalf("no plan to drink: %+v", plans(s.events, resident))
			}
			reached := s.within(300, func() bool { return s.drankBeside(resident, lake) })
			if walked := has(
				s.events,
				func(m api.Moved) bool { return m.Source == resident },
			); reached != tt.walks ||
				walked != tt.walks {
				t.Errorf(
					"reached the lake %v, walked %v; want %v: %+v",
					reached,
					walked,
					tt.walks,
					plans(s.events, resident),
				)
			}
		})
	}
}

func TestAnAgentWithNoNeedWanders(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, tracePlans, town(false),
		thirsty("0", map[string]map[string]float64{"template.person.resident": nil}))
	resident := s.entityGlyph("p")
	s.within(60, func() bool { return false })
	if !planned(s.events, resident, "goal.wander") {
		t.Errorf("plans = %+v, want the resident to wander", plans(s.events, resident))
	}
	if !has(s.events, func(m api.Moved) bool { return m.Source == resident }) {
		t.Error("the wandering resident never moved")
	}
}

func TestAResidentTellsAnotherWhatItHasSeenLessSurely(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, arena(map[string]api.ContentID{
		"~": "template.source.lake", "p": "template.person.resident", "q": "template.person.resident",
	}, []string{
		"##########",
		"#..~.....#",
		"#.@....p.#",
		"#######.##",
		"#######q##",
		"##########",
	}), func(b *content.Bundle) {
		contenttest.Edit(b.Templates, "template.person.resident", func(r *content.Template) { r.Drives = nil })
	})
	told := func() bool {
		return has(s.events, func(e api.FactLearned) bool { return e.Fact.Origin == "origin.told" })
	}
	if !s.within(200, told) {
		t.Fatal("no resident told another anything")
	}
	for _, learned := range all[api.FactLearned](s.events) {
		if learned.Fact.Origin == "origin.told" && learned.Fact.Confidence >= 1 {
			t.Errorf("a told fact kept full confidence: %+v", learned)
		}
	}
}

func TestAClayThatNeedsTheDeadWalksToACorpseAndTakesIt(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, tracePlans, arena(map[string]api.ContentID{
		"d": "template.test.dummy", "c": "template.creature.moving_clay",
	}, []string{
		"###########",
		"#.........#",
		"#.@d......#",
		"#......c..#",
		"###########",
	}), func(b *content.Bundle) {
		contenttest.Edit(b.Templates, "template.test.dummy", func(d *content.Template) {
			d.Faction = new(api.ContentID("faction.town"))
			d.Triggers = b.Templates["template.creature.moving_clay"].Triggers
		})
		contenttest.Edit(b.Templates, "template.creature.moving_clay", func(c *content.Template) {
			c.Faction = new(api.ContentID("faction.town"))
		})
	})
	dummy, clay := s.body("Dummy").UID, s.body("Moving clay").UID
	s.attack("strike", "type.cut", dummy, "torso")
	s.wait(4)
	if !has(s.events, func(e api.BodyDied) bool { return e.Body == dummy }) {
		t.Fatal("the dummy did not die")
	}
	if !s.within(300, func() bool { return planned(s.events, clay, "goal.hold_dead") && s.beside(clay, dummy) }) {
		t.Errorf("the clay never took the corpse: %+v", plans(s.events, clay))
	}
	if !planned(s.events, clay, "goal.hold_dead") {
		t.Errorf("plans = %+v, want one to hold the dead", plans(s.events, clay))
	}
}

// TestACreatureFightsAHostileItSeesButFreezesWhenTerrified pins that a terrified creature planning
// with HTN finds no way to flee, since no recipe meets goal.flee, and stands where it is.
func TestACreatureFightsAHostileItSeesButFreezesWhenTerrified(t *testing.T) {
	for _, tt := range []struct {
		name, rise string
		fights     bool
	}{
		{"calm", "-1", true},
		{"terrified", "8", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, contenttest.StepOnlyParty, tracePlans, arena(
				map[string]api.ContentID{"c": "template.creature.moving_clay"}, []string{
					"############",
					"#.@.#......#",
					"#...#....c.#",
					"#...#......#",
					"#..........#",
					"############",
				}), func(b *content.Bundle) {
				contenttest.Edit(b.Drives, "drive.safety", func(d *content.Drive) { d.Rise = tt.rise })
				contenttest.Edit(b.Templates, "template.creature.moving_clay", func(c *content.Template) {
					c.Drives = map[string]float64{"drive.safety": 4}
				})
			})
			s.wait(30)
			for _, dir := range []string{"sw", "se", "sw", "e", "e", "e", "e", "e"} {
				if s.view().Party.Alert {
					break
				}
				s.stepLeader(dir)
			}
			if !s.view().Party.Alert {
				t.Fatal("the party never came in sight of the clay")
			}
			clay := s.body("Moving clay").UID
			s.events = nil
			s.within(60, func() bool { return planned(s.events, clay, "goal.fight") })
			fought := planned(s.events, clay, "goal.fight")
			moved := has(s.events, func(m api.Moved) bool { return m.Source == clay })
			if fought != tt.fights || moved != tt.fights || planned(s.events, clay, "goal.flee") {
				t.Errorf("fought %v, moved %v, plans %+v; want fighting %v and no flight",
					fought, moved, plans(s.events, clay), tt.fights)
			}
		})
	}
}

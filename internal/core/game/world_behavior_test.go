package game_test

import (
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// smallDeep generates the deep between the test places in a world just large enough to hold it, and
// starts the party in the closed den, free of needs and of the den's creatures.
func smallDeep(bundle *content.Bundle) {
	walkers("place.test.den")(bundle)
	contenttest.Deep(bundle)
	bundle.World.Cols, bundle.World.Rows, bundle.World.MaxDepth = 96, 48, 23
}

// withoutDescent leaves out the test descent, whose openings break an export.
func withoutDescent(bundle *content.Bundle) { delete(bundle.Places, "place.test.descent") }

func TestTheSameSeedGeneratesAndPopulatesTheSameWorld(t *testing.T) {
	a, b, c := newScene(t, 1, smallDeep), newScene(t, 1, smallDeep), newScene(t, 2, smallDeep)
	if a.hash() != b.hash() {
		t.Error("the same seed started two different games")
	}
	if a.hash() == c.hash() {
		t.Error("two seeds started the same game")
	}
}

func TestTheDeepIsPopulatedAndAgentsFarFromThePartyLiveOn(t *testing.T) {
	s := newScene(t, 1, smallDeep, tracePlans)
	party := s.view().Party.Hex
	s.choose(api.OptionWaitPhase)
	far := map[api.UID]api.Hex{}
	for _, plan := range plans(s.events, 0) {
		if at, ok := s.g.PositionOf(plan.Agent); ok && hexDistance(at.At.Hex, party) > 24 {
			far[plan.Agent] = at.At.Hex
		}
	}
	if len(far) < 5 {
		t.Fatalf("%d agents far from the party made plans in a phase, want the deep alive", len(far))
	}
	for range 2 {
		s.choose(api.OptionWaitPhase)
	}
	moved := 0
	for uid, was := range far {
		if at, ok := s.g.PositionOf(uid); ok && at.At.Hex != was {
			moved++
		}
	}
	if moved == 0 {
		t.Error("no far agent moved in two phases")
	}
}

func TestAnExportRegeneratesTheDeepAroundTheParty(t *testing.T) {
	s := newScene(t, 1, smallDeep, withoutDescent, func(b *content.Bundle) { b.Calendar.Exports.FirstDay = 1 })
	before := s.view()
	exported := func() bool { return has(s.events, anyEvent[api.ExportBegan]) }
	for range 12 {
		if exported() {
			break
		}
		s.choose(api.OptionWaitPhase)
	}
	if !exported() {
		t.Fatal("no export began on the first export day")
	}
	after := s.view()
	if len(after.Party.Members) != len(before.Party.Members) || s.g.Current() == 0 {
		t.Errorf("party = %+v after the export, want every member, still deciding", after.Party)
	}
	if before.Party.Hex != after.Party.Hex {
		t.Errorf("the party moved from %v to %v in its pocket", before.Party.Hex, after.Party.Hex)
	}
}

// TestAnExportWithTheTestDescentInTheDeepBreaksTheGame pins that regenerating the deep fails at the
// descent's soop openings, which leaves the game unusable.
func TestAnExportWithTheTestDescentInTheDeepBreaksTheGame(t *testing.T) {
	s := newScene(t, 1, smallDeep, func(b *content.Bundle) { b.Calendar.Exports.FirstDay = 1 })
	for range 12 {
		if _, err := s.g.Apply(api.Wait{Source: s.g.Current(), Until: api.WaitPhase}); err != nil {
			return
		}
	}
	t.Error("the export succeeded")
}

// townPlanners counts the agents that planned in the first phase standing within the radius of a
// town's centre at depth 0, with the town laid out or not.
func townPlanners(t *testing.T, laid bool) int {
	t.Helper()
	const town = "settlement.test.town"
	s := newScene(t, 1, smallDeep, tracePlans, func(b *content.Bundle) {
		if !laid {
			return
		}
		b.Text["text."+town] = "a town"
		b.Settlements = map[string]content.SettlementDef{town: {
			Name:   "text." + town,
			At:     content.SettlementAt{Col: 60, Row: 30},
			Radius: 12,
			Street: "piece.street",
			Pieces: map[string]content.SettlementPiece{
				"piece.street": {Weight: 2, Count: 3}, "piece.house": {Weight: 3, Count: 4},
				"piece.house_hauler": {Weight: 1, Count: 1}, "piece.well": {Weight: 1, Count: 1},
			},
			Exits:       1,
			LandmarkMin: map[string]int{"affordance.water": 1},
		}}
	})
	s.choose(api.OptionWaitPhase)
	centre := api.Hex{Q: 60 - 30/2, R: 30}
	planners := map[api.UID]bool{}
	for _, plan := range plans(s.events, 0) {
		if at, ok := s.g.PositionOf(plan.Agent); ok && hexDistance(at.At.Hex, centre) <= 12 && at.At.Depth == 0 {
			planners[plan.Agent] = true
		}
	}
	return len(planners)
}

func TestATownIsLaidFromItsPiecesAndItsResidentsLiveInIt(t *testing.T) {
	without, with := townPlanners(t, false), townPlanners(t, true)
	if with < without+4 {
		t.Errorf("%d agents planned where the town stands, %d without it; want its residents among them", with, without)
	}
}

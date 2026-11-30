package game_test

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// walkers empties every place of its creatures and leaves the party only its step, starting in the
// place given, or the test content's start when it is empty.
func walkers(place api.ContentID) func(*content.Bundle) {
	return func(bundle *content.Bundle) {
		contenttest.StepOnlyParty(bundle)
		for id, def := range bundle.Places {
			def.Spawns = nil
			bundle.Places[id] = def
		}
		if place != "" {
			bundle.Start.Place = place
		}
	}
}

// stepLeader waits until the leader decides with its legs free, then steps it.
func (s *scene) stepLeader(dir string) []api.Event {
	s.tb.Helper()
	for range 40 {
		s.toMember(s.leader())
		if o, ok := s.option(api.StepOption(dir)); ok {
			return s.choose(o.ID)
		}
		s.wait(1)
	}
	s.tb.Fatalf("the leader is never offered step/%s", dir)
	return nil
}

// leaderMoved is the leader's one move among the events.
func (s *scene) leaderMoved(events []api.Event) api.Moved {
	s.tb.Helper()
	leader := s.leader()
	for _, moved := range all[api.Moved](events) {
		if moved.Source == leader {
			return moved
		}
	}
	s.tb.Fatalf("the leader did not move: %v", events)
	return api.Moved{}
}

// planText writes a map view one cell, entity and move to a line.
func planText(m *api.MapView) []byte {
	var out strings.Builder
	fmt.Fprintf(&out, "elevation %q\n", m.Elevation)
	for _, c := range m.Cells {
		fmt.Fprintf(&out, "cell %d,%d %q %s visible=%v below=%d wall=%v weight=%d unreachable=%v\n",
			c.Hex.Q, c.Hex.R, c.Glyph, c.Color, c.Visible, c.Below, c.Wall, c.Weight, c.Unreachable)
	}
	for _, e := range m.Entities {
		fmt.Fprintf(&out, "entity %d at %d,%d %q %s below=%d\n", e.UID, e.Hex.Q, e.Hex.R, e.Glyph, e.Color, e.Below)
	}
	for _, move := range m.Moves {
		fmt.Fprintf(&out, "move %d %s below=%d %q\n", move.Dir, move.Kind, move.Below, move.Label)
	}
	return []byte(out.String())
}

func cellAt(m *api.MapView, h api.Hex) (api.CellView, bool) {
	for _, c := range m.Cells {
		if c.Hex == h {
			return c, true
		}
	}
	return api.CellView{}, false
}

func TestAStepMovesTheLeaderOneHexAndTheFollowerIntoTheCellItLeft(t *testing.T) {
	s := newScene(t, 1, walkers(""))
	events := s.stepLeader("e")
	moved := s.leaderMoved(events)
	if moved.Kind != api.MoveLevel || moved.To.Depth != moved.From.Depth ||
		moved.To.Hex != (api.Hex{Q: moved.From.Hex.Q + 1, R: moved.From.Hex.R}) {
		t.Errorf("moved = %+v, want a level step one hex east", moved)
	}
	if !has(events, func(m api.Moved) bool { return m.Source != moved.Source && m.To == moved.From }) {
		t.Errorf("events = %v, want the follower stepping into the cell the leader left", events)
	}
	if got := len(s.view().Map.Moves); got != api.DirCount {
		t.Errorf("the moves readout has %d entries, want one per direction", got)
	}
}

func TestAStepIntoTheFollowerSwapsThemAndAWallIsBumped(t *testing.T) {
	s := newScene(t, 1, walkers(""))
	s.stepLeader("e")
	events := s.stepLeader("w")
	moved := s.leaderMoved(events)
	if !has(events, func(m api.Moved) bool { return m.Source != moved.Source && m.To == moved.From }) {
		t.Errorf("events = %v, want the follower swapped into the leader's cell", events)
	}
	for range 14 {
		if o, _ := s.option(api.StepOption("w")); !o.Enabled {
			break
		}
		s.stepLeader("w")
	}
	s.toMember(s.leader())
	if o, _ := s.option(api.StepOption("w")); o.Enabled || o.Reason != "Packed clay. No way through." {
		t.Errorf("step/w = %+v, want it disabled by the bump text", o)
	}
}

func TestTheSlopeStepsDownADepthAtATimeAndClimbingCostsMore(t *testing.T) {
	s := newScene(t, 1, walkers("place.test.descent"), soloParty)
	for range 6 {
		s.stepLeader("e")
	}
	for depth := 1; depth <= 4; depth++ {
		if moved := s.leaderMoved(s.stepLeader("e")); moved.Kind != api.MoveDown || moved.To.Depth != depth {
			t.Fatalf("moved = %+v, want a step down to depth %d", moved, depth)
		}
	}
	busy := func(dir string, kind string) int64 {
		before := s.view().Tick
		if moved := s.leaderMoved(s.stepLeader(dir)); moved.Kind != kind {
			t.Fatalf("moved = %+v, want a step %s", moved, kind)
		}
		return s.view().Tick - before
	}
	up, down := busy("w", api.MoveUp), busy("e", api.MoveDown)
	if up <= down {
		t.Errorf("a step up took %d ticks and a step down %d; want the climb to cost more", up, down)
	}
	if has(s.events, anyEvent[api.PartDamaged]) {
		t.Error("a one-cell step down hurt")
	}
}

func TestADropAsksFirstThenFallsAndHurtsTheLegsAndCannotBeClimbed(t *testing.T) {
	s := newScene(t, 1, walkers("place.test.descent"), soloParty)
	for range 7 {
		s.stepLeader("e")
	}
	if o, _ := s.option(api.StepOption("ne")); o.Confirm != "Jump down 3 cells?" {
		t.Errorf("drop confirm = %q, want the question for 3 cells", o.Confirm)
	}
	if o, _ := s.option(api.StepOption("e")); o.Confirm != "" {
		t.Errorf("step/e confirm = %q, want none", o.Confirm)
	}
	legs := func() int {
		c, _ := channel(s.body("The Reaper"), "legs")
		return c.Integrity
	}
	before := legs()
	events := s.stepLeader("ne")
	if moved := s.leaderMoved(events); moved.Kind != api.MoveDrop || moved.To.Depth != 4 {
		t.Errorf("moved = %+v, want a drop to depth 4", moved)
	}
	if fell := all[api.Fell](events); len(fell) != 1 || fell[0].Cells != 3 {
		t.Errorf("fell = %+v, want one fall of 3 cells", fell)
	}
	if got := legs(); got != before-2 {
		t.Errorf("legs integrity %d after the drop, want %d", got, before-2)
	}
	s.toMember(s.leader())
	if o, _ := s.option(api.StepOption("sw")); o.Enabled || o.Reason == "" {
		t.Errorf("climbing back: %+v, want a disabled option with a reason", o)
	}
}

func TestASlowerBodysStepsTakeLonger(t *testing.T) {
	ticks := func(speed int) int64 {
		s := newScene(t, 1, walkers(""), soloParty, func(b *content.Bundle) {
			b.Timeline.StepTicks = "speed >= 2 ? 10 : 25"
			contenttest.Edit(b.Parts, "part.human_legs", func(legs *content.PartTemplate) {
				legs.Grants[0].Value = speed
			})
		})
		s.stepLeader("e")
		s.stepLeader("e")
		return s.view().Tick
	}
	if fast, slow := ticks(2), ticks(1); slow <= fast {
		t.Errorf("two steps took %d ticks slowly and %d quickly; want slow to take longer", slow, fast)
	}
}

func TestSeenCellsAreRememberedOutOfSight(t *testing.T) {
	s := newScene(t, 1, walkers("place.test.descent"), soloParty)
	start := s.view()
	var seen api.CellView
	for _, c := range start.Map.Cells {
		if c.Visible && c.Hex.Q < start.Party.Hex.Q-3 {
			seen = c
			break
		}
	}
	if !seen.Visible {
		t.Fatal("nothing west of the party is in sight at the start")
	}
	for range 10 {
		s.stepLeader("e")
	}
	c, drawn := cellAt(s.view().Map, seen.Hex)
	if !drawn || c.Visible || c.Glyph != seen.Glyph {
		t.Errorf("hex %v = %+v (drawn %v), want it remembered out of sight as %q", seen.Hex, c, drawn, seen.Glyph)
	}
}

func TestThePlanViewShowsHeightsAndTheMovesButNoDepth(t *testing.T) {
	s := newScene(t, 1, walkers("place.test.descent"), soloParty)
	for range 8 {
		s.stepLeader("e")
	}
	view := s.view()
	golden(t, "plan_view.txt", planText(view.Map))
	data, err := json.Marshal(map[string]any{"map": view.Map, "party": view.Party})
	if err != nil {
		t.Fatal(err)
	}
	if text := string(data); strings.Contains(text, "depth") || strings.Contains(text, "layer") {
		t.Error("the map or party view names a depth or a layer")
	}
}

func TestFloorTheStepRulesCannotReachIsMarkedUnreachable(t *testing.T) {
	s := newScene(t, 1, walkers("place.test.descent"), soloParty, func(b *content.Bundle) {
		walk := b.Moves[string(b.Party.Move)]
		walk.MaxStepDown, walk.MaxDrop = 0, 0
		b.Moves[string(b.Party.Move)] = walk
	})
	for range 5 {
		s.stepLeader("e")
	}
	var unreachable, reachable int
	for _, c := range s.view().Map.Cells {
		switch {
		case c.Wall && c.Unreachable:
			t.Errorf("wall %v marked unreachable", c.Hex)
		case c.Wall:
		case c.Unreachable:
			unreachable++
		default:
			reachable++
		}
	}
	if unreachable == 0 || reachable == 0 {
		t.Errorf("unreachable %d, reachable %d; want both", unreachable, reachable)
	}
}

func TestThePlanRangeCapsHowFarFloorIsDrawn(t *testing.T) {
	farSlope := func(planRange int) api.CellView {
		s := newScene(t, 1, walkers("place.test.descent"), soloParty, func(b *content.Bundle) {
			b.Party.PlanRange = planRange
		})
		start := s.view().Party.Hex
		for range 6 {
			s.stepLeader("e")
		}
		c, drawn := cellAt(s.view().Map, api.Hex{Q: start.Q + 10, R: start.R})
		if !drawn {
			t.Fatalf("range %d: the slope's last hex is not drawn", planRange)
		}
		return c
	}
	if c := farSlope(12); c.Glyph != "v" || c.Below != 4 {
		t.Errorf("within range: %+v, want the slope's floor at Below 4", c)
	}
	if c := farSlope(2); c.Glyph != "#" {
		t.Errorf("past the range cap: %+v, want the wall above the slope", c)
	}
}

func TestControlAndLeadAreThePlayersToChange(t *testing.T) {
	s := newScene(t, 1, walkers(""))
	party := s.view().Party
	if party.Control != api.ControlFollow {
		t.Fatalf("control = %q at the start, want follow", party.Control)
	}
	events := s.choose(api.ControlOption(api.ControlIndividual))
	if !has(
		events,
		func(c api.ControlChanged) bool { return c.Mode == api.ControlIndividual && c.By == api.ControlByPlayer },
	) {
		t.Errorf("events = %v, want control changed to individual by the player", events)
	}
	if got := s.view().Party.Control; got != api.ControlIndividual {
		t.Errorf("control = %q, want individual", got)
	}
	second := party.Members[1].UID
	events = s.choose(api.LeadOption(second))
	if !has(events, func(l api.LeaderChanged) bool { return l.Leader == second }) {
		t.Errorf("events = %v, want the second member to lead", events)
	}
	if members := s.view().Party.Members; members[0].UID != second || !members[0].Leader {
		t.Errorf("members = %+v, want the new leader first", members)
	}
	if o, ok := s.option(api.LeadOption(second)); ok && o.Enabled {
		t.Errorf("lead with the leader is offered: %+v", o)
	}
}

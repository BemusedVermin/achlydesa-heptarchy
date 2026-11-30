package game_test

import (
	"bytes"
	"slices"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/harness"
)

func TestAGameOpensAtDawnOnTheLeadersDecision(t *testing.T) {
	s := newScene(t, 1)
	view := s.view()
	if view.Clock == nil || view.Clock.Day != 1 || view.Clock.Phase != "dawn" || view.Tick != 0 {
		t.Errorf("clock = %+v at tick %d, want day 1, dawn, tick 0", view.Clock, view.Tick)
	}
	if leader := s.leader(); s.g.Current() != leader || view.Timeline.Current != leader ||
		!view.Party.Members[0].Current {
		t.Errorf("current = %d, timeline %+v; want the leader %d", s.g.Current(), view.Timeline, leader)
	}
	if view.Labels.Actions == "" || view.Labels.Look == "" {
		t.Errorf("labels = %+v, want the panel headings from content", view.Labels)
	}
}

func TestAWaitEndsAfterItsTicksAtTheNextEventOrAtThePhase(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds)
	reaper := s.leader()
	s.apply(api.Wait{Source: reaper, Until: api.WaitTicks, Ticks: 7})
	if tick := s.view().Tick; tick != 7 || s.g.Current() != reaper {
		t.Errorf("after waiting 7 ticks: tick %d, current %d", tick, s.g.Current())
	}
	events := s.choose(api.OptionWaitPhase)
	if !has(events, func(p api.PhaseStarted) bool { return p.Phase == "phase.day" }) || s.view().Tick != 20 {
		t.Errorf("waiting for the phase ended at tick %d with %v, want the day at tick 20", s.view().Tick, events)
	}
	if !s.logged("Full day on day 1.") {
		t.Error("the phase is not in the message log")
	}
	before := s.view().Tick
	s.choose(api.OptionWaitEvent)
	if s.view().Tick <= before {
		t.Error("waiting for an event moved no time on")
	}
}

func TestAPhaseAndADayPassOnTheContentsCalendar(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds)
	var phases []string
	for range 4 {
		s.choose(api.OptionWaitPhase)
		phases = append(phases, s.view().Clock.Phase)
	}
	if want := []string{"day", "dusk", "night", "dawn"}; !slices.Equal(phases, want) {
		t.Errorf("phases = %v, want %v", phases, want)
	}
	if day := s.view().Clock.Day; day != 2 || !has(s.events, anyEvent[api.DayStarted]) {
		t.Errorf("day %d after a full round of phases, want day 2 started", day)
	}
}

func TestEachFreePartLetsItsBodyDecideAgainAtOnce(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	s.attack("pin", "", dummy, "legs")
	view := s.view()
	if s.g.Current() != s.leader() || view.Tick != 0 || busyArms(bodyByUID(t, view, s.leader())) != 1 {
		t.Errorf("after a one-armed Pin: current %d at tick %d; want the Reaper again at tick 0 with one arm busy",
			s.g.Current(), view.Tick)
	}
}

func TestTheTimelineViewShowsWhenAnActionLands(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	s.attack("strike", "type.cut", s.body("Dummy").UID, "torso")
	entries := s.view().Timeline.Entries
	if !slices.ContainsFunc(entries, func(e api.TimelineEntry) bool {
		return e.Kind == api.EntryLands && e.Tick == 3 && e.Source == s.leader() && e.Label != ""
	}) {
		t.Errorf("entries = %+v, want the Strike landing at tick 3", entries)
	}
	if !slices.IsSortedFunc(entries, func(a, b api.TimelineEntry) int { return int(a.Tick - b.Tick) }) {
		t.Errorf("entries = %+v, want them in tick order", entries)
	}
}

func TestEveryOptionCarriesItsCommandAndADisabledOneItsReason(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	for _, o := range s.view().Options {
		if o.Command == nil || o.Label == "" {
			t.Errorf("option %q has no command or label", o.ID)
		}
		if !o.Enabled && o.Reason == "" {
			t.Errorf("option %q is disabled with no reason", o.ID)
		}
		if segments := strings.Count(o.ID, "/") + 1; len(o.Path) > segments {
			t.Errorf("option %q has a longer path than its ID: %v", o.ID, o.Path)
		}
	}
}

func TestTheTypesOfferedAreTheInnateOnesAndThoseCarried(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing, carrying(content.StackDef{Item: "item.lake_water", Count: 1}))
	dummy := s.body("Dummy")
	torso, _ := channel(dummy, "torso")
	var types []string
	for _, o := range s.view().Options {
		if do, ok := o.Command.(api.Do); ok && do.Action == "action.strike" && do.TargetPart == torso.UID {
			if !slices.Contains(types, do.Choices["type"]) {
				types = append(types, do.Choices["type"])
			}
		}
	}
	slices.Sort(types)
	if want := []string{"type.cut", "type.name", "type.press", "type.soak"}; !slices.Equal(types, want) {
		t.Errorf("Strike types = %v, want %v", types, want)
	}
}

// unhandledCommand is a command kind no package handles.
type unhandledCommand struct{}

func (unhandledCommand) CommandKind() string { return "test.unhandled" }

func TestACommandTheCoreDidNotOfferIsRejectedAndAnUnknownKindIsAnError(t *testing.T) {
	s := newScene(t, 1, soloParty, dummyRing)
	dummy := s.body("Dummy").UID
	o, _ := s.attackOption("pin", "", dummy, "legs")
	s.apply(o.Command)
	events := s.apply(o.Command)
	if len(events) != 1 || events[0].EventKind() != api.RejectedKind {
		t.Errorf("events = %v, want the same arm's second Pin rejected", events)
	}
	if _, err := s.g.Apply(unhandledCommand{}); err == nil {
		t.Error("an unknown command kind was not an error")
	}
	if _, err := s.g.View(); err != nil {
		t.Errorf("an unknown kind left the game unusable: %v", err)
	}
}

// randomly plays steps of a random policy at the seed.
func randomly(t *testing.T, s *scene, seed uint64, steps int) {
	t.Helper()
	if err := harness.Play(s.g, harness.NewRandomPolicy(seed), steps); err != nil {
		t.Fatal(err)
	}
}

func TestAReplayOfTheHistoryGivesTheSameGame(t *testing.T) {
	s := newScene(t, 7)
	randomly(t, s, 7, 40)
	replayed, err := game.Replay(s.cfg, s.g.History())
	if err != nil {
		t.Fatal(err)
	}
	again := newScene(t, 7)
	for _, cmd := range s.g.History() {
		again.apply(cmd)
	}
	want := s.hash()
	got, err := replayed.Hash()
	if err != nil || got != want || again.hash() != want {
		t.Errorf("hashes differ: played %x, replayed %x, played again %x (%v)", want, got, again.hash(), err)
	}
}

// historyLog is the game's history written as a command log.
func historyLog(t *testing.T, g *game.Game) string {
	t.Helper()
	var log bytes.Buffer
	if err := g.Codec().WriteLog(&log, g.History()); err != nil {
		t.Fatal(err)
	}
	return log.String()
}

func TestASavedGameLoadsWithItsHistoryAndLogAndPlaysOnTheSame(t *testing.T) {
	s := newScene(t, 3)
	randomly(t, s, 3, 25)
	loaded, _, warnings := gametest.Reload(t, s.cfg, s.g)
	if len(warnings) != 0 {
		t.Errorf("warnings = %v, want none for the same content", warnings)
	}
	l := &scene{tb: t, g: loaded, cfg: s.cfg}
	if l.hash() != s.hash() || historyLog(t, loaded) != historyLog(t, s.g) ||
		!slices.Equal(l.view().Log, s.view().Log) {
		t.Fatal("the loaded game differs from the saved one")
	}
	randomly(t, s, 4, 25)
	randomly(t, l, 4, 25)
	if l.hash() != s.hash() {
		t.Error("the loaded game played on differently")
	}
}

func TestAGameSavedWithASwingInTheAirPlaysOnTheSame(t *testing.T) {
	s := newScene(t, 1, soloParty, contenttest.NoPartyNeeds, ring("template.creature.moving_clay"))
	if !s.until(40, func() bool { return len(s.view().Bodies.Threats) > 0 }) {
		t.Fatal("the clay never swung")
	}
	loaded, _, _ := gametest.Reload(t, s.cfg, s.g)
	l := &scene{tb: t, g: loaded, cfg: s.cfg}
	for _, played := range []*scene{s, l} {
		played.wait(30)
	}
	if l.hash() != s.hash() {
		t.Error("the game loaded mid-swing played on differently")
	}
}

func TestASaveLoadsOnChangedContentWithAWarningAndBadBytesAreRefused(t *testing.T) {
	s := newScene(t, 1)
	var saved bytes.Buffer
	if err := s.g.Save(&saved); err != nil {
		t.Fatal(err)
	}
	bundle := contenttest.SampleBundle(t)
	bundle.Timeline.DefaultSpeed++
	changed := game.Config{Seed: 1, Content: contenttest.Registry(t, bundle)}
	if _, warnings, err := game.Load(changed, bytes.NewReader(saved.Bytes())); err != nil || len(warnings) != 1 {
		t.Errorf("load on changed content: warnings %v, err %v; want one warning", warnings, err)
	}
	if _, _, err := game.Load(s.cfg, strings.NewReader("{not a save")); err == nil {
		t.Error("garbage loaded")
	}
}

func TestSwappingContentTakesTheNewCalendarAndKeepsTheOldOnBadContent(t *testing.T) {
	s := newScene(t, 1)
	bad := contenttest.SampleBundle(t)
	contenttest.Edit(bad.Actions, "action.strike", func(a *content.ActionDef) {
		a.OnLand = []content.EffectRef{{Do: "no_such_primitive"}}
	})
	if err := s.g.SwapContent(contenttest.Registry(t, bad)); err == nil {
		t.Error("content with a bad effect was swapped in")
	}
	bundle := contenttest.SampleBundle(t)
	bundle.Text["text.phase.dawn"] = "first light"
	if err := s.g.SwapContent(contenttest.Registry(t, bundle)); err != nil {
		t.Fatal(err)
	}
	if phase := s.view().Clock.Phase; phase != "first light" || !s.logged("content reloaded") {
		t.Errorf("phase %q after the swap, want the new content's name and a log line", phase)
	}
}

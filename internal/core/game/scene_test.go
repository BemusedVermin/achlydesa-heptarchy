package game_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/game/gametest"
)

var update = flag.Bool("update", false, "rewrite the golden files")

// scene is a game driven only through its commands, events and views, as a frontend drives it.
type scene struct {
	tb     testing.TB
	g      *game.Game
	cfg    game.Config
	events []api.Event
}

// newScene starts a game at the seed on the test content after the edits.
func newScene(tb testing.TB, seed uint64, edits ...func(*content.Bundle)) *scene {
	tb.Helper()
	g, _, cfg := gametest.New(tb, seed, func(bundle *content.Bundle) {
		for _, edit := range edits {
			edit(bundle)
		}
	})
	return &scene{tb: tb, g: g, cfg: cfg}
}

// arena replaces every place with one room, drawn a layer per depth from depth 0, where the party
// starts on "@". Each other key of spawns is a mark character a body of the template spawns on;
// "#" is clay and "." is air.
func arena(spawns map[string]api.ContentID, layers ...[]string) func(*content.Bundle) {
	return func(bundle *content.Bundle) {
		place := content.PlaceDef{
			Name:   "text.place.test.arena",
			At:     content.PlaceAt{Col: 4, Row: 4, Depth: 0},
			Legend: map[string]api.ContentID{"#": "terrain.packed_clay", ".": "terrain.air"},
			Marks:  map[string]string{"@": "party_start"},
			Spawns: map[string]api.ContentID{},
		}
		for mark, template := range spawns {
			place.Marks[mark] = "spawn_" + mark
			place.Spawns[mark] = template
		}
		for depth, rows := range layers {
			place.Layers = append(place.Layers, content.LayerDef{Depth: depth, Rows: rows})
		}
		bundle.Text["text.place.test.arena"] = "The arena"
		bundle.Places = map[string]content.PlaceDef{"place.test.arena": place}
		bundle.Start.Place = "place.test.arena"
	}
}

// still keeps the bodies of the templates where they stand, doing nothing.
func still(templates ...string) func(*content.Bundle) {
	return func(bundle *content.Bundle) {
		for _, id := range templates {
			contenttest.Edit(bundle.Templates, id, func(t *content.Template) {
				t.Actor = &content.ActorDef{Controller: "still"}
			})
		}
	}
}

// soloParty makes the party the Reaper alone.
func soloParty(bundle *content.Bundle) {
	contenttest.Edit(bundle.Templates, "template.party.main", func(party *content.Template) {
		party.Party.Members = []api.ContentID{"template.person.reaper"}
	})
}

func (s *scene) view() api.View {
	s.tb.Helper()
	view, err := s.g.View()
	if err != nil {
		s.tb.Fatal(err)
	}
	return view
}

func (s *scene) apply(cmd api.Command) []api.Event {
	s.tb.Helper()
	events, err := s.g.Apply(cmd)
	if err != nil {
		s.tb.Fatal(err)
	}
	s.events = append(s.events, events...)
	return events
}

// option returns the option with the ID, or the first whose ID starts with it and ends in "/".
func (s *scene) option(id string) (api.Option, bool) {
	s.tb.Helper()
	options := s.view().Options
	for _, o := range options {
		if o.ID == id {
			return o, true
		}
	}
	for _, o := range options {
		if strings.HasPrefix(o.ID, id+"/") && o.Enabled {
			return o, true
		}
	}
	return api.Option{}, false
}

// choose applies the enabled option option(id) finds.
func (s *scene) choose(id string) []api.Event {
	s.tb.Helper()
	o, ok := s.option(id)
	if !ok || !o.Enabled {
		ids := []string{}
		for _, o := range s.view().Options {
			ids = append(ids, o.ID)
		}
		s.tb.Fatalf("no enabled option %q (%+v) at tick %d in %v", id, o, s.view().Tick, ids)
	}
	return s.apply(o.Command)
}

// wait lets whoever decides wait until the ticks have passed, and returns the events.
func (s *scene) wait(ticks int64) []api.Event {
	s.tb.Helper()
	end := s.view().Tick + ticks
	var events []api.Event
	for range 200 {
		now := s.view().Tick
		if now >= end || s.g.Current() == 0 {
			break
		}
		events = append(events, s.apply(api.Wait{Source: s.g.Current(), Until: api.WaitTicks, Ticks: end - now})...)
	}
	return events
}

// until waits a tick at a time, at most limit times, until done holds.
func (s *scene) until(limit int, done func() bool) bool {
	s.tb.Helper()
	for range limit {
		if done() {
			return true
		}
		s.wait(1)
	}
	return done()
}

// within is until for slow outcomes: it waits ten ticks at a time, for at most ticks in all.
func (s *scene) within(ticks int64, done func() bool) bool {
	s.tb.Helper()
	for range ticks / 10 {
		if done() {
			return true
		}
		s.wait(10)
	}
	return done()
}

// toMember lets the other members wait until the member with the UID decides.
func (s *scene) toMember(uid api.UID) {
	s.tb.Helper()
	for range 40 {
		if s.g.Current() == uid {
			return
		}
		s.choose(api.OptionWaitEvent)
	}
	s.tb.Fatalf("member %d never got a turn", uid)
}

func (s *scene) leader() api.UID {
	s.tb.Helper()
	party := s.view().Party
	if party == nil || len(party.Members) == 0 {
		s.tb.Fatal("no party")
	}
	return party.Members[0].UID
}

// body returns the first body in the view with the name.
func (s *scene) body(name string) api.BodyView {
	s.tb.Helper()
	if b, ok := findBody(s.view(), name); ok {
		return b
	}
	s.tb.Fatalf("no body %q in sight", name)
	return api.BodyView{}
}

func findBody(view api.View, name string) (api.BodyView, bool) {
	if view.Bodies == nil {
		return api.BodyView{}, false
	}
	for _, b := range view.Bodies.Bodies {
		if b.Name == name {
			return b, true
		}
	}
	return api.BodyView{}, false
}

func channel(body api.BodyView, slot string) (api.ChannelView, bool) {
	for _, c := range body.Channels {
		if c.Slot == slot {
			return c, true
		}
	}
	return api.ChannelView{}, false
}

// logged reports whether a message log line contains the text.
func (s *scene) logged(text string) bool {
	s.tb.Helper()
	return slices.ContainsFunc(s.view().Log, func(line api.LogLine) bool { return strings.Contains(line.Text, text) })
}

func (s *scene) hash() [32]byte {
	s.tb.Helper()
	hash, err := s.g.Hash()
	if err != nil {
		s.tb.Fatal(err)
	}
	return hash
}

// started reports whether the action began, aimed at the target or, when it is 0, at anything.
func started(events []api.Event, action api.ContentID, target api.UID) bool {
	return has(
		events,
		func(e api.ActionStarted) bool { return e.Action == action && (target == 0 || e.Target == target) },
	)
}

func uidText(uid api.UID) string { return strconv.FormatUint(uint64(uid), 10) }

func all[T api.Event](events []api.Event) []T {
	var found []T
	for _, e := range events {
		if t, ok := e.(T); ok {
			found = append(found, t)
		}
	}
	return found
}

func has[T api.Event](events []api.Event, match func(T) bool) bool {
	return slices.ContainsFunc(all[T](events), match)
}

func anyEvent[T api.Event](T) bool { return true }

// golden compares got with testdata/<name>, or writes it there under -update.
func golden(tb testing.TB, name string, got []byte) {
	tb.Helper()
	path := filepath.Join("testdata", name)
	if *update {
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			tb.Fatal(err)
		}
		if err := os.WriteFile(path, got, 0o644); err != nil {
			tb.Fatal(err)
		}
	}
	want, err := os.ReadFile(path)
	if err != nil {
		tb.Fatalf("%v; run go test ./internal/core/game -update", err)
	}
	if !bytes.Equal(bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n")), got) {
		tb.Errorf("output differs from %s; run go test ./internal/core/game -update\n%s", path, got)
	}
}

// goldenJSON is golden for a value encoded as indented JSON.
func goldenJSON(tb testing.TB, name string, value any) {
	tb.Helper()
	got, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		tb.Fatal(err)
	}
	golden(tb, name, append(got, '\n'))
}

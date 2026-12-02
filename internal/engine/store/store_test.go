package store_test

import (
	"encoding/json"
	"reflect"
	"slices"
	"sync"
	"testing"

	"pgregory.net/rapid"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

var testBundle = sync.OnceValues(func() (registry.Bundle, error) {
	return registry.LoadBundle("../../../content/test")
})

// schema is the test content's schema plus a bounded number, an integer, a flag and a tag.
func schema(tb testing.TB, edit func(*registry.SchemaDef)) *registry.Schema {
	tb.Helper()
	bundle, err := testBundle()
	if err != nil {
		tb.Fatal(err)
	}
	encoded, err := json.Marshal(bundle)
	if err != nil {
		tb.Fatal(err)
	}
	var copied registry.Bundle
	if err := json.Unmarshal(encoded, &copied); err != nil {
		tb.Fatal(err)
	}
	low, high := 0.0, 10.0
	copied.Schema.Fields["weight"] = registry.FieldDef{Kind: registry.KindNumber, Min: &low, Max: &high}
	copied.Schema.Fields["level"] = registry.FieldDef{Kind: registry.KindInteger, Min: &low}
	copied.Schema.Fields["awake"] = registry.FieldDef{Kind: registry.KindFlag}
	copied.Schema.Tags = append(copied.Schema.Tags, "marked")
	if edit != nil {
		edit(&copied.Schema)
	}
	reg, err := registry.New(copied)
	if err != nil {
		tb.Fatal(err)
	}
	return reg.Schema()
}

type ids struct {
	weight, level, awake, glyph, faction, grants registry.FieldID
	marked                                       registry.TagID
	partOf                                       registry.RelationID
}

func idsOf(s *registry.Schema) ids {
	field := func(name string) registry.FieldID {
		id, _ := s.FieldID(name)
		return id
	}
	marked, _ := s.TagID("marked")
	partOf, _ := s.RelationID("part_of")
	return ids{
		weight: field("weight"), level: field("level"), awake: field("awake"), glyph: field("glyph"),
		faction: field("faction"), grants: field("grants"), marked: marked, partOf: partOf,
	}
}

// tester is what spawn needs of a testing.TB or a rapid.T.
type tester interface {
	Helper()
	Fatal(args ...any)
	Fatalf(format string, args ...any)
}

func spawn(tb tester, s *store.Store, template string) kernel.UID {
	tb.Helper()
	t, ok := s.Schema().TemplateID(template)
	if !ok && template != "" {
		tb.Fatalf("no template %q", template)
	}
	id, err := s.Spawn(t)
	if err != nil {
		tb.Fatal(err)
	}
	return id
}

func TestSpawnGivesTheTemplatesFields(t *testing.T) {
	sc := schema(t, nil)
	s := store.New(kernel.NewWorld(1), sc)
	f := idsOf(sc)
	reaper := spawn(t, s, "template.person.reaper")
	if glyph, ok := s.String(reaper, f.glyph); !ok || glyph != "@" {
		t.Errorf("glyph = %q, %v", glyph, ok)
	}
	if faction, _ := s.ID(reaper, f.faction); sc.Name(faction) != "faction.party" {
		t.Errorf("faction = %q", sc.Name(faction))
	}
	arm := spawn(t, s, "part.human_arm")
	action, _ := sc.NameID("action")
	if got := s.Count(arm, f.grants, action); got != 1 {
		t.Errorf("arm grants %d actions, want 1", got)
	}
	if s.HasField(arm, f.glyph) || s.HasField(reaper, f.grants) {
		t.Error("an entity has a field its template doesn't give")
	}
	if got := sc.TemplateName(s.Template(arm)); got != "part.human_arm" {
		t.Errorf("template = %q", got)
	}
}

func TestSettersClampAndCheckTheKind(t *testing.T) {
	sc := schema(t, nil)
	s := store.New(kernel.NewWorld(1), sc)
	f := idsOf(sc)
	id := spawn(t, s, "")
	tests := []struct {
		name string
		set  func() error
		want func() bool
	}{
		{"a number above max", func() error { return s.SetNumber(id, f.weight, 25) }, func() bool {
			v, _ := s.Number(id, f.weight)
			return v == 10
		}},
		{"an integer below min", func() error { return s.SetInt(id, f.level, -3) }, func() bool {
			v, _ := s.Int(id, f.level)
			return v == 0
		}},
		{"a flag", func() error { return s.SetFlag(id, f.awake, true) }, func() bool { return s.Flag(id, f.awake) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.set(); err != nil {
				t.Fatal(err)
			}
			if !tt.want() {
				t.Error("the value read back is wrong")
			}
		})
	}
	if err := s.SetNumber(id, f.glyph, 1); err == nil {
		t.Error("a number set on a string field")
	}
	if err := s.SetNumber(99, f.weight, 1); err == nil {
		t.Error("a number set on no entity")
	}
}

func TestACounterThatReachesZeroIsGone(t *testing.T) {
	sc := schema(t, nil)
	s := store.New(kernel.NewWorld(1), sc)
	f := idsOf(sc)
	arm := spawn(t, s, "part.human_arm")
	action, _ := sc.NameID("action")
	speed, _ := sc.NameID("speed")
	if err := s.AddCount(arm, f.grants, speed, 2); err != nil {
		t.Fatal(err)
	}
	if got := s.Counts(arm, f.grants); len(got) != 2 || got[0].Key > got[1].Key {
		t.Errorf("counts = %+v, want two sorted by key", got)
	}
	for _, key := range []registry.ID{action, speed} {
		if err := s.AddCount(arm, f.grants, key, -s.Count(arm, f.grants, key)); err != nil {
			t.Fatal(err)
		}
	}
	if s.HasField(arm, f.grants) {
		t.Error("an empty counter map is still present")
	}
}

func TestTagsExpireInUIDOrder(t *testing.T) {
	sc := schema(t, nil)
	s := store.New(kernel.NewWorld(1), sc)
	f := idsOf(sc)
	first, second, forever := spawn(t, s, ""), spawn(t, s, ""), spawn(t, s, "")
	s.Tag(second, f.marked, 5)
	s.Tag(first, f.marked, 4)
	s.Tag(forever, f.marked, 0)
	if got := s.Expire(3); len(got) != 0 {
		t.Errorf("expired at 3: %v", got)
	}
	got := s.Expire(5)
	want := []store.Expired{{ID: first, Tag: f.marked}, {ID: second, Tag: f.marked}}
	if !slices.Equal(got, want) {
		t.Errorf("expired = %v, want %v", got, want)
	}
	if s.Has(first, f.marked) || !s.Has(forever, f.marked) {
		t.Error("the wrong tags are left")
	}
}

func TestRelationsGoBothWaysAndDespawnCutsThem(t *testing.T) {
	sc := schema(t, nil)
	s := store.New(kernel.NewWorld(1), sc)
	f := idsOf(sc)
	body := spawn(t, s, "")
	parts := []kernel.UID{spawn(t, s, ""), spawn(t, s, ""), spawn(t, s, "")}
	for _, part := range slices.Backward(parts) {
		if err := s.Relate(part, f.partOf, body); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.Sources(body, f.partOf); !slices.Equal(got, parts) {
		t.Errorf("sources = %v, want %v in UID order", got, parts)
	}
	s.Despawn(parts[1])
	if got := s.Sources(body, f.partOf); !slices.Equal(got, []kernel.UID{parts[0], parts[2]}) {
		t.Errorf("sources after despawning a part = %v", got)
	}
	s.Despawn(body)
	if _, ok := s.Target(parts[0], f.partOf); ok {
		t.Error("a part still points at its despawned body")
	}
}

// TestQueriesComeBackInUIDOrder spawns and despawns at random, so rows are reused out of UID order.
func TestQueriesComeBackInUIDOrder(t *testing.T) {
	sc := schema(t, nil)
	f := idsOf(sc)
	rapid.Check(t, func(rt *rapid.T) {
		s := store.New(kernel.NewWorld(1), sc)
		var live []kernel.UID
		for range rapid.IntRange(1, 40).Draw(rt, "ops") {
			if len(live) > 0 && rapid.Bool().Draw(rt, "despawn") {
				i := rapid.IntRange(0, len(live)-1).Draw(rt, "which")
				s.Despawn(live[i])
				live = slices.Delete(live, i, i+1)
				continue
			}
			live = append(live, spawn(rt, s, "template.person.reaper"))
		}
		got := slices.Collect(s.Query(store.Query{Fields: []registry.FieldID{f.faction}}))
		slices.Sort(live)
		if !slices.Equal(got, live) {
			rt.Fatalf("query = %v, want %v", got, live)
		}
	})
}

func TestExportThenImportGivesTheSameStore(t *testing.T) {
	sc := schema(t, nil)
	f := idsOf(sc)
	world := kernel.NewWorld(1)
	s := store.New(world, sc)
	body := spawn(t, s, "template.person.reaper")
	arm := spawn(t, s, "part.human_arm")
	if err := s.Relate(arm, f.partOf, body); err != nil {
		t.Fatal(err)
	}
	if err := s.SetNumber(body, f.weight, 2.5); err != nil {
		t.Fatal(err)
	}
	s.Tag(arm, f.marked, 9)
	saved := s.Export()
	loaded := store.New(world, sc)
	if err := loaded.Import(saved); err != nil {
		t.Fatal(err)
	}
	again, _ := json.Marshal(loaded.Export())
	first, _ := json.Marshal(saved)
	if string(again) != string(first) {
		t.Errorf("export after import:\n%s\nwant\n%s", again, first)
	}
	if err := loaded.Import(store.Saved{Entities: []store.SavedEntity{{UID: 3}, {UID: 3}}}); err == nil {
		t.Error("a UID twice was imported")
	}
}

func TestRebindKeepsByNameAndDropsWhatIsNoLongerDeclared(t *testing.T) {
	sc := schema(t, nil)
	f := idsOf(sc)
	s := store.New(kernel.NewWorld(1), sc)
	body := spawn(t, s, "template.person.reaper")
	if err := s.SetNumber(body, f.weight, 3); err != nil {
		t.Fatal(err)
	}
	renumbered := schema(t, func(d *registry.SchemaDef) {
		delete(d.Fields, "glyph")
		d.Fields["aaa"] = registry.FieldDef{Kind: registry.KindNumber}
	})
	s.Rebind(renumbered)
	g := idsOf(renumbered)
	if v, ok := s.Number(body, g.weight); !ok || v != 3 {
		t.Errorf("weight after rebinding = %v, %v; want 3", v, ok)
	}
	if faction, _ := s.ID(body, g.faction); renumbered.Name(faction) != "faction.party" {
		t.Errorf("faction after rebinding = %q", renumbered.Name(faction))
	}
	if g.glyph != 0 || s.HasField(body, g.glyph) {
		t.Error("the dropped glyph field survived")
	}
}

func TestTheStoreEmitsItsEventsInTheOrderOfTheWrites(t *testing.T) {
	sc := schema(t, func(def *registry.SchemaDef) {
		low := 0.0
		def.Fields["level"] = registry.FieldDef{Kind: registry.KindInteger, Min: &low, Watched: true}
	})
	world := kernel.NewWorld(1)
	world.Queue(true)
	s := store.New(world, sc)
	f := idsOf(sc)
	reaper := spawn(t, s, "template.person.reaper")
	other := spawn(t, s, "")
	s.Tag(reaper, f.marked, 5)
	for _, level := range []int64{3, 3, 4} {
		if err := s.SetInt(reaper, f.level, level); err != nil {
			t.Fatal(err)
		}
	}
	if err := s.SetNumber(reaper, f.weight, 2); err != nil {
		t.Fatal(err)
	}
	s.Despawn(other)
	s.Expire(5)
	want := []kernel.Event{
		kernel.Declared{
			Kind:   store.Spawned,
			Params: map[string]any{"entity": reaper, "template": "template.person.reaper"},
		},
		kernel.Declared{Kind: store.Spawned, Params: map[string]any{"entity": other, "template": ""}},
		kernel.Declared{Kind: store.Changed, Params: map[string]any{"entity": reaper, "field": "level"}},
		kernel.Declared{Kind: store.Changed, Params: map[string]any{"entity": reaper, "field": "level"}},
		kernel.Declared{Kind: store.Despawned, Params: map[string]any{"entity": other}},
		kernel.Declared{Kind: store.TagExpired, Params: map[string]any{"entity": reaper, "tag": "marked"}},
	}
	if got := world.TakeEvents(); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %v\nwant %v", got, want)
	}
	if got := world.TakeEvents(); len(got) != 0 {
		t.Errorf("the queue kept %d events after they were taken", len(got))
	}
}

func TestAWorldNotQueuingKeepsNoEvents(t *testing.T) {
	world := kernel.NewWorld(1)
	s := store.New(world, schema(t, nil))
	spawn(t, s, "")
	if got := world.TakeEvents(); len(got) != 0 {
		t.Errorf("queued %d events with the queue off", len(got))
	}
}

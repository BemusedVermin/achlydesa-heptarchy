package store_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

func TestTheStoreEmitsEventsInTheOrderTheWritesHappen(t *testing.T) {
	sc := schema(t, func(d *registry.SchemaDef) {
		weight := d.Fields["weight"]
		weight.Watched = true
		d.Fields["weight"] = weight
	})
	f := idsOf(sc)
	s := store.New(kernel.NewWorld(1), sc)
	body := spawn(t, s, "template.person.reaper")
	other := spawn(t, s, "")
	s.Tag(other, f.marked, 3)
	writes := []func() error{
		func() error { return s.SetNumber(body, f.weight, 4) },
		func() error { return s.SetNumber(body, f.weight, 4) },
		func() error { return s.SetFlag(body, f.awake, true) },
		func() error { s.Expire(3); return nil },
		func() error { s.Despawn(other); return nil },
		func() error { s.Clear(body, f.weight); return nil },
	}
	for _, write := range writes {
		if err := write(); err != nil {
			t.Fatal(err)
		}
	}
	want := []store.Event{
		{Kind: store.Spawned, ID: body},
		{Kind: store.Spawned, ID: other},
		{Kind: store.Changed, ID: body, Field: f.weight},
		{Kind: store.TagExpired, ID: other, Tag: f.marked},
		{Kind: store.Despawned, ID: other},
		{Kind: store.Changed, ID: body, Field: f.weight},
	}
	if got := s.Drain(); !slices.Equal(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}
	if got := s.Drain(); len(got) != 0 {
		t.Errorf("a second drain gave %v, want nothing", got)
	}
	if err := s.Import(s.Export()); err != nil {
		t.Fatal(err)
	}
	if got := s.Drain(); len(got) != 0 {
		t.Errorf("an import emitted %v, want nothing", got)
	}
}

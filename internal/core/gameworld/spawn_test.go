package gameworld

import (
	"strings"
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
)

func newSampleWorld(t *testing.T, seed uint64) *World {
	t.Helper()
	w := NewWorld(seed)
	w.Content = contenttest.Sample(t)
	return w
}

func TestSpawnParty(t *testing.T) {
	w := newSampleWorld(t, 1)
	party, err := w.Spawn("template.party.main", nil)
	if err != nil {
		t.Fatal(err)
	}
	partyMap := ecs.NewMap[comp.Party](w.ECS)
	if _, placed := w.Position(party); w.UIDOf(party) == 0 || placed {
		t.Fatal("party needs a UID and no position")
	}
	var got []api.ContentID
	var colors []string
	var uids []api.UID
	for _, e := range w.Sources(party, w.Lib().MemberOf) {
		got = append(got, w.TemplateOf(e))
		uids = append(uids, w.UIDOf(e))
		if _, placed := w.Position(e); placed {
			t.Error("member has a position")
		}
		if target, _ := w.Target(e, w.Lib().MemberOf); target != party {
			t.Error("member not member_of the party")
		}
		look, _ := w.Appearance(e)
		if look.Glyph != "@" {
			t.Errorf("glyph = %q", look.Glyph)
		}
		colors = append(colors, look.Color)
	}
	if len(got) != 2 || got[0] != "template.person.reaper" || got[1] != "template.person.salken" {
		t.Fatalf("members = %v", got)
	}
	if colors[0] == colors[1] {
		t.Errorf("members share a color: %v", colors)
	}
	if uids[0] > uids[1] {
		t.Errorf("members out of order: %v", uids)
	}
	if p := *partyMap.Get(party); p.Slots != 4 || p.Leader != uids[0] {
		t.Errorf("Party = %+v, want slots 4 leader %d", p, uids[0])
	}
}

func TestDespawnRemovesAttachedParts(t *testing.T) {
	w := newSampleWorld(t, 1)
	body, err := w.Spawn("template.person.reaper", nil)
	if err != nil {
		t.Fatal(err)
	}
	other, err := w.Spawn("template.person.reaper", nil)
	if err != nil {
		t.Fatal(err)
	}
	partOf := w.Lib().PartOf
	attach := func(part, to ecs.Entity) {
		t.Helper()
		if err := w.Relate(part, partOf, to); err != nil {
			t.Fatal(err)
		}
	}
	attached := w.NewIdentified("part.test")
	attach(attached, body)
	nested := w.NewIdentified("part.test")
	attach(nested, attached)
	severed := w.NewIdentified("part.test")
	kept := w.NewIdentified("part.test")
	attach(kept, other)
	attachedUID := w.UIDOf(attached)

	w.Despawn(body)

	if w.ECS.Alive(attached) || w.ECS.Alive(nested) {
		t.Error("a part survived its body")
	}
	if _, ok := w.ByUID(attachedUID); ok {
		t.Error("attached part still in the UID index")
	}
	if w.Store().Alive(attachedUID) {
		t.Error("attached part still in the store")
	}
	if !w.ECS.Alive(severed) || !w.ECS.Alive(kept) {
		t.Error("an unrelated part was removed")
	}
	if target, ok := w.Target(kept, partOf); !ok || target != other {
		t.Error("the kept part lost its body")
	}
}

func TestByUIDAndDespawn(t *testing.T) {
	w := newSampleWorld(t, 1)
	e, err := w.Spawn("template.person.reaper", nil)
	if err != nil {
		t.Fatal(err)
	}
	uid := w.UIDOf(e)
	if found, ok := w.ByUID(uid); !ok || found != e {
		t.Fatalf("ByUID(%d) = %v, %v", uid, found, ok)
	}
	w.Despawn(e)
	if _, ok := w.ByUID(uid); ok {
		t.Error("ByUID finds a despawned entity")
	}
	w.Despawn(e)
	next, err := w.Spawn("template.person.reaper", nil)
	if err != nil {
		t.Fatal(err)
	}
	if w.UIDOf(next) == uid {
		t.Error("UID was reused")
	}
}

func TestSpawnPositionsEntity(t *testing.T) {
	w := newSampleWorld(t, 1)
	at := api.Cell{Hex: api.Hex{Q: 3}, Depth: 1}
	e, err := w.Spawn("template.person.salken", &at)
	if err != nil {
		t.Fatal(err)
	}
	if got, placed := w.Position(e); !placed || got != at {
		t.Errorf("position = %+v %v, want %+v", got, placed, at)
	}
	uid := w.UIDOf(e)
	w.Despawn(e)
	if _, placed := w.Space().Position(uid); placed || len(w.Space().At(at)) != 0 {
		t.Error("a despawned entity still stands in space")
	}
}

func TestSpawnersRunInOrder(t *testing.T) {
	w := newSampleWorld(t, 1)
	var calls []string
	for _, name := range []string{"first", "second"} {
		err := w.RegisterSpawner(Spawner{Name: name, Apply: func(*World, ecs.Entity, content.Template) error {
			calls = append(calls, name)
			return nil
		}})
		if err != nil {
			t.Fatal(err)
		}
	}
	if _, err := w.Spawn("template.person.reaper", nil); err != nil {
		t.Fatal(err)
	}
	if strings.Join(calls, ",") != "first,second" {
		t.Errorf("calls = %v", calls)
	}
	if err := w.RegisterSpawner(
		Spawner{Name: "first", Apply: func(*World, ecs.Entity, content.Template) error { return nil }},
	); err == nil {
		t.Error("duplicate spawner name accepted")
	}
}

func TestSpawnFailureRemovesEntity(t *testing.T) {
	w := newSampleWorld(t, 1)
	if err := w.RegisterSpawner(Spawner{Name: "boom", Apply: func(*World, ecs.Entity, content.Template) error {
		return errBoom
	}}); err != nil {
		t.Fatal(err)
	}
	if _, err := w.Spawn("template.party.main", nil); err == nil {
		t.Fatal("want an error")
	}
	if n := len(w.Links()); n != 0 {
		t.Errorf("%d entities left behind", n)
	}
}

type testError string

func (e testError) Error() string { return string(e) }

const errBoom = testError("boom")

func TestSpawnErrors(t *testing.T) {
	w := newSampleWorld(t, 1)
	if _, err := w.Spawn("template.nope", nil); err == nil {
		t.Error("unknown template accepted")
	}
	if _, err := NewWorld(1).Spawn("template.person.reaper", nil); err == nil {
		t.Error("spawn without content accepted")
	}
}

func TestSpawnDeterministicUIDs(t *testing.T) {
	var runs [2][]api.UID
	for i := range runs {
		w := newSampleWorld(t, 42)
		for _, template := range []api.ContentID{"template.party.main", "template.person.salken", "template.party.main"} {
			e, err := w.Spawn(template, nil)
			if err != nil {
				t.Fatal(err)
			}
			runs[i] = append(runs[i], w.UIDOf(e))
		}
	}
	if len(runs[0]) != 3 || runs[0][0] != runs[1][0] || runs[0][1] != runs[1][1] || runs[0][2] != runs[1][2] {
		t.Errorf("UIDs differ: %v vs %v", runs[0], runs[1])
	}
}

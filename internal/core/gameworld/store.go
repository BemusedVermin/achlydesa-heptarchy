package gameworld

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

// The names of the content library's fields and relations this game reads, from content/lib.
const (
	FieldGlyph       = "glyph"
	FieldColor       = "color"
	FieldSprite      = "sprite"
	FieldFaction     = "faction"
	FieldGrants      = "grants"
	RelationPartOf   = "part_of"
	RelationMemberOf = "member_of"
)

// Lib is the content library's fields and relations, resolved against the world's content once per
// content, so no step looks one up by name. One the content doesn't declare is 0: it reads as absent
// and can't be written.
type Lib struct {
	Glyph, Color, Sprite, Faction, Grants registry.FieldID
	PartOf, MemberOf                      registry.RelationID
	// Keep is the relation the content's world.keep_around names.
	Keep registry.RelationID
}

// Store returns the entities' declared state, laid out by the world's content. When the content has
// changed since the last call, it first re-interns the live state by name.
func (w *World) Store() *store.Store {
	schema := w.Content.Schema()
	if w.store == nil {
		w.store = store.New(w.World, schema)
		w.lib = resolveLib(w.Content, schema)
	} else if w.store.Schema() != schema {
		w.store.Rebind(schema)
		w.lib = resolveLib(w.Content, schema)
	}
	return w.store
}

// Lib returns the library's IDs in the world's content.
func (w *World) Lib() Lib {
	w.Store()
	return w.lib
}

func resolveLib(reg *registry.Registry, schema *registry.Schema) Lib {
	field := func(name string) registry.FieldID {
		id, _ := schema.FieldID(name)
		return id
	}
	relation := func(name string) registry.RelationID {
		id, _ := schema.RelationID(name)
		return id
	}
	lib := Lib{
		Glyph: field(FieldGlyph), Color: field(FieldColor), Sprite: field(FieldSprite),
		Faction: field(FieldFaction), Grants: field(FieldGrants),
		PartOf: relation(RelationPartOf), MemberOf: relation(RelationMemberOf),
	}
	if reg != nil {
		lib.Keep = relation(reg.World().KeepAround)
	}
	return lib
}

// link ties an Ark entity to its UID both ways.
func (w *World) link(e ecs.Entity, uid api.UID) {
	index := int(e.ID())
	if index >= len(w.uids) {
		w.uids = append(w.uids, make([]api.UID, index+1-len(w.uids))...)
	}
	w.uids[index] = uid
	w.byUID[uid] = e
}

// Link ties a saved UID to the Ark entity holding the rest of that entity's components.
type Link struct {
	UID    api.UID    `json:"uid"`
	Entity ecs.Entity `json:"entity"`
}

// Links lists every live entity's link, by UID.
func (w *World) Links() []Link {
	links := make([]Link, 0, len(w.byUID))
	for uid, e := range w.byUID {
		links = append(links, Link{UID: uid, Entity: e})
	}
	slices.SortFunc(links, func(a, b Link) int { return cmp.Compare(a.UID, b.UID) })
	return links
}

// Restore replaces the store with a saved one and relinks each UID to its saved Ark entity, which
// must already be alive: load the ECS first.
func (w *World) Restore(saved store.Saved, links []Link) error {
	if err := w.Store().Import(saved); err != nil {
		return fmt.Errorf("gameworld: restore: %w", err)
	}
	w.uids, w.byUID = nil, map[api.UID]ecs.Entity{}
	for _, l := range links {
		if !w.ECS.Alive(l.Entity) || !w.store.Alive(l.UID) {
			return fmt.Errorf("gameworld: restore: UID %d links to no live entity", l.UID)
		}
		if _, dup := w.byUID[l.UID]; dup {
			return fmt.Errorf("gameworld: duplicate UID %d", l.UID)
		}
		w.link(l.Entity, l.UID)
	}
	return nil
}

// Target is the entity the relation points to from e.
func (w *World) Target(e ecs.Entity, rel registry.RelationID) (ecs.Entity, bool) {
	uid := w.UIDOf(e)
	if uid == 0 {
		return ecs.Entity{}, false
	}
	target, ok := w.Store().Target(uid, rel)
	if !ok {
		return ecs.Entity{}, false
	}
	return w.ByUID(target)
}

// Sources lists the entities whose relation points to e, in UID order.
func (w *World) Sources(e ecs.Entity, rel registry.RelationID) []ecs.Entity {
	uid := w.UIDOf(e)
	if uid == 0 {
		return nil
	}
	uids := w.Store().Sources(uid, rel)
	if len(uids) == 0 {
		return nil
	}
	out := make([]ecs.Entity, 0, len(uids))
	for _, source := range uids {
		if s, ok := w.byUID[source]; ok {
			out = append(out, s)
		}
	}
	return out
}

// Relate points e's relation at target, replacing any target it had.
func (w *World) Relate(e ecs.Entity, rel registry.RelationID, target ecs.Entity) error {
	return w.Store().Relate(w.UIDOf(e), rel, w.UIDOf(target))
}

// Unrelate removes e's relation, if it has one.
func (w *World) Unrelate(e ecs.Entity, rel registry.RelationID) {
	w.Store().Unrelate(w.UIDOf(e), rel)
}

// Appearance is how an entity is drawn.
type Appearance struct {
	// Glyph is one grapheme, for the terminal.
	Glyph  string
	Color  string
	Sprite string
}

// Appearance returns how the entity is drawn; false when it has no glyph.
func (w *World) Appearance(e ecs.Entity) (Appearance, bool) {
	st, lib, uid := w.Store(), w.lib, w.UIDOf(e)
	glyph, ok := st.String(uid, lib.Glyph)
	if !ok {
		return Appearance{}, false
	}
	color, _ := st.String(uid, lib.Color)
	sprite, _ := st.String(uid, lib.Sprite)
	return Appearance{Glyph: glyph, Color: color, Sprite: sprite}, true
}

// SetAppearance sets how the entity is drawn; an empty color or sprite clears it.
func (w *World) SetAppearance(e ecs.Entity, look Appearance) error {
	st, lib, uid := w.Store(), w.lib, w.UIDOf(e)
	if err := st.SetString(uid, lib.Glyph, look.Glyph); err != nil {
		return err
	}
	optional := []struct {
		field registry.FieldID
		value string
	}{{lib.Color, look.Color}, {lib.Sprite, look.Sprite}}
	for _, o := range optional {
		if o.value == "" {
			st.Clear(uid, o.field)
		} else if err := st.SetString(uid, o.field, o.value); err != nil {
			return err
		}
	}
	return nil
}

// Faction returns the side ("faction." ID) the entity fights for; false when it has none.
func (w *World) Faction(e ecs.Entity) (api.ContentID, bool) {
	st := w.Store()
	id, ok := st.ID(w.UIDOf(e), w.lib.Faction)
	if !ok {
		return "", false
	}
	return api.ContentID(st.Schema().Name(id)), true
}

// SetFaction sets the side the entity fights for.
func (w *World) SetFaction(e ecs.Entity, faction api.ContentID) error {
	st := w.Store()
	id, ok := st.Schema().NameID(string(faction))
	if !ok {
		return fmt.Errorf("gameworld: unknown faction %q", faction)
	}
	return st.SetID(w.UIDOf(e), w.lib.Faction, id)
}

// Grants returns what the part grants, by kind, sorted by kind's interned ID. The slice is the
// store's: don't change it.
func (w *World) Grants(part ecs.Entity) []registry.Count {
	return w.Store().Counts(w.UIDOf(part), w.lib.Grants)
}

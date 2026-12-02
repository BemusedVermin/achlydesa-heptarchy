package gameworld

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
)

// Spawner adds the components for one template field. Spawners run in registration order, after
// the store has given the entity its UID and its template's declared fields, and after the position.
type Spawner struct {
	Name  string
	Apply func(w *World, e ecs.Entity, t content.Template) error
}

// mappers caches the Ark component maps spawning uses.
type mappers struct {
	party *ecs.Map[comp.Party]
}

func newMappers(world *ecs.World) *mappers {
	return &mappers{party: ecs.NewMap[comp.Party](world)}
}

// RegisterSpawner adds a spawner to run after those already registered. Names must be unique.
func (w *World) RegisterSpawner(s Spawner) error {
	if s.Name == "" || s.Apply == nil {
		return errors.New("gameworld: a spawner needs a name and an Apply function")
	}
	for _, existing := range w.spawners {
		if existing.Name == s.Name {
			return fmt.Errorf("gameworld: spawner %q already registered", s.Name)
		}
	}
	w.spawners = append(w.spawners, s)
	return nil
}

// Spawn builds an entity from a template: a new UID and the template's declared fields, a position
// in space when at is not nil, then whatever the spawners add. If a spawner fails, the entity is
// removed again and the error returned.
func (w *World) Spawn(template api.ContentID, at *api.Cell) (ecs.Entity, error) {
	if w.Content == nil {
		return ecs.Entity{}, errors.New("gameworld: spawn: world has no content")
	}
	def, ok := w.Content.Template(template)
	if !ok {
		return ecs.Entity{}, fmt.Errorf("gameworld: spawn: unknown template %q", template)
	}
	e, err := w.newEntity(template)
	if err != nil {
		return ecs.Entity{}, err
	}
	if at != nil {
		if err := w.space.Place(w.UIDOf(e), *at); err != nil {
			w.Despawn(e)
			return ecs.Entity{}, fmt.Errorf("gameworld: spawn %q: %w", template, err)
		}
	}
	for _, spawner := range w.spawners {
		if err := spawner.Apply(w, e, def); err != nil {
			w.Despawn(e)
			return ecs.Entity{}, fmt.Errorf("gameworld: spawn %q: spawner %q: %w", template, spawner.Name, err)
		}
	}
	return e, nil
}

// NewIdentified makes an entity with a new UID and its template's declared fields, but none of what
// spawners add, for things such as body parts and landmarks. The caller adds the rest. A name the
// content doesn't declare as a template gives an entity of no template, which tests use.
func (w *World) NewIdentified(template api.ContentID) ecs.Entity {
	e, err := w.newEntity(template)
	if err != nil {
		e, _ = w.newEntity("")
	}
	return e
}

func (w *World) newEntity(template api.ContentID) (ecs.Entity, error) {
	st := w.Store()
	id, ok := st.Schema().TemplateID(string(template))
	if !ok && template != "" {
		return ecs.Entity{}, fmt.Errorf("gameworld: %q is no template the content declares", template)
	}
	uid, err := st.Spawn(id)
	if err != nil {
		return ecs.Entity{}, err
	}
	e := w.ECS.NewEntity()
	w.link(e, uid)
	return e, nil
}

// Despawn removes the entity, its declared state and its UID index entry. The UID is never reused.
// Parts still attached to it go too, children first; parts severed earlier are left alone.
// Despawning a dead entity does nothing.
func (w *World) Despawn(e ecs.Entity) {
	if !w.ECS.Alive(e) {
		return
	}
	for _, part := range w.Sources(e, w.Lib().PartOf) {
		w.Despawn(part)
	}
	if uid := w.UIDOf(e); uid != 0 {
		w.Store().Despawn(uid)
		delete(w.byUID, uid)
		w.uids[e.ID()] = 0
		w.space.Remove(uid)
		w.observe.Drop(uid)
	}
	w.ECS.RemoveEntity(e)
}

// ByUID finds the live entity with the UID.
func (w *World) ByUID(uid api.UID) (ecs.Entity, bool) {
	e, ok := w.byUID[uid]
	return e, ok
}

// UIDOf returns the entity's UID, or 0 when it is dead or has none.
func (w *World) UIDOf(e ecs.Entity) api.UID {
	if index := int(e.ID()); index < len(w.uids) && w.ECS.Alive(e) {
		return w.uids[index]
	}
	return 0
}

// TemplateOf returns the entity's template ID, or "" when it is dead or has no template.
func (w *World) TemplateOf(e ecs.Entity) api.ContentID {
	uid := w.UIDOf(e)
	if uid == 0 {
		return ""
	}
	st := w.Store()
	return api.ContentID(st.Schema().TemplateName(st.Template(uid)))
}

// CompareUID orders two entities by UID. An entity with no UID has UID 0 and sorts first.
func (w *World) CompareUID(a, b ecs.Entity) int {
	return cmp.Compare(w.UIDOf(a), w.UIDOf(b))
}

// SortByUID sorts the entities by UID in place, keeping the order of equal ones, and returns them.
func (w *World) SortByUID(entities []ecs.Entity) []ecs.Entity {
	slices.SortStableFunc(entities, w.CompareUID)
	return entities
}

// Alive reports whether the entity exists. The zero entity is never alive.
func (w *World) Alive(e ecs.Entity) bool {
	return w.ECS.Alive(e)
}

// Put sets the entity's component to v, adding it if the entity has none.
func Put[T any](w *World, e ecs.Entity, v T) {
	components := ecs.NewMap[T](w.ECS)
	if components.Has(e) {
		*components.Get(e) = v
		return
	}
	components.Add(e, &v)
}

// registerCoreSpawners adds the spawners for the components this package owns.
func (w *World) registerCoreSpawners() {
	// The names are fixed and distinct, so registration cannot fail.
	_ = w.RegisterSpawner(Spawner{Name: "party", Apply: spawnParty})
	_ = w.RegisterSpawner(Spawner{Name: "party_members", Apply: spawnPartyMembers})
}

// spawnParty gives a party template its Party component, with the slot count copied from content.
func spawnParty(w *World, e ecs.Entity, t content.Template) error {
	if t.Party == nil {
		return nil
	}
	w.maps.party.Add(e, &comp.Party{
		Slots: w.Content.Party().Slots, Control: api.ControlFollow, ControlBy: api.ControlByPlayer,
	})
	return nil
}

// spawnPartyMembers spawns each member without a position, ties it to the party, and makes the first lead.
func spawnPartyMembers(w *World, e ecs.Entity, t content.Template) error {
	if t.Party == nil {
		return nil
	}
	members := make([]ecs.Entity, 0, len(t.Party.Members))
	undo := func() {
		for _, spawned := range members {
			w.Despawn(spawned)
		}
	}
	for _, template := range t.Party.Members {
		member, err := w.Spawn(template, nil)
		if err != nil {
			undo()
			return err
		}
		members = append(members, member)
		if err := w.Relate(member, w.Lib().MemberOf, e); err != nil {
			undo()
			return err
		}
	}
	party := w.maps.party.Get(e)
	for _, member := range members {
		party.Order = append(party.Order, w.UIDOf(member))
	}
	if len(members) > 0 {
		party.Leader = party.Order[0]
	}
	return nil
}

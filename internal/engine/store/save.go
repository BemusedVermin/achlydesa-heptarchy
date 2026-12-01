package store

import (
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// Saved is the store as plain data, with every field, tag, relation, template and ID by name, so it
// survives content that numbers them differently.
type Saved struct {
	// Entities is in UID order.
	Entities []SavedEntity `json:"entities"`
}

// SavedEntity is one entity. Each map is keyed by field, tag or relation name.
type SavedEntity struct {
	UID      kernel.UID                `json:"uid"`
	Template string                    `json:"template,omitempty"`
	Numbers  map[string]float64        `json:"numbers,omitempty"`
	Ints     map[string]int64          `json:"ints,omitempty"`
	Flags    map[string]bool           `json:"flags,omitempty"`
	IDs      map[string]string         `json:"ids,omitempty"`
	Strings  map[string]string         `json:"strings,omitempty"`
	Counts   map[string]map[string]int `json:"counts,omitempty"`
	// Tags maps each tag to the tick it ends, 0 for no end.
	Tags      map[string]int64      `json:"tags,omitempty"`
	Relations map[string]kernel.UID `json:"relations,omitempty"`
}

// Export writes the store as plain data.
func (s *Store) Export() Saved {
	var ids []kernel.UID
	for _, id := range s.uids {
		if id != 0 {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	saved := Saved{Entities: make([]SavedEntity, 0, len(ids))}
	for _, id := range ids {
		saved.Entities = append(saved.Entities, s.exportEntity(id))
	}
	return saved
}

func (s *Store) exportEntity(id kernel.UID) SavedEntity {
	r, _ := s.row(id)
	out := SavedEntity{UID: id, Template: s.schema.TemplateName(s.templates[r])}
	for f := range s.columns {
		c := &s.columns[f]
		if f == 0 || !c.present.has(r) {
			continue
		}
		name := c.field.Name
		switch c.field.Kind {
		case registry.KindNumber:
			out.Numbers = put(out.Numbers, name, c.numbers[r])
		case registry.KindInteger:
			out.Ints = put(out.Ints, name, c.ints[r])
		case registry.KindFlag:
			out.Flags = put(out.Flags, name, c.ints[r] != 0)
		case registry.KindID:
			out.IDs = put(out.IDs, name, s.schema.Name(c.ids[r]))
		case registry.KindString:
			out.Strings = put(out.Strings, name, c.strings[r])
		case registry.KindCounter:
			counts := map[string]int{}
			for _, entry := range c.counts[r] {
				counts[s.schema.Name(entry.Key)] = entry.Count
			}
			out.Counts = put(out.Counts, name, counts)
		}
	}
	for t := range s.tags {
		if t != 0 && s.tags[t].present.has(r) {
			out.Tags = put(out.Tags, s.schema.TagName(registry.TagID(t)), s.tags[t].until[r])
		}
	}
	for rel := range s.relations {
		if target, ok := s.Target(id, registry.RelationID(rel)); ok {
			out.Relations = put(out.Relations, s.schema.RelationName(registry.RelationID(rel)), target)
		}
	}
	return out
}

func put[V any](m map[string]V, key string, v V) map[string]V {
	if m == nil {
		m = map[string]V{}
	}
	m[key] = v
	return m
}

// Import replaces the store's entities with saved ones, resolving every name against the store's
// schema. A value the content no longer declares, or no longer declares of that kind, is dropped, as
// is a template, ID or relation target it no longer has: hot reload needs that.
func (s *Store) Import(saved Saved) error {
	seen := map[kernel.UID]bool{}
	for _, entity := range saved.Entities {
		if entity.UID == 0 || seen[entity.UID] {
			return fmt.Errorf("store: import: UID %d is zero or twice", entity.UID)
		}
		seen[entity.UID] = true
	}
	fresh := New(s.world, s.schema)
	fresh.load(saved)
	*s = *fresh
	return nil
}

// Rebind lays the store out by another schema, keeping by name every value the new content still
// declares. Hot reload calls it once per swap.
func (s *Store) Rebind(schema *registry.Schema) {
	saved := s.Export()
	fresh := New(s.world, schema)
	fresh.load(saved)
	*s = *fresh
}

// load inserts the entities, then their values. A setter's error means the value doesn't fit the
// schema, and such values are dropped. Loading is no change to the world, so it emits nothing.
func (s *Store) load(saved Saved) {
	defer func() { s.events = nil }()
	for _, entity := range saved.Entities {
		t, _ := s.schema.TemplateID(entity.Template)
		s.insert(entity.UID, t)
	}
	for _, e := range saved.Entities {
		field := func(name string) registry.FieldID {
			f, _ := s.schema.FieldID(name)
			return f
		}
		for _, name := range sortedNames(e.Numbers) {
			_ = s.SetNumber(e.UID, field(name), e.Numbers[name])
		}
		for _, name := range sortedNames(e.Ints) {
			_ = s.SetInt(e.UID, field(name), e.Ints[name])
		}
		for _, name := range sortedNames(e.Flags) {
			_ = s.SetFlag(e.UID, field(name), e.Flags[name])
		}
		for _, name := range sortedNames(e.IDs) {
			if id, ok := s.schema.NameID(e.IDs[name]); ok {
				_ = s.SetID(e.UID, field(name), id)
			}
		}
		for _, name := range sortedNames(e.Strings) {
			_ = s.SetString(e.UID, field(name), e.Strings[name])
		}
		for _, name := range sortedNames(e.Counts) {
			for _, key := range sortedNames(e.Counts[name]) {
				if id, ok := s.schema.NameID(key); ok {
					_ = s.AddCount(e.UID, field(name), id, e.Counts[name][key])
				}
			}
		}
		for _, name := range sortedNames(e.Tags) {
			if t, ok := s.schema.TagID(name); ok {
				s.Tag(e.UID, t, e.Tags[name])
			}
		}
		for _, name := range sortedNames(e.Relations) {
			if rel, ok := s.schema.RelationID(name); ok {
				_ = s.Relate(e.UID, rel, e.Relations[name])
			}
		}
	}
}

func sortedNames[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

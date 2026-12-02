package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strings"
)

// FieldKind is the shape of a declared field's value.
type FieldKind string

// The value kinds a field may declare.
const (
	KindNumber  FieldKind = "number"
	KindInteger FieldKind = "integer"
	KindFlag    FieldKind = "flag"
	KindID      FieldKind = "id"
	KindString  FieldKind = "string"
	// KindCounter is a counter map: a count per interned name, such as what a part grants.
	KindCounter FieldKind = "counter"
)

// SchemaDef declares the shapes of entity state: the fields, tags and relations the store holds, and
// which collections' records are templates that entities spawn from.
type SchemaDef struct {
	// Templates lists the collections whose records are templates, such as "templates" and "parts".
	Templates []Collection        `json:"templates,omitempty"`
	Fields    map[string]FieldDef `json:"fields,omitempty"`
	Tags      []string            `json:"tags,omitempty"`
	Relations []string            `json:"relations,omitempty"`
}

// FieldDef declares one field.
type FieldDef struct {
	Kind FieldKind `json:"kind"`
	// Min and Max bound a number or integer; the store clamps to them.
	Min *float64 `json:"min,omitempty"`
	Max *float64 `json:"max,omitempty"`
	// From is the dotted path in a template record that gives the field its value at spawn, such as
	// "appearance.glyph". A template without a value there spawns without the field.
	From string `json:"from,omitempty"`
	// Key and Count are what a counter map reads from each entry of the list at From: the entry's
	// member naming the key, and the member holding the count. Entries with one key add up.
	Key   string `json:"key,omitempty"`
	Count string `json:"count,omitempty"`
	// Watched makes the store emit changed whenever a write changes the field's value.
	Watched bool `json:"watched,omitempty"`
	// Perceivable puts the field in the percept of whoever sees the entity, and in its own.
	Perceivable bool `json:"perceivable,omitempty"`
}

// FieldID is a declared field's dense index; 0 is no field.
type FieldID uint16

// TagID is a declared tag's dense index; 0 is no tag.
type TagID uint16

// RelationID is a declared relation's dense index; 0 is no relation.
type RelationID uint16

// TemplateID is a template's dense index; 0 is no template.
type TemplateID uint32

// ID is an interned name: a content ID, or a value an ID field or counter key takes. 0 is none.
type ID uint32

// Field is a declared field, compiled.
type Field struct {
	Name string
	Kind FieldKind
	// Min and Max are the bounds, -Inf and +Inf when none is declared.
	Min, Max    float64
	Watched     bool
	Perceivable bool
}

// Count is one entry of a counter map.
type Count struct {
	Key   ID
	Count int
}

// Value is one field's value. Only the member the field's kind uses is set.
type Value struct {
	Field  FieldID
	Number float64
	Int    int64
	Flag   bool
	ID     ID
	String string
	// Counts is sorted by key, with no zero counts.
	Counts []Count
}

// SpawnPlan is what an entity of a template starts with.
type SpawnPlan struct {
	Values []Value
}

// Schema is the declared state, with every name interned as a dense index. Index 0 of each kind
// means none, so the zero value of each ID is safe to pass and reads as absent.
type Schema struct {
	fields     []Field
	fieldIDs   map[string]FieldID
	tags       []string
	tagIDs     map[string]TagID
	relations  []string
	relIDs     map[string]RelationID
	templates  []string
	plans      []SpawnPlan
	templateID map[string]TemplateID
	names      []string
	nameIDs    map[string]ID
}

// noSchema is the schema of no content: it declares nothing. Never written after init.
var noSchema = &Schema{
	fields: []Field{{}}, tags: []string{""}, relations: []string{""},
	templates: []string{""}, plans: []SpawnPlan{{}}, names: []string{""},
}

// Schema returns the compiled state schema. A nil registry's declares nothing.
func (r *Registry) Schema() *Schema {
	if r == nil || r.schema == nil {
		return noSchema
	}
	return r.schema
}

// FieldID returns the field with the name. Call it at load, never while a step runs.
func (r *Registry) FieldID(name string) (FieldID, bool) { return r.schema.FieldID(name) }

// FieldID returns the field with the name.
func (s *Schema) FieldID(name string) (FieldID, bool) {
	id, ok := s.fieldIDs[name]
	return id, ok
}

// TagID returns the tag with the name.
func (s *Schema) TagID(name string) (TagID, bool) {
	id, ok := s.tagIDs[name]
	return id, ok
}

// RelationID returns the relation with the name.
func (s *Schema) RelationID(name string) (RelationID, bool) {
	id, ok := s.relIDs[name]
	return id, ok
}

// TemplateID returns the template with the content ID.
func (s *Schema) TemplateID(name string) (TemplateID, bool) {
	id, ok := s.templateID[name]
	return id, ok
}

// NameID returns the interned name.
func (s *Schema) NameID(name string) (ID, bool) {
	id, ok := s.nameIDs[name]
	return id, ok
}

// Field returns the declared field; a field ID out of range gives the zero Field.
func (s *Schema) Field(id FieldID) Field {
	if int(id) >= len(s.fields) {
		return Field{}
	}
	return s.fields[id]
}

// Fields counts the field IDs, including the unused 0.
func (s *Schema) Fields() int { return len(s.fields) }

// Tags counts the tag IDs, including the unused 0.
func (s *Schema) Tags() int { return len(s.tags) }

// Relations counts the relation IDs, including the unused 0.
func (s *Schema) Relations() int { return len(s.relations) }

// TagName returns the tag's name, or "" for none.
func (s *Schema) TagName(id TagID) string { return at(s.tags, int(id)) }

// RelationName returns the relation's name, or "" for none.
func (s *Schema) RelationName(id RelationID) string { return at(s.relations, int(id)) }

// TemplateName returns the template's content ID, or "" for none.
func (s *Schema) TemplateName(id TemplateID) string { return at(s.templates, int(id)) }

// Name returns the interned name, or "" for none.
func (s *Schema) Name(id ID) string { return at(s.names, int(id)) }

// Plan returns what an entity of the template starts with; no template starts with nothing.
func (s *Schema) Plan(id TemplateID) SpawnPlan {
	if int(id) >= len(s.plans) {
		return SpawnPlan{}
	}
	return s.plans[id]
}

func at(names []string, index int) string {
	if index >= len(names) {
		return ""
	}
	return names[index]
}

// compileSchema interns the declared names and builds each template's spawn plan from its record,
// read through the bundle's JSON so that the engine names no member of any record.
func (r *Registry) compileSchema() []error {
	p := r.problems()
	def := r.bundle.Schema
	s := declare(p, def)
	r.schema = s
	if len(p.errs) > 0 {
		return p.errs
	}
	return r.planTemplates(p, s, def)
}

// DeclaredSchema compiles the fields, tags and relations of def alone, with no templates: for
// engine tests that need a schema without a whole content set.
func DeclaredSchema(def SchemaDef) (*Schema, error) {
	p := &problems{}
	s := declare(p, def)
	if err := errors.Join(p.errs...); err != nil {
		return nil, fmt.Errorf("schema: %w", err)
	}
	return s, nil
}

// declare interns the declared fields, tags and relations.
func declare(p *problems, def SchemaDef) *Schema {
	s := &Schema{
		fields: []Field{{}}, fieldIDs: map[string]FieldID{},
		tags: []string{""}, tagIDs: map[string]TagID{},
		relations: []string{""}, relIDs: map[string]RelationID{},
		templates: []string{""}, plans: []SpawnPlan{{}}, templateID: map[string]TemplateID{},
		names: []string{""}, nameIDs: map[string]ID{},
	}
	for _, name := range sortedKeys(def.Fields) {
		field := def.Fields[name]
		path := fmt.Sprintf("schema.fields[%q]", name)
		switch field.Kind {
		case KindNumber, KindInteger, KindFlag, KindID, KindString, KindCounter:
		default:
			p.addf("%s.kind: unknown kind %q", path, field.Kind)
		}
		if (field.Key != "" || field.Count != "") != (field.Kind == KindCounter && field.From != "") {
			p.addf("%s: key and count go with a counter map read from a list (from)", path)
		}
		bounds := Field{
			Name: name, Kind: field.Kind, Min: math.Inf(-1), Max: math.Inf(1),
			Watched: field.Watched, Perceivable: field.Perceivable,
		}
		if field.Min != nil {
			bounds.Min = *field.Min
		}
		if field.Max != nil {
			bounds.Max = *field.Max
		}
		if bounds.Min > bounds.Max {
			p.addf("%s: min %v is above max %v", path, bounds.Min, bounds.Max)
		}
		s.fieldIDs[name] = FieldID(len(s.fields))
		s.fields = append(s.fields, bounds)
	}
	for i, name := range def.Tags {
		if _, dup := s.tagIDs[name]; dup || name == "" {
			p.addf("schema.tags[%d]: %q is empty or declared twice", i, name)
			continue
		}
		s.tagIDs[name] = TagID(len(s.tags))
		s.tags = append(s.tags, name)
	}
	for i, name := range def.Relations {
		if _, dup := s.relIDs[name]; dup || name == "" {
			p.addf("schema.relations[%d]: %q is empty or declared twice", i, name)
			continue
		}
		s.relIDs[name] = RelationID(len(s.relations))
		s.relations = append(s.relations, name)
	}
	return s
}

// planTemplates interns the names templates use and builds each template's spawn plan.
func (r *Registry) planTemplates(p *problems, s *Schema, def SchemaDef) []error {
	collections, err := bundleCollections(r.bundle)
	if err != nil {
		return []error{fmt.Errorf("schema: %w", err)}
	}
	names := map[string]bool{}
	for _, records := range collections {
		for id := range records {
			if idPattern.MatchString(id) {
				names[id] = true
			}
		}
	}
	type pending struct {
		id     string
		record map[string]any
	}
	var templates []pending
	for i, collection := range def.Templates {
		records, ok := collections[string(collection)]
		if !ok {
			p.addf("schema.templates[%d]: unknown collection %q", i, collection)
			continue
		}
		for _, id := range sortedKeys(records) {
			var record map[string]any
			if err := json.Unmarshal(records[id], &record); err != nil {
				p.addf("%s[%q]: not a record: %v", collection, id, err)
				continue
			}
			templates = append(templates, pending{id: id, record: record})
			for _, field := range s.fields[1:] {
				collectNames(names, field, def.Fields[field.Name], record)
			}
		}
	}
	for _, name := range slices.Sorted(maps.Keys(names)) {
		s.nameIDs[name] = ID(len(s.names))
		s.names = append(s.names, name)
	}
	for _, t := range templates {
		if _, dup := s.templateID[t.id]; dup {
			p.addf("schema.templates: %q is a template in two collections", t.id)
			continue
		}
		s.templateID[t.id] = TemplateID(len(s.templates))
		s.templates = append(s.templates, t.id)
		s.plans = append(s.plans, s.plan(p, t.id, def, t.record))
	}
	return p.errs
}

// bundleCollections splits the bundle's JSON into its top-level members that are maps of records.
func bundleCollections(bundle Bundle) (map[string]map[string]json.RawMessage, error) {
	encoded, err := json.Marshal(bundle)
	if err != nil {
		return nil, err
	}
	var top map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &top); err != nil {
		return nil, err
	}
	out := map[string]map[string]json.RawMessage{}
	for key, raw := range top {
		var records map[string]json.RawMessage
		if json.Unmarshal(raw, &records) == nil {
			out[key] = records
		}
	}
	return out, nil
}

// lookup follows a dotted path through decoded JSON.
func lookup(record map[string]any, path string) (any, bool) {
	var current any = record
	for part := range strings.SplitSeq(path, ".") {
		object, ok := current.(map[string]any)
		if !ok {
			return nil, false
		}
		if current, ok = object[part]; !ok || current == nil {
			return nil, false
		}
	}
	return current, true
}

// collectNames adds the names an ID field or counter map of the record takes, so they are interned.
func collectNames(names map[string]bool, field Field, def FieldDef, record map[string]any) {
	if def.From == "" {
		return
	}
	value, ok := lookup(record, def.From)
	if !ok {
		return
	}
	switch field.Kind {
	case KindID:
		if name, ok := value.(string); ok {
			names[name] = true
		}
	case KindCounter:
		entries, _ := value.([]any)
		for _, entry := range entries {
			if object, ok := entry.(map[string]any); ok {
				if name, ok := object[def.Key].(string); ok {
					names[name] = true
				}
			}
		}
	case KindNumber, KindInteger, KindFlag, KindString:
	}
}

// plan reads each field's spawn value from the template's record.
func (s *Schema) plan(p *problems, id string, def SchemaDef, record map[string]any) SpawnPlan {
	var plan SpawnPlan
	for index, field := range s.fields {
		if index == 0 || def.Fields[field.Name].From == "" {
			continue
		}
		fd := def.Fields[field.Name]
		raw, ok := lookup(record, fd.From)
		if !ok {
			continue
		}
		path := fmt.Sprintf("%s.%s", id, fd.From)
		value := Value{Field: FieldID(index)}
		var bad bool
		switch field.Kind {
		case KindNumber:
			number, isNumber := raw.(float64)
			value.Number, bad = math.Min(math.Max(number, field.Min), field.Max), !isNumber
		case KindInteger:
			number, isNumber := raw.(float64)
			bad = !isNumber || number != math.Trunc(number)
			value.Int = int64(math.Min(math.Max(number, field.Min), field.Max))
		case KindFlag:
			value.Flag, ok = raw.(bool)
			bad = !ok
		case KindString:
			value.String, ok = raw.(string)
			bad = !ok
		case KindID:
			name, _ := raw.(string)
			value.ID = s.nameIDs[name]
			bad = value.ID == 0
		case KindCounter:
			value.Counts, bad = s.counts(raw, fd)
		}
		if bad {
			p.addf("%s: %v is not a value of %s, a field of kind %s", path, raw, field.Name, field.Kind)
			continue
		}
		if field.Kind == KindCounter && len(value.Counts) == 0 {
			continue
		}
		plan.Values = append(plan.Values, value)
	}
	return plan
}

// counts sums a list of entries into a counter map, sorted by key with no zero counts.
func (s *Schema) counts(raw any, def FieldDef) ([]Count, bool) {
	entries, ok := raw.([]any)
	if !ok {
		return nil, true
	}
	totals := map[ID]int{}
	for _, entry := range entries {
		object, ok := entry.(map[string]any)
		if !ok {
			return nil, true
		}
		name, _ := object[def.Key].(string)
		count, isNumber := object[def.Count].(float64)
		if s.nameIDs[name] == 0 || !isNumber || count != math.Trunc(count) {
			return nil, true
		}
		totals[s.nameIDs[name]] += int(count)
	}
	var counts []Count
	for _, key := range slices.Sorted(maps.Keys(totals)) {
		if totals[key] != 0 {
			counts = append(counts, Count{Key: key, Count: totals[key]})
		}
	}
	return counts, false
}

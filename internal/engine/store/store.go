package store

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"math"
	"math/bits"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// ErrNoEntity is returned by the setters when no live entity has the UID.
var ErrNoEntity = errors.New("store: no such entity")

// row is an entity's index into every column.
type row = int32

// bitset marks rows.
type bitset []uint64

func (b bitset) has(r row) bool { return int(r)/64 < len(b) && b[r/64]&(1<<(uint(r)%64)) != 0 }

func (b *bitset) set(r row) {
	for int(r)/64 >= len(*b) {
		*b = append(*b, 0)
	}
	(*b)[r/64] |= 1 << (uint(r) % 64)
}

func (b bitset) clear(r row) {
	if int(r)/64 < len(b) {
		b[r/64] &^= 1 << (uint(r) % 64)
	}
}

// column holds one declared field for every row. Only the slice its kind uses grows.
type column struct {
	field   registry.Field
	present bitset
	numbers []float64
	ints    []int64
	ids     []registry.ID
	strings []string
	counts  [][]registry.Count
}

// tagColumn holds one declared tag: which rows carry it, and the tick each ends (0 for no end).
type tagColumn struct {
	present bitset
	until   []int64
}

// relation holds one declared relation: each row's target, and each target's sources in UID order.
type relation struct {
	targets []kernel.UID
	sources map[kernel.UID][]kernel.UID
}

// Store is the entities and their declared state. It belongs to the world's one writer.
type Store struct {
	world  *kernel.World
	schema *registry.Schema
	// rows maps a UID to its row plus one; 0 means not alive.
	rows      []row
	uids      []kernel.UID
	templates []registry.TemplateID
	free      []row
	columns   []column
	tags      []tagColumn
	relations []relation
	// events is what happened since the last Drain, in order.
	events []Event
}

// EventKind is what happened to an entity.
type EventKind uint8

// The kinds of event the store emits.
const (
	Spawned EventKind = iota + 1
	Despawned
	TagExpired
	// Changed is emitted for a watched field whose value a setter changed, added or removed.
	Changed
)

// String is the kind's name, as content would write it.
func (k EventKind) String() string {
	switch k {
	case Spawned:
		return "spawned"
	case Despawned:
		return "despawned"
	case TagExpired:
		return "tag_expired"
	case Changed:
		return "changed"
	}
	return "unknown"
}

// Event is something that happened to an entity. Field is set for changed, Tag for tag_expired.
type Event struct {
	Kind  EventKind
	ID    kernel.UID
	Field registry.FieldID
	Tag   registry.TagID
}

// Drain returns the events since the last Drain, in the order they happened, and forgets them.
func (s *Store) Drain() []Event {
	events := s.events
	s.events = nil
	return events
}

func (s *Store) emit(e Event) { s.events = append(s.events, e) }

// New returns an empty store laid out by the schema, which takes new UIDs from world.
func New(world *kernel.World, schema *registry.Schema) *Store {
	s := &Store{
		world: world, schema: schema,
		columns:   make([]column, schema.Fields()),
		tags:      make([]tagColumn, schema.Tags()),
		relations: make([]relation, schema.Relations()),
	}
	for i := range s.columns {
		s.columns[i].field = schema.Field(registry.FieldID(i))
	}
	for i := range s.relations {
		s.relations[i].sources = map[kernel.UID][]kernel.UID{}
	}
	return s
}

// Schema is the declared state the store is laid out by.
func (s *Store) Schema() *registry.Schema { return s.schema }

// Spawn makes an entity of the template, with a new UID and the template's spawn values. The zero
// template makes an entity with no fields.
func (s *Store) Spawn(t registry.TemplateID) (kernel.UID, error) {
	if t != 0 && s.schema.TemplateName(t) == "" {
		return 0, fmt.Errorf("store: spawn: no template %d", t)
	}
	id := s.world.NewUID()
	r := s.insert(id, t)
	for _, value := range s.schema.Plan(t).Values {
		s.put(r, value)
	}
	s.emit(Event{Kind: Spawned, ID: id})
	return id, nil
}

// insert gives the UID a row, reusing a free one first.
func (s *Store) insert(id kernel.UID, t registry.TemplateID) row {
	var r row
	if n := len(s.free); n > 0 {
		r, s.free = s.free[n-1], s.free[:n-1]
		s.uids[r], s.templates[r] = id, t
	} else {
		r = row(len(s.uids))
		s.uids, s.templates = append(s.uids, id), append(s.templates, t)
	}
	for uint64(id) >= uint64(len(s.rows)) {
		s.rows = append(s.rows, make([]row, max(len(s.rows), 64))...)
	}
	s.rows[id] = r + 1
	return r
}

// Despawn removes the entity, its values and its relations both ways. A dead UID does nothing.
func (s *Store) Despawn(id kernel.UID) {
	r, ok := s.row(id)
	if !ok {
		return
	}
	for rel := range s.relations[1:] {
		relID := registry.RelationID(rel + 1)
		s.Unrelate(id, relID)
		for _, source := range slices.Clone(s.relations[relID].sources[id]) {
			s.Unrelate(source, relID)
		}
	}
	for i := range s.columns {
		s.columns[i].present.clear(r)
	}
	for i := range s.tags {
		s.tags[i].present.clear(r)
	}
	s.rows[id] = 0
	s.uids[r], s.templates[r] = 0, 0
	s.free = append(s.free, r)
	s.emit(Event{Kind: Despawned, ID: id})
}

func (s *Store) row(id kernel.UID) (row, bool) {
	if uint64(id) >= uint64(len(s.rows)) || s.rows[id] == 0 {
		return 0, false
	}
	return s.rows[id] - 1, true
}

// Alive reports whether an entity has the UID.
func (s *Store) Alive(id kernel.UID) bool {
	_, ok := s.row(id)
	return ok
}

// Template is the template the entity spawned from; 0 when it has none or is not alive.
func (s *Store) Template(id kernel.UID) registry.TemplateID {
	r, ok := s.row(id)
	if !ok {
		return 0
	}
	return s.templates[r]
}

// cell finds the entity's row and the field's column when the entity has the field.
func (s *Store) cell(id kernel.UID, f registry.FieldID) (*column, row, bool) {
	r, ok := s.row(id)
	if !ok || int(f) >= len(s.columns) || f == 0 || !s.columns[f].present.has(r) {
		return nil, 0, false
	}
	return &s.columns[f], r, true
}

// HasField reports whether the entity has a value for the field.
func (s *Store) HasField(id kernel.UID, f registry.FieldID) bool {
	_, _, ok := s.cell(id, f)
	return ok
}

// Number reads a number field.
func (s *Store) Number(id kernel.UID, f registry.FieldID) (float64, bool) {
	c, r, ok := s.cell(id, f)
	if !ok || c.field.Kind != registry.KindNumber {
		return 0, false
	}
	return c.numbers[r], true
}

// Int reads an integer field.
func (s *Store) Int(id kernel.UID, f registry.FieldID) (int64, bool) {
	c, r, ok := s.cell(id, f)
	if !ok || c.field.Kind != registry.KindInteger {
		return 0, false
	}
	return c.ints[r], true
}

// Flag reads a flag field; absent reads as false.
func (s *Store) Flag(id kernel.UID, f registry.FieldID) bool {
	c, r, ok := s.cell(id, f)
	return ok && c.field.Kind == registry.KindFlag && c.ints[r] != 0
}

// ID reads an ID field.
func (s *Store) ID(id kernel.UID, f registry.FieldID) (registry.ID, bool) {
	c, r, ok := s.cell(id, f)
	if !ok || c.field.Kind != registry.KindID {
		return 0, false
	}
	return c.ids[r], true
}

// String reads a string field.
func (s *Store) String(id kernel.UID, f registry.FieldID) (string, bool) {
	c, r, ok := s.cell(id, f)
	if !ok || c.field.Kind != registry.KindString {
		return "", false
	}
	return c.strings[r], true
}

// Count reads one key of a counter map; an absent key counts 0.
func (s *Store) Count(id kernel.UID, f registry.FieldID, key registry.ID) int {
	c, r, ok := s.cell(id, f)
	if !ok || c.field.Kind != registry.KindCounter {
		return 0
	}
	if i, found := slices.BinarySearchFunc(c.counts[r], key, compareKey); found {
		return c.counts[r][i].Count
	}
	return 0
}

// Counts reads a whole counter map, sorted by key. The slice is the store's: don't change it.
func (s *Store) Counts(id kernel.UID, f registry.FieldID) []registry.Count {
	c, r, ok := s.cell(id, f)
	if !ok || c.field.Kind != registry.KindCounter {
		return nil
	}
	return c.counts[r]
}

func compareKey(c registry.Count, key registry.ID) int { return cmp.Compare(c.Key, key) }

// writable finds the entity's row and the field's column, checking the field is of the kind.
func (s *Store) writable(id kernel.UID, f registry.FieldID, kind registry.FieldKind) (*column, row, error) {
	r, ok := s.row(id)
	if !ok {
		return nil, 0, fmt.Errorf("%w: %d", ErrNoEntity, id)
	}
	if f == 0 || int(f) >= len(s.columns) {
		return nil, 0, fmt.Errorf("store: no field %d", f)
	}
	c := &s.columns[f]
	if c.field.Kind != kind {
		return nil, 0, fmt.Errorf("store: field %q is a %s, not a %s", c.field.Name, c.field.Kind, kind)
	}
	return c, r, nil
}

// SetNumber sets a number field, clamped to its declared bounds.
func (s *Store) SetNumber(id kernel.UID, f registry.FieldID, v float64) error {
	c, r, err := s.writable(id, f, registry.KindNumber)
	if err != nil {
		return err
	}
	s.write(r, registry.Value{Field: f, Number: math.Min(math.Max(v, c.field.Min), c.field.Max)})
	return nil
}

// SetInt sets an integer field, clamped to its declared bounds.
func (s *Store) SetInt(id kernel.UID, f registry.FieldID, v int64) error {
	c, r, err := s.writable(id, f, registry.KindInteger)
	if err != nil {
		return err
	}
	clamped := math.Min(math.Max(float64(v), c.field.Min), c.field.Max)
	if clamped != float64(v) {
		v = int64(clamped)
	}
	s.write(r, registry.Value{Field: f, Int: v})
	return nil
}

// SetFlag sets a flag field.
func (s *Store) SetFlag(id kernel.UID, f registry.FieldID, v bool) error {
	_, r, err := s.writable(id, f, registry.KindFlag)
	if err != nil {
		return err
	}
	s.write(r, registry.Value{Field: f, Flag: v})
	return nil
}

// SetID sets an ID field.
func (s *Store) SetID(id kernel.UID, f registry.FieldID, v registry.ID) error {
	_, r, err := s.writable(id, f, registry.KindID)
	if err != nil {
		return err
	}
	if v == 0 || s.schema.Name(v) == "" {
		return fmt.Errorf("store: no interned name %d", v)
	}
	s.write(r, registry.Value{Field: f, ID: v})
	return nil
}

// SetString sets a string field.
func (s *Store) SetString(id kernel.UID, f registry.FieldID, v string) error {
	_, r, err := s.writable(id, f, registry.KindString)
	if err != nil {
		return err
	}
	s.write(r, registry.Value{Field: f, String: v})
	return nil
}

// AddCount adds delta to one key of a counter map. A count that reaches 0 is removed, and a map
// left empty is absent.
func (s *Store) AddCount(id kernel.UID, f registry.FieldID, key registry.ID, delta int) error {
	c, r, err := s.writable(id, f, registry.KindCounter)
	if err != nil {
		return err
	}
	if key == 0 || s.schema.Name(key) == "" {
		return fmt.Errorf("store: no interned name %d", key)
	}
	var counts []registry.Count
	if c.present.has(r) {
		counts = slices.Clone(c.counts[r])
	}
	i, found := slices.BinarySearchFunc(counts, key, compareKey)
	switch {
	case found && counts[i].Count+delta == 0:
		counts = slices.Delete(counts, i, i+1)
	case found:
		counts[i].Count += delta
	case delta != 0:
		counts = slices.Insert(counts, i, registry.Count{Key: key, Count: delta})
	}
	if len(counts) == 0 {
		s.remove(r, f)
		return nil
	}
	s.write(r, registry.Value{Field: f, Counts: counts})
	return nil
}

// Clear removes the entity's value for the field. A dead entity or absent value does nothing.
func (s *Store) Clear(id kernel.UID, f registry.FieldID) {
	if _, r, ok := s.cell(id, f); ok {
		s.remove(r, f)
	}
}

// remove takes a present value off the row, emitting changed for a watched field.
func (s *Store) remove(r row, f registry.FieldID) {
	c := &s.columns[f]
	if !c.present.has(r) {
		return
	}
	c.present.clear(r)
	if c.field.Watched {
		s.emit(Event{Kind: Changed, ID: s.uids[r], Field: f})
	}
}

// write stores a value a setter was given, emitting changed for a watched field whose value differs.
func (s *Store) write(r row, v registry.Value) {
	c := &s.columns[v.Field]
	changed := c.field.Watched && (!c.present.has(r) || !same(c, r, v))
	s.put(r, v)
	if changed {
		s.emit(Event{Kind: Changed, ID: s.uids[r], Field: v.Field})
	}
}

// same reports whether the row's present value equals v.
func same(c *column, r row, v registry.Value) bool {
	switch c.field.Kind {
	case registry.KindNumber:
		return c.numbers[r] == v.Number
	case registry.KindInteger:
		return c.ints[r] == v.Int
	case registry.KindFlag:
		return (c.ints[r] != 0) == v.Flag
	case registry.KindID:
		return c.ids[r] == v.ID
	case registry.KindString:
		return c.strings[r] == v.String
	case registry.KindCounter:
		return slices.Equal(c.counts[r], v.Counts)
	}
	return false
}

// put stores a value in its column at the row, growing the column as needed.
func (s *Store) put(r row, v registry.Value) {
	c := &s.columns[v.Field]
	c.present.set(r)
	switch c.field.Kind {
	case registry.KindNumber:
		c.numbers = grow(c.numbers, r)
		c.numbers[r] = v.Number
	case registry.KindInteger:
		c.ints = grow(c.ints, r)
		c.ints[r] = v.Int
	case registry.KindFlag:
		c.ints = grow(c.ints, r)
		c.ints[r] = 0
		if v.Flag {
			c.ints[r] = 1
		}
	case registry.KindID:
		c.ids = grow(c.ids, r)
		c.ids[r] = v.ID
	case registry.KindString:
		c.strings = grow(c.strings, r)
		c.strings[r] = v.String
	case registry.KindCounter:
		c.counts = grow(c.counts, r)
		c.counts[r] = v.Counts
	}
}

func grow[T any](values []T, r row) []T {
	if int(r) < len(values) {
		return values
	}
	return append(values, make([]T, int(r)+1-len(values))...)
}

// Has reports whether the entity carries the tag.
func (s *Store) Has(id kernel.UID, t registry.TagID) bool {
	r, ok := s.row(id)
	return ok && t != 0 && int(t) < len(s.tags) && s.tags[t].present.has(r)
}

// Tag puts the tag on the entity until a tick, or with no end when until is 0. A dead entity or an
// undeclared tag does nothing.
func (s *Store) Tag(id kernel.UID, t registry.TagID, until int64) {
	r, ok := s.row(id)
	if !ok || t == 0 || int(t) >= len(s.tags) {
		return
	}
	column := &s.tags[t]
	column.present.set(r)
	column.until = grow(column.until, r)
	column.until[r] = until
}

// Untag takes the tag off the entity.
func (s *Store) Untag(id kernel.UID, t registry.TagID) {
	if r, ok := s.row(id); ok && t != 0 && int(t) < len(s.tags) {
		s.tags[t].present.clear(r)
	}
}

// Expired is a tag Expire took off an entity.
type Expired struct {
	ID  kernel.UID
	Tag registry.TagID
}

// Expire takes off every tag whose end is at or before now, and returns them by UID, then tag,
// emitting tag_expired for each in that order.
func (s *Store) Expire(now int64) []Expired {
	var out []Expired
	for t := range s.tags {
		column := &s.tags[t]
		for r := range rowsOf(column.present) {
			if until := column.until[r]; until != 0 && until <= now {
				column.present.clear(r)
				out = append(out, Expired{ID: s.uids[r], Tag: registry.TagID(t)})
			}
		}
	}
	slices.SortFunc(out, func(a, b Expired) int { return cmp.Or(cmp.Compare(a.ID, b.ID), cmp.Compare(a.Tag, b.Tag)) })
	for _, e := range out {
		s.emit(Event{Kind: TagExpired, ID: e.ID, Tag: e.Tag})
	}
	return out
}

// rowsOf yields the rows a bitset marks, in row order.
func rowsOf(b bitset) iter.Seq[row] {
	return func(yield func(row) bool) {
		for word, bitsLeft := range b {
			for bitsLeft != 0 {
				bit := bits.TrailingZeros64(bitsLeft)
				bitsLeft &^= 1 << bit
				if !yield(row(word*64 + bit)) {
					return
				}
			}
		}
	}
}

// Target is where the entity's relation points.
func (s *Store) Target(id kernel.UID, rel registry.RelationID) (kernel.UID, bool) {
	r, ok := s.row(id)
	if !ok || rel == 0 || int(rel) >= len(s.relations) {
		return 0, false
	}
	targets := s.relations[rel].targets
	if int(r) >= len(targets) || targets[r] == 0 {
		return 0, false
	}
	return targets[r], true
}

// Sources lists the entities whose relation points at target, in UID order. The slice is the
// store's: don't change it.
func (s *Store) Sources(target kernel.UID, rel registry.RelationID) []kernel.UID {
	if rel == 0 || int(rel) >= len(s.relations) {
		return nil
	}
	return s.relations[rel].sources[target]
}

// Relate points the entity's relation at target, replacing any target it had.
func (s *Store) Relate(id kernel.UID, rel registry.RelationID, target kernel.UID) error {
	r, ok := s.row(id)
	if !ok {
		return fmt.Errorf("%w: %d", ErrNoEntity, id)
	}
	if !s.Alive(target) {
		return fmt.Errorf("%w: relation target %d", ErrNoEntity, target)
	}
	if rel == 0 || int(rel) >= len(s.relations) {
		return fmt.Errorf("store: no relation %d", rel)
	}
	s.Unrelate(id, rel)
	relation := &s.relations[rel]
	relation.targets = grow(relation.targets, r)
	relation.targets[r] = target
	sources := relation.sources[target]
	i, _ := slices.BinarySearch(sources, id)
	relation.sources[target] = slices.Insert(sources, i, id)
	return nil
}

// Unrelate removes the entity's relation, if it has one.
func (s *Store) Unrelate(id kernel.UID, rel registry.RelationID) {
	target, ok := s.Target(id, rel)
	if !ok {
		return
	}
	r, _ := s.row(id)
	relation := &s.relations[rel]
	relation.targets[r] = 0
	sources := relation.sources[target]
	if i, found := slices.BinarySearch(sources, id); found {
		sources = slices.Delete(sources, i, i+1)
	}
	if len(sources) == 0 {
		delete(relation.sources, target)
	} else {
		relation.sources[target] = sources
	}
}

// Query selects the entities that have every listed field and tag, and the template when it isn't 0.
type Query struct {
	Fields   []registry.FieldID
	Tags     []registry.TagID
	Template registry.TemplateID
}

// Query yields the matching entities in UID order.
func (s *Store) Query(q Query) iter.Seq[kernel.UID] {
	var matched []kernel.UID
	for r, id := range s.uids {
		if id != 0 && s.matches(row(r), q) {
			matched = append(matched, id)
		}
	}
	slices.Sort(matched)
	return slices.Values(matched)
}

func (s *Store) matches(r row, q Query) bool {
	if q.Template != 0 && s.templates[r] != q.Template {
		return false
	}
	for _, f := range q.Fields {
		if f == 0 || int(f) >= len(s.columns) || !s.columns[f].present.has(r) {
			return false
		}
	}
	for _, t := range q.Tags {
		if t == 0 || int(t) >= len(s.tags) || !s.tags[t].present.has(r) {
			return false
		}
	}
	return true
}

package observe

import (
	"fmt"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// Value is one perceivable field's value. Only the member the field's kind uses is set: Number for
// a number, Int for an integer or a flag (0 or 1), Text for an ID or a string.
type Value struct {
	Field  string
	Kind   registry.FieldKind
	Number float64
	Int    int64
	Text   string
}

// Sighting is another entity the agent sees.
type Sighting struct {
	UID    kernel.UID
	At     kernel.Cell
	Fields []Value
}

// CellSeen is a cell the agent sees and what it is made of.
type CellSeen struct {
	At      kernel.Cell
	Terrain kernel.ContentID
	Solid   bool
}

// Percept is what an agent perceives now, as plain data.
type Percept struct {
	Agent kernel.UID
	Tick  timeline.Tick
	// Sight is the profile Cells and Visible are within, the zero profile for an agent that stands
	// nowhere.
	Sight space.SightProfile
	// Self is the agent's own perceivable fields, in schema order.
	Self []Value
	// Visible is the other placed entities in sight, in UID order.
	Visible []Sighting
	// Cells is the visible cells, in cell order. It is empty for an agent that stands nowhere.
	Cells []CellSeen
	// Facts is the agent's beliefs, in key order.
	Facts []kernel.Fact
}

// Prepare loads the chunks Percept reads for the agent and works out what it caches, so that
// Percept then changes nothing and may run on any goroutine. Call it on the world's goroutine,
// for every agent of a batch, before the batch's percepts are taken.
func (o *Observe) Prepare(agent kernel.UID) error {
	m := o.src.Space()
	from, placed := m.Position(agent)
	if !placed || !m.HasCells() {
		return nil
	}
	sight, err := m.Sight(o.src.Sight())
	if err != nil {
		return fmt.Errorf("observe: %w", err)
	}
	corner := func(offset, depth int) space.ChunkKey {
		hex := kernel.Hex{Q: from.Hex.Q + offset, R: from.Hex.R + offset}
		return space.KeyOf(kernel.Cell{Hex: hex, Depth: from.Depth + depth})
	}
	low, high := corner(-sight.Radius, -sight.Depth), corner(sight.Radius, sight.Depth)
	var keys []space.ChunkKey
	for depth := low.Depth; depth <= high.Depth; depth++ {
		for r := low.R; r <= high.R; r++ {
			for q := low.Q; q <= high.Q; q++ {
				keys = append(keys, space.ChunkKey{Q: q, R: r, Depth: depth})
			}
		}
	}
	if err := m.Prepare(keys); err != nil {
		return fmt.Errorf("observe: %w", err)
	}
	if _, err := m.Visible(from, o.src.Sight()); err != nil {
		return fmt.Errorf("observe: %w", err)
	}
	return nil
}

// Percept is what the agent perceives now. Once [Observe.Prepare] has run for the agent it reads
// the world and changes nothing.
func (o *Observe) Percept(agent kernel.UID) (Percept, error) {
	m := o.src.Space()
	p := Percept{Agent: agent, Tick: timeline.Tick(o.src.Now()), Self: o.fields(agent), Facts: o.Facts(agent)}
	from, placed := m.Position(agent)
	if !placed || !m.HasCells() {
		return p, nil
	}
	sight, err := m.Sight(o.src.Sight())
	if err != nil {
		return Percept{}, fmt.Errorf("observe: %w", err)
	}
	p.Sight = sight
	for uid := range m.Within(from, sight.Radius, sight.Depth) {
		if uid == agent {
			continue
		}
		at, _ := m.Position(uid)
		visible, err := m.Sees(from, at, o.src.Sight())
		if err != nil {
			return Percept{}, fmt.Errorf("observe: %w", err)
		}
		if visible {
			p.Visible = append(p.Visible, Sighting{UID: uid, At: at, Fields: o.fields(uid)})
		}
	}
	cells, err := m.Visible(from, o.src.Sight())
	if err != nil {
		return Percept{}, fmt.Errorf("observe: %w", err)
	}
	for _, cell := range cells {
		terrain, err := m.TerrainAt(cell)
		if err != nil {
			return Percept{}, fmt.Errorf("observe: %w", err)
		}
		p.Cells = append(p.Cells, CellSeen{At: cell, Terrain: terrain.ID, Solid: terrain.Solid})
	}
	return p, nil
}

// fields lists the entity's perceivable fields it has a value for, in schema order.
func (o *Observe) fields(uid kernel.UID) []Value {
	st := o.src.Store()
	schema := st.Schema()
	var out []Value
	for id := 1; id < schema.Fields(); id++ {
		field := schema.Field(registry.FieldID(id))
		if !field.Perceivable || !st.HasField(uid, registry.FieldID(id)) {
			continue
		}
		value := Value{Field: field.Name, Kind: field.Kind}
		fid := registry.FieldID(id)
		switch field.Kind {
		case registry.KindNumber:
			value.Number, _ = st.Number(uid, fid)
		case registry.KindInteger:
			value.Int, _ = st.Int(uid, fid)
		case registry.KindFlag:
			if st.Flag(uid, fid) {
				value.Int = 1
			}
		case registry.KindID:
			name, _ := st.ID(uid, fid)
			value.Text = schema.Name(name)
		case registry.KindString:
			value.Text, _ = st.String(uid, fid)
		case registry.KindCounter:
			continue
		}
		out = append(out, value)
	}
	return slices.Clip(out)
}

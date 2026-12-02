package observe

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

// Source is what Observe reads from the world it observes.
type Source interface {
	Now() int64
	Space() *space.Space
	Store() *store.Store
	// Cap is how many facts a knower keeps unless it is exempt.
	Cap() int
	// Sight is the sight profile percepts are taken by.
	Sight() registry.SightID
	// NeverForgets is the tag that exempts a knower from the cap, or 0 for none.
	NeverForgets() registry.TagID
}

// Observe holds every knower's facts and memory of cells.
type Observe struct {
	src    Source
	facts  map[kernel.UID][]kernel.Fact
	memory map[kernel.UID][]seenChunk
}

type seenChunk struct {
	key  space.ChunkKey
	bits []uint64
}

// New returns an Observe that reads the world through src.
func New(src Source) *Observe {
	return &Observe{src: src, facts: map[kernel.UID][]kernel.Fact{}, memory: map[kernel.UID][]seenChunk{}}
}

// Learned says what a call to [Observe.Learn] did.
type Learned struct {
	// Kept is false when the cap pushed the fact out at once.
	Kept bool
	// Changed is false when the knower already held the fact with the same value and confidence.
	Changed bool
	// Exempt is true when the knower carries the never-forgets tag.
	Exempt bool
}

func compareKey(a, b kernel.Fact) int {
	return cmp.Or(
		cmp.Compare(a.Subject, b.Subject),
		compareCell(a.Cell, b.Cell),
		cmp.Compare(a.Claim, b.Claim),
		cmp.Compare(a.Origin, b.Origin),
	)
}

func compareCell(a, b *kernel.Cell) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	default:
		return space.CompareCells(*a, *b)
	}
}

// Learn records f for the knower and stamps it with the current tick. A fact with the same
// (Subject, Cell, Claim, Origin) is replaced. A knower that is not exempt keeps at most Cap facts:
// past it, the one with the lowest confidence, then the oldest tick, is forgotten, which may be f.
func (o *Observe) Learn(knower kernel.UID, f kernel.Fact) Learned {
	f.Tick = o.src.Now()
	held := o.facts[knower]
	at, found := slices.BinarySearchFunc(held, f, compareKey)
	result := Learned{Kept: true, Changed: true, Exempt: o.exempt(knower)}
	if found {
		result.Changed = held[at].Value != f.Value || held[at].Confidence != f.Confidence
		held[at] = f
	} else {
		held = slices.Insert(held, at, f)
	}
	if !result.Exempt && len(held) > o.src.Cap() {
		weakest := slices.MinFunc(held, func(a, b kernel.Fact) int {
			return cmp.Or(cmp.Compare(a.Confidence, b.Confidence), cmp.Compare(a.Tick, b.Tick), compareKey(a, b))
		})
		drop, _ := slices.BinarySearchFunc(held, weakest, compareKey)
		held = slices.Delete(held, drop, drop+1)
		result.Kept = compareKey(weakest, f) != 0
	}
	o.facts[knower] = held
	return result
}

func (o *Observe) exempt(knower kernel.UID) bool {
	tag := o.src.NeverForgets()
	return tag != 0 && o.src.Store().Has(knower, tag)
}

// Forget drops the knower's fact with the key (subject, claim, origin) and no cell, and reports
// whether it held one.
func (o *Observe) Forget(knower, subject kernel.UID, claim, origin kernel.ContentID) bool {
	held := o.facts[knower]
	at, found := slices.BinarySearchFunc(held, kernel.Fact{Subject: subject, Claim: claim, Origin: origin}, compareKey)
	if found {
		o.facts[knower] = slices.Delete(held, at, at+1)
	}
	return found
}

// Facts returns a copy of every fact the knower holds, in key order.
func (o *Observe) Facts(knower kernel.UID) []kernel.Fact { return slices.Clone(o.facts[knower]) }

// Beliefs returns a copy of the knower's facts of one claim, in key order.
func (o *Observe) Beliefs(knower kernel.UID, claim kernel.ContentID) []kernel.Fact {
	var out []kernel.Fact
	for _, f := range o.facts[knower] {
		if f.Claim == claim {
			out = append(out, f)
		}
	}
	return out
}

// About returns a copy of what the knower holds about the subject, sorted by (Claim, Origin).
func (o *Observe) About(knower, subject kernel.UID) []kernel.Fact {
	var out []kernel.Fact
	for _, f := range o.facts[knower] {
		if f.Subject == subject {
			out = append(out, f)
		}
	}
	return out
}

// Best returns the knower's fact about the subject's claim with the highest confidence, then the
// newest tick, then the smallest origin ID.
func (o *Observe) Best(knower, subject kernel.UID, claim kernel.ContentID) (kernel.Fact, bool) {
	var best kernel.Fact
	found := false
	for _, f := range o.facts[knower] {
		if f.Subject != subject || f.Claim != claim {
			continue
		}
		if !found || cmp.Or(
			cmp.Compare(best.Confidence, f.Confidence),
			cmp.Compare(best.Tick, f.Tick),
			cmp.Compare(f.Origin, best.Origin),
		) < 0 {
			best, found = f, true
		}
	}
	return best, found
}

// Drop forgets everything the knower believes and remembers.
func (o *Observe) Drop(knower kernel.UID) {
	delete(o.facts, knower)
	delete(o.memory, knower)
}

const seenWords = space.ChunkCells / 64

func compareChunk(c seenChunk, key space.ChunkKey) int { return space.CompareKeys(c.key, key) }

// MarkSeen records cells the knower has seen. cells need not be sorted.
func (o *Observe) MarkSeen(knower kernel.UID, cells []kernel.Cell) {
	known := o.memory[knower]
	for _, cell := range cells {
		key := space.KeyOf(cell)
		i, found := slices.BinarySearchFunc(known, key, compareChunk)
		if !found {
			known = slices.Insert(known, i, seenChunk{key: key, bits: make([]uint64, seenWords)})
		}
		slot := space.SlotOf(cell)
		known[i].bits[slot/64] |= 1 << (slot % 64)
	}
	o.memory[knower] = known
}

// HasSeen reports whether the knower has seen the cell.
func (o *Observe) HasSeen(knower kernel.UID, c kernel.Cell) bool {
	known := o.memory[knower]
	i, found := slices.BinarySearchFunc(known, space.KeyOf(c), compareChunk)
	slot := space.SlotOf(c)
	return found && known[i].bits[slot/64]&(1<<(slot%64)) != 0
}

// Seen lists the cells the knower has seen, sorted by depth, then R, then Q.
func (o *Observe) Seen(knower kernel.UID) []kernel.Cell {
	var out []kernel.Cell
	for _, chunk := range o.memory[knower] {
		for word, set := range chunk.bits {
			for bit := range 64 {
				if set&(1<<bit) != 0 {
					out = append(out, chunk.key.Cell(word*64+bit))
				}
			}
		}
	}
	slices.SortFunc(out, space.CompareCells)
	return out
}

// ForgetCellsOutside drops every knower's memory of chunks keep rejects.
func (o *Observe) ForgetCellsOutside(keep func(space.ChunkKey) bool) {
	for _, knower := range slices.Sorted(maps.Keys(o.memory)) {
		o.memory[knower] = slices.DeleteFunc(o.memory[knower], func(c seenChunk) bool { return !keep(c.key) })
	}
}

// CellValue writes a cell as a fact's value: "q,r,depth".
func CellValue(c kernel.Cell) string {
	value := make([]byte, 0, 16)
	value = strconv.AppendInt(value, int64(c.Hex.Q), 10)
	value = strconv.AppendInt(append(value, ','), int64(c.Hex.R), 10)
	value = strconv.AppendInt(append(value, ','), int64(c.Depth), 10)
	return string(value)
}

// ParseCell reads a value [CellValue] wrote.
func ParseCell(value string) (kernel.Cell, error) {
	var c kernel.Cell
	if _, err := fmt.Sscanf(value, "%d,%d,%d", &c.Hex.Q, &c.Hex.R, &c.Depth); err != nil {
		return kernel.Cell{}, fmt.Errorf("observe: cell value %q: %w", value, err)
	}
	return c, nil
}

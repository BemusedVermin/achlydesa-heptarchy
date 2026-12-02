package observe

import (
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// Saved is every knower's facts and memory of cells as plain data, in UID order.
type Saved struct {
	Knowers []SavedKnower `json:"knowers"`
}

// SavedKnower is one knower's facts and memory.
type SavedKnower struct {
	UID   kernel.UID    `json:"uid"`
	Facts []kernel.Fact `json:"facts,omitempty"`
	Seen  []SavedChunk  `json:"seen,omitempty"`
}

// SavedChunk is the cells of one chunk a knower has seen, one bit per slot.
type SavedChunk struct {
	Q     int      `json:"q"`
	R     int      `json:"r"`
	Depth int      `json:"depth"`
	Bits  []uint64 `json:"bits"`
}

// Export returns the state as plain data.
func (o *Observe) Export() Saved {
	holds := map[kernel.UID]bool{}
	for uid, facts := range o.facts {
		holds[uid] = holds[uid] || len(facts) > 0
	}
	for uid, chunks := range o.memory {
		holds[uid] = holds[uid] || len(chunks) > 0
	}
	saved := Saved{Knowers: []SavedKnower{}}
	for _, uid := range slices.Sorted(maps.Keys(holds)) {
		if !holds[uid] {
			continue
		}
		knower := SavedKnower{UID: uid, Facts: slices.Clone(o.facts[uid])}
		for _, chunk := range o.memory[uid] {
			knower.Seen = append(knower.Seen, SavedChunk{
				Q: chunk.key.Q, R: chunk.key.R, Depth: chunk.key.Depth, Bits: slices.Clone(chunk.bits),
			})
		}
		saved.Knowers = append(saved.Knowers, knower)
	}
	return saved
}

// Import replaces the state with saved.
func (o *Observe) Import(saved Saved) error {
	facts := map[kernel.UID][]kernel.Fact{}
	memory := map[kernel.UID][]seenChunk{}
	for _, knower := range saved.Knowers {
		if len(knower.Facts) > 0 {
			facts[knower.UID] = slices.Clone(knower.Facts)
		}
		for _, chunk := range knower.Seen {
			if len(chunk.Bits) != seenWords {
				return fmt.Errorf(
					"observe: knower %d: chunk has %d words, want %d", knower.UID, len(chunk.Bits), seenWords,
				)
			}
			memory[knower.UID] = append(memory[knower.UID], seenChunk{
				key: space.ChunkKey{Q: chunk.Q, R: chunk.R, Depth: chunk.Depth}, bits: slices.Clone(chunk.Bits),
			})
		}
	}
	o.facts, o.memory = facts, memory
	return nil
}

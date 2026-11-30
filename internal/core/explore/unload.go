package explore

import (
	"cmp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// unloadFar drops loaded chunks past the world's chunk budget, farthest from every party member first,
// ties by key. A chunk within the near radius of a member is kept even over budget.
func unloadFar(w *gameworld.World) {
	world := w.Content.World()
	if w.Space() == nil || world.ChunkBudget <= 0 {
		return
	}
	loaded := w.Space().Loaded()
	if len(loaded) <= world.ChunkBudget {
		return
	}
	members := memberChunks(w)
	type far struct {
		key      space.ChunkKey
		distance int
	}
	candidates := make([]far, 0, len(loaded))
	for _, key := range loaded {
		distance := -1
		for _, member := range members {
			if d := space.ChunkDistance(key, member); distance < 0 || d < distance {
				distance = d
			}
		}
		if distance < 0 || distance > world.NearChunks {
			candidates = append(candidates, far{key: key, distance: distance})
		}
	}
	slices.SortFunc(candidates, func(a, b far) int {
		return cmp.Or(cmp.Compare(b.distance, a.distance), space.CompareKeys(a.key, b.key))
	})
	excess := min(len(loaded)-world.ChunkBudget, len(candidates))
	drop := make(map[space.ChunkKey]bool, excess)
	for _, c := range candidates[:excess] {
		drop[c.key] = true
	}
	w.Space().Unload(func(key space.ChunkKey) bool { return !drop[key] })
}

// memberChunks lists the chunk of every party member that stands somewhere.
func memberChunks(w *gameworld.World) []space.ChunkKey {
	var out []space.ChunkKey
	query := ecs.NewFilter1[comp.Pos](w.ECS).Query()
	for query.Next() {
		if _, ok := anatomy.PartyOf(w, query.Entity()); ok {
			out = append(out, space.KeyOf(query.Get().At))
		}
	}
	return out
}

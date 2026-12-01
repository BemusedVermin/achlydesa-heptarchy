package gameworld

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// Generated is the source the world's cells come from, nil before Generate or for content with no
// world.
func (w *World) Generated() *gen.Source { return w.generated }

// Generate builds the world's cells from the content's world at the world's seed and epoch, with the
// pocket laid over them, and the chunk graph over them. It spawns nothing: a new game calls Populate
// next, and loading a save restores the bodies and reapplies the saved edits instead. Content with no
// world builds none.
func (w *World) Generate(pocket gen.Pocket) error {
	if w.Content == nil {
		return errors.New("gameworld: generate: world has no content")
	}
	src, err := gen.NewSource(w.Content, w.RNG.Seed(), w.Epoch, pocket)
	if err != nil {
		return err
	}
	w.generated = src
	if src == nil {
		return nil
	}
	w.BuildSpace(src, space.Prisms{})
	w.space.SetBounds(src.World().Bounds(), src.World().Edge())
	w.setGraph()
	return nil
}

// Populate spawns what the generated world starts with: every place's spawns, then its landmark marks,
// then every body of the generated ground, wherever it stands and whether or not its chunk is loaded.
// The generated spawns come in chunk key then cell order, so UIDs never depend on how chunks came to
// load. It runs once, when a game starts: a dead creature is never replaced.
func (w *World) Populate() error {
	src := w.generated
	if src == nil {
		return nil
	}
	for _, spawn := range src.World().Spawns() {
		if _, err := w.Spawn(spawn.Template, &spawn.Cell); err != nil {
			return fmt.Errorf("gameworld: populate: spawn %q at %v: %w", spawn.Template, spawn.Cell, err)
		}
	}
	for _, landmark := range src.World().Landmarks() {
		mark := w.NewIdentified(landmark.Place)
		if err := w.Place(mark, landmark.Cell); err != nil {
			return fmt.Errorf("gameworld: populate: landmark %q: %w", landmark.Place, err)
		}
		ecs.NewMap[comp.Affordance](
			w.ECS,
		).Add(mark, &comp.Affordance{Tags: slices.Sorted(slices.Values(landmark.Gives))})
	}
	spawns, err := src.AllSpawns(0)
	if err != nil {
		return fmt.Errorf("gameworld: populate: %w", err)
	}
	minds := ecs.NewMap[comp.Mind](w.ECS)
	for _, spawn := range spawns {
		body, err := w.Spawn(spawn.Template, &spawn.Cell)
		if err != nil {
			return fmt.Errorf("gameworld: populate: spawn %q at %v: %w", spawn.Template, spawn.Cell, err)
		}
		if spawn.Planner == "" {
			continue
		}
		if !minds.Has(body) {
			return fmt.Errorf("gameworld: populate: %q at %v has no mind to give planner %q",
				spawn.Template, spawn.Cell, spawn.Planner)
		}
		minds.Get(body).Planner = spawn.Planner
	}
	return nil
}

// Regenerate rebuilds the generated ground at the world's epoch, keeping the pocket around what the
// content's world.keep_around keeps as it was. It forgets what knowers saw outside the pocket and the
// places, and moves the bodies left standing in new ground to open ground. An export calls it.
func (w *World) Regenerate() error {
	src := w.generated
	def := w.Content.World()
	if src == nil || !w.space.HasCells() || def.Geography == "" {
		return nil
	}
	kept, err := w.keepPocket(src)
	if err != nil {
		return err
	}
	next, err := src.Regenerate(w.Content, w.Epoch, kept.Pocket())
	if err != nil {
		return err
	}
	w.generated = next
	w.space.Regenerate(next, next.Covers)
	w.setGraph()
	w.forgetSeen(slices.Concat(next.PocketKeys(), next.World().ChunkKeys()))
	return w.relocate(next, def.PocketReach*space.ChunkSize)
}

// keepPocket finds the pocket around the kept entities. A pocket with no way out gets a tunnel cut
// from their ground to new ground.
func (w *World) keepPocket(src *gen.Source) (*gen.Kept, error) {
	def := w.Content.World()
	move := w.Content.Party().Move
	around := w.keptCells()
	kept, reached, err := gen.KeepAround(w.space, src.World(), around, move, def.PocketChunks, def.PocketExits)
	if err != nil || len(kept.Openings()) > 0 {
		return kept, err
	}
	line, open, err := gen.Tunnel(w.space, kept, src.World().Bounds(), reached)
	if err != nil {
		return nil, err
	}
	for _, cell := range line {
		if err := w.space.Edit(cell, open); err != nil {
			return nil, err
		}
	}
	if kept, _, err = gen.KeepAround(
		w.space,
		src.World(),
		around,
		move,
		def.PocketChunks,
		def.PocketExits,
	); err != nil {
		return nil, err
	}
	if len(kept.Openings()) == 0 {
		return nil, fmt.Errorf("no way out of the pocket around %v", around)
	}
	return kept, nil
}

func (w *World) setGraph() {
	rules, _ := w.Content.Move(w.Content.Party().Move)
	w.space.SetChunkGraph(space.ChunkGraphConfig{
		Source: w.generated,
		Bounds: w.generated.World().Bounds(),
		Edge:   w.generated.World().Edge(),
		Rules:  rules,
		Epoch:  uint64(max(w.Epoch, 0)),
	})
}

// keptCells lists where every placed entity with a target for the keep relation stands, by UID.
func (w *World) keptCells() []api.Cell {
	keep := w.Lib().Keep
	var cells []api.Cell
	for _, uid := range w.space.Placed() {
		e, _ := w.ByUID(uid)
		if !w.Alive(e) {
			continue
		}
		if _, kept := w.Target(e, keep); kept {
			at, _ := w.space.Position(uid)
			cells = append(cells, at)
		}
	}
	return cells
}

// forgetSeen drops every knower's memory of chunks outside kept.
func (w *World) forgetSeen(kept []space.ChunkKey) {
	query := ecs.NewFilter1[comp.Seen](w.ECS).Query()
	for query.Next() {
		seen := query.Get()
		seen.Chunks = slices.DeleteFunc(seen.Chunks, func(chunk comp.SeenChunk) bool {
			return !slices.Contains(kept, space.ChunkKey{Q: chunk.Q, R: chunk.R, Depth: chunk.Depth})
		})
	}
}

// relocate moves every body standing in new ground to the nearest free standable cell outside the
// pocket, bodies in UID order.
func (w *World) relocate(src *gen.Source, reach int) error {
	for _, uid := range slices.Clone(w.space.Placed()) {
		at, _ := w.space.Position(uid)
		e, ok := w.ByUID(uid)
		if !ok || src.Covers(at) {
			continue
		}
		to, err := w.nearestOpen(at, e, src, reach)
		if err != nil {
			return err
		}
		if err := w.space.Place(uid, to); err != nil {
			return err
		}
	}
	return nil
}

// nearestOpen finds the free standable cell nearest from, in rings of growing radius below reach, ties
// by cell order. A cell in the pocket does not count, nor one another actor stands in.
func (w *World) nearestOpen(from api.Cell, self ecs.Entity, src *gen.Source, reach int) (api.Cell, error) {
	actors := ecs.NewMap[comp.Actor](w.ECS)
	taken := func(cell api.Cell) bool {
		return slices.ContainsFunc(w.space.At(cell), func(uid api.UID) bool {
			e, ok := w.ByUID(uid)
			return ok && e != self && actors.Has(e)
		})
	}
	for radius := range reach {
		for _, cell := range w.space.CellsIn(from.Hex, radius, from.Depth-radius, from.Depth+radius) {
			if max(space.Distance(cell.Hex, from.Hex), abs(cell.Depth-from.Depth)) != radius || src.InPocket(cell) {
				continue
			}
			ok, err := w.space.Standable(cell)
			if err != nil {
				return api.Cell{}, err
			}
			if ok && !taken(cell) {
				return cell, nil
			}
		}
	}
	return api.Cell{}, fmt.Errorf("no open ground within %d cells of %v", reach, from)
}

func abs(n int) int { return max(n, -n) }

// UnloadFar drops loaded chunks past the world's chunk budget, farthest from every entity the keep
// relation keeps first, ties by key. A chunk within the near radius of one is kept even over budget.
func (w *World) UnloadFar() {
	def := w.Content.World()
	if !w.space.HasCells() || def.ChunkBudget <= 0 {
		return
	}
	loaded := w.space.Loaded()
	if len(loaded) <= def.ChunkBudget {
		return
	}
	cells := w.keptCells()
	type far struct {
		key      space.ChunkKey
		distance int
	}
	candidates := make([]far, 0, len(loaded))
	for _, key := range loaded {
		distance := -1
		for _, at := range cells {
			if d := space.ChunkDistance(key, space.KeyOf(at)); distance < 0 || d < distance {
				distance = d
			}
		}
		if distance < 0 || distance > def.NearChunks {
			candidates = append(candidates, far{key: key, distance: distance})
		}
	}
	slices.SortFunc(candidates, func(a, b far) int {
		return cmp.Or(cmp.Compare(b.distance, a.distance), space.CompareKeys(a.key, b.key))
	})
	excess := min(len(loaded)-def.ChunkBudget, len(candidates))
	drop := make(map[space.ChunkKey]bool, excess)
	for _, c := range candidates[:excess] {
		drop[c.key] = true
	}
	w.space.Unload(func(key space.ChunkKey) bool { return !drop[key] })
}

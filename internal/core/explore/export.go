package explore

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/worldgen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// pocketPlace names the pocket's footprint among the fixed places.
const pocketPlace api.ContentID = "pocket"

// pocketFixed is the fixed layer with the pocket added: whole chunks as they were before the export, joined
// to the new deep through a few openings.
type pocketFixed struct {
	worldgen.Fixed
	chunks    map[space.ChunkKey]*space.Chunk
	footprint space.Footprint
}

// Chunk implements [space.Source]. A pocket chunk is shared and must only be read.
func (p *pocketFixed) Chunk(key space.ChunkKey) (*space.Chunk, error) {
	if chunk, ok := p.chunks[key]; ok {
		return chunk, nil
	}
	return p.Fixed.Chunk(key)
}

// Covers implements [worldgen.Fixed].
func (p *pocketFixed) Covers(cell api.Cell) bool {
	_, ok := p.chunks[space.KeyOf(cell)]
	return ok || p.Fixed.Covers(cell)
}

// Places implements [worldgen.Fixed]. A place's opening walled in by the pocket is left out: the pocket
// keeps the ground that joined it, and the pocket's own openings join that ground to the new deep.
func (p *pocketFixed) Places() []space.Footprint {
	places := p.Fixed.Places()
	out := make([]space.Footprint, 0, len(places)+1)
	for _, place := range places {
		place.Openings = slices.DeleteFunc(slices.Clone(place.Openings), p.walledIn)
		out = append(out, place)
	}
	return append(out, p.footprint)
}

// walledIn reports whether every neighbour of the cell is the pocket's or a place's.
func (p *pocketFixed) walledIn(cell api.Cell) bool {
	for dir := range api.Dir(api.DirCount) {
		if !p.Covers(space.Prisms{}.Neighbor(cell, dir).Cell) {
			return false
		}
	}
	return true
}

// regenerate rebuilds the deep from the new export count around the party's pocket, forgets what the
// parties saw of it, and moves the bodies standing in it to open ground.
func regenerate(w *gameworld.World, _ api.ExportBegan) {
	if err := regenerateDeep(w); err != nil {
		w.Bus.Fail(fmt.Errorf("explore: export: %w", err))
	}
}

func regenerateDeep(w *gameworld.World) error {
	world := w.Content.World()
	base := stateOf(w).world
	if w.Space() == nil || base == nil || world.Geography == "" {
		return nil
	}
	fixed, pocket, err := openPocket(w, base, memberCells(w), world)
	if err != nil {
		return err
	}
	cells, err := cellSource(w, fixed, base.Bounds())
	if err != nil {
		return err
	}
	st := stateOf(w)
	st.pocket = fixed
	st.generated, _ = cells.(*worldgen.Source)
	w.Space().Regenerate(cells, fixed.Covers)
	setGraph(w, cells, base)
	forgetSeen(w, slices.Concat(pocket, base.ChunkKeys()))
	return relocate(w, fixed)
}

// openPocket builds the pocket and its openings. A pocket with no opening gets a tunnel cut from the
// party's ground to new ground.
func openPocket(
	w *gameworld.World, base *WorldSource, members []api.Cell, world content.WorldDef,
) (*pocketFixed, []space.ChunkKey, error) {
	radius := world.PocketChunks
	fixed, pocket, reached, err := buildPocket(w, base, members, world, radius)
	if err != nil {
		return nil, nil, err
	}
	if len(fixed.footprint.Openings) == 0 {
		if err := cutTunnel(w, fixed, reached, base.Bounds()); err != nil {
			return nil, nil, err
		}
		if fixed, pocket, _, err = buildPocket(w, base, members, world, radius); err != nil {
			return nil, nil, err
		}
		if len(fixed.footprint.Openings) == 0 {
			return nil, nil, fmt.Errorf("no way out of the pocket around %v", members)
		}
	}
	return fixed, pocket, nil
}

// buildPocket snapshots the chunks within radius of the members and finds their openings, returning the
// cells the party can walk to.
func buildPocket(
	w *gameworld.World, base *WorldSource, members []api.Cell, world content.WorldDef, radius int,
) (*pocketFixed, []space.ChunkKey, []api.Cell, error) {
	pocket := pocketKeys(members, radius)
	fixed := &pocketFixed{Fixed: base, chunks: make(map[space.ChunkKey]*space.Chunk, len(pocket))}
	for _, key := range pocket {
		chunk, err := snapshot(w.Space(), key)
		if err != nil {
			return nil, nil, nil, err
		}
		fixed.chunks[key] = chunk
	}
	exits, reached, err := pocketExits(w, fixed, members, base.Bounds(), world.PocketExits)
	if err != nil {
		return nil, nil, nil, err
	}
	fixed.footprint = space.Footprint{Place: pocketPlace, Openings: exits}
	return fixed, pocket, reached, nil
}

// cutTunnel opens the shortest line of cells on one level from the reached region to a cell bordering new
// ground, keeping the floor under every cell it opens.
func cutTunnel(w *gameworld.World, fixed *pocketFixed, reached []api.Cell, bounds space.Bounds) error {
	if len(reached) == 0 {
		return errors.New("no ground to cut a tunnel from")
	}
	topo := space.Prisms{}
	open, err := w.Space().At(reached[0])
	if err != nil {
		return err
	}
	parent := make(map[api.Cell]api.Cell, len(reached))
	for _, at := range reached {
		parent[at] = at
	}
	frontier := slices.Clone(reached)
	for len(frontier) > 0 {
		cell := frontier[0]
		frontier = frontier[1:]
		for dir := range api.Dir(api.DirCount) {
			next := topo.Neighbor(cell, dir).Cell
			if !bounds.Contains(next) {
				continue
			}
			if !fixed.Covers(next) {
				if parent[cell] == cell {
					continue
				}
				return carve(w, parent, cell, open)
			}
			if _, seen := parent[next]; seen {
				continue
			}
			floor, err := w.Space().At(topo.Below(next).Cell)
			if err != nil {
				return err
			}
			if floor.Solid {
				parent[next] = cell
				frontier = append(frontier, next)
			}
		}
	}
	return fmt.Errorf("no tunnel from %v reaches new ground", reached[0])
}

// carve opens every cell on the path from end back to the region.
func carve(w *gameworld.World, parent map[api.Cell]api.Cell, end api.Cell, open space.Terrain) error {
	for cell := end; parent[cell] != cell; cell = parent[cell] {
		if err := w.Space().Edit(cell, open.ID); err != nil {
			return err
		}
	}
	return nil
}

// memberCells lists where every party member stands, by UID.
func memberCells(w *gameworld.World) []api.Cell {
	type member struct {
		uid api.UID
		at  api.Cell
	}
	var found []member
	query := ecs.NewFilter1[comp.Pos](w.ECS).Query()
	for query.Next() {
		if _, ok := anatomy.PartyOf(w, query.Entity()); ok {
			found = append(found, member{uid: w.UIDOf(query.Entity()), at: query.Get().At})
		}
	}
	slices.SortFunc(found, func(a, b member) int { return cmp.Compare(a.uid, b.uid) })
	cells := make([]api.Cell, len(found))
	for i, m := range found {
		cells[i] = m.at
	}
	return cells
}

// pocketKeys lists the chunks within radius chunks of any member, sorted.
func pocketKeys(members []api.Cell, radius int) []space.ChunkKey {
	set := map[space.ChunkKey]bool{}
	for _, at := range members {
		home := space.KeyOf(at)
		for depth := -radius; depth <= radius; depth++ {
			for r := -radius; r <= radius; r++ {
				for q := -radius; q <= radius; q++ {
					key := space.ChunkKey{Q: home.Q + q, R: home.R + r, Depth: home.Depth + depth}
					if space.ChunkDistance(key, home) <= radius {
						set[key] = true
					}
				}
			}
		}
	}
	keys := make([]space.ChunkKey, 0, len(set))
	for key := range set {
		keys = append(keys, key)
	}
	slices.SortFunc(keys, space.CompareKeys)
	return keys
}

// snapshot copies a chunk as the map shows it now, edits included.
func snapshot(m *space.Space, key space.ChunkKey) (*space.Chunk, error) {
	first, err := m.At(key.Cell(0))
	if err != nil {
		return nil, err
	}
	chunk := space.NewChunk(first)
	origin := key.Origin()
	for slot := range space.ChunkCells {
		cell := key.Cell(slot)
		t, err := m.At(cell)
		if err != nil {
			return nil, err
		}
		chunk.Set(cell.Hex.Q-origin.Hex.Q, cell.Hex.R-origin.Hex.R, cell.Depth-origin.Depth, t)
	}
	return chunk, nil
}

// pocketExits walks from the members over the old ground, inside the pocket, and picks up to most of the
// standable cells that border new ground, spread evenly along the sorted list.
func pocketExits(
	w *gameworld.World, fixed *pocketFixed, members []api.Cell, bounds space.Bounds, most int,
) (exits, reached []api.Cell, err error) {
	move := partyMove(w)
	topo := space.Prisms{}
	seen := map[api.Cell]bool{}
	var frontier []api.Cell
	for _, at := range members {
		if !seen[at] {
			seen[at] = true
			frontier = append(frontier, at)
		}
	}
	var edge []api.Cell
	for len(frontier) > 0 {
		cell := frontier[0]
		frontier = frontier[1:]
		borders := false
		for dir := range api.Dir(api.DirCount) {
			if next := topo.Neighbor(cell, dir).Cell; bounds.Contains(next) && !fixed.Covers(next) {
				borders = true
			}
			step, refusal, err := w.Space().Step(cell, dir, move)
			if err != nil {
				return nil, nil, err
			}
			if to := step.To.Cell; !refusal.Refused() && fixed.Covers(to) && !seen[to] {
				seen[to] = true
				frontier = append(frontier, to)
			}
		}
		if borders {
			edge = append(edge, cell)
		}
	}
	slices.SortFunc(edge, space.CompareCells)
	reached = slices.Collect(maps.Keys(seen))
	slices.SortFunc(reached, space.CompareCells)
	if len(edge) <= most {
		return edge, reached, nil
	}
	exits = make([]api.Cell, most)
	for i := range exits {
		exits[i] = edge[i*len(edge)/most]
	}
	return exits, reached, nil
}

// forgetSeen drops every party's memory of chunks outside kept.
func forgetSeen(w *gameworld.World, kept []space.ChunkKey) {
	query := ecs.NewFilter1[comp.Seen](w.ECS).Query()
	for query.Next() {
		seen := query.Get()
		seen.Chunks = slices.DeleteFunc(seen.Chunks, func(chunk comp.SeenChunk) bool {
			return !slices.Contains(kept, seenKey(chunk))
		})
	}
}

// relocate moves every body standing in new ground to the nearest free standable cell outside the pocket,
// bodies in UID order.
func relocate(w *gameworld.World, fixed *pocketFixed) error {
	type body struct {
		entity ecs.Entity
		uid    api.UID
	}
	var bodies []body
	query := ecs.NewFilter1[comp.Pos](w.ECS).Query()
	for query.Next() {
		if pos := query.Get(); !fixed.Covers(pos.At) {
			bodies = append(bodies, body{entity: query.Entity(), uid: w.UIDOf(query.Entity())})
		}
	}
	slices.SortFunc(bodies, func(a, b body) int { return cmp.Compare(a.uid, b.uid) })
	positions := ecs.NewMap[comp.Pos](w.ECS)
	for _, b := range bodies {
		pos := positions.Get(b.entity)
		to, err := nearestOpen(w, pos.At, b.entity, fixed)
		if err != nil {
			return err
		}
		pos.At = to
	}
	return nil
}

// nearestOpen finds the free standable cell nearest from, in rings of growing radius, ties by cell order.
// A cell in the pocket does not count.
func nearestOpen(w *gameworld.World, from api.Cell, self ecs.Entity, fixed *pocketFixed) (api.Cell, error) {
	reach := 2 * space.ChunkSize
	for radius := range reach {
		for _, cell := range w.Space().CellsIn(from.Hex, radius, from.Depth-radius, from.Depth+radius) {
			if max(space.Distance(cell.Hex, from.Hex), abs(cell.Depth-from.Depth)) != radius {
				continue
			}
			if _, pocketed := fixed.chunks[space.KeyOf(cell)]; pocketed {
				continue
			}
			ok, err := w.Space().Standable(cell)
			if err != nil {
				return api.Cell{}, err
			}
			if _, taken := bodyAt(w, cell, self); ok && !taken {
				return cell, nil
			}
		}
	}
	return api.Cell{}, fmt.Errorf("no open ground within %d cells of %v", reach, from)
}

func abs(n int) int { return max(n, -n) }

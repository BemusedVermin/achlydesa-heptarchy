package space

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"runtime"
	"slices"
	"sync"

	"github.com/fzipp/astar"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// ChunkGraphConfig is the ground a [ChunkGraph] reads: the world's source as it builds chunks, with the bounds and edge a
// world map sets on it, walked by Rules.
type ChunkGraphConfig struct {
	Source      Source
	Bounds      Bounds
	Edge        Terrain
	Rules       MoveProfile
	ExportCount uint64
	// Workers is how many goroutines summarize chunks, or zero for one per CPU. The graph is the same whatever
	// the number.
	Workers int
}

// ChunkOpening is one step a body can take out of a chunk: From lies in the chunk, To in a neighbor.
type ChunkOpening struct {
	From, To kernel.Cell
	// Cost is the cells the step moves, across and up or down.
	Cost int
	// FromArea is the local area of From in its chunk, and ToArea that of To in the neighbor. [Summarize]
	// leaves ToArea at -1; [ChunkGraph.Summary] fills it in from the neighbor's summary.
	FromArea, ToArea int
}

// AreaJoin is a one-way step inside a chunk from one of its local areas to another, such as a drop.
type AreaJoin struct {
	From, To int
	Cost     int
}

// BorderCell is a standable cell near a face of its chunk, which a step into or out of the chunk may use.
type BorderCell struct {
	Cell kernel.Cell
	Area int
}

// OpeningSummary is every opening out of one chunk, ordered by the chunk To lies in ([CompareKeys]),
// then by From and To ([CompareCells]). A local area is the cells of the chunk a body can walk between
// both ways without leaving it.
type OpeningSummary struct {
	Key      ChunkKey
	Openings []ChunkOpening
	// Areas is how many local areas the chunk has, numbered from 0 in the order of their first slot.
	Areas int
	// Joins are ordered by From, then To, and hold the cheapest step of each pair.
	Joins []AreaJoin
	// Border is in [CompareCells] order. Only these cells keep their area, not every slot.
	Border []BorderCell
}

// ChunkLink is an edge of the graph: at least one opening leads from a chunk into To.
type ChunkLink struct {
	To ChunkKey
	// Cost is the shortest walk from the chunk's center through one of the openings to To's center, counted
	// in cells as [CellDistance] counts them.
	Cost int
}

// Route is a way between two chunks: every chunk on it from first to last, and the sum of its links' costs.
type Route struct {
	Chunks []ChunkKey
	Cost   int
	// Entries holds the cell each chunk after the first is entered at: Entries[i] lies in Chunks[i+1].
	Entries []kernel.Cell
}

// Summarize lists the openings out of a chunk and splits its walkable cells into local areas. It is a pure
// function of cfg and key, reading the ground only through its own map, so it may run on any goroutine. A
// chunk with no cell inside the bounds has none.
func Summarize(cfg ChunkGraphConfig, key ChunkKey) (OpeningSummary, error) {
	ground := New(cfg.Source, Prisms{}, Fixed{Moves: map[registry.MoveID]MoveProfile{walking: cfg.Rules}})
	ground.SetBounds(cfg.Bounds, cfg.Edge)
	scan := chunkScan{cfg: cfg, ground: ground, key: key, summary: OpeningSummary{Key: key}}
	if err := scan.flood(); err != nil {
		return OpeningSummary{}, fmt.Errorf("space: chunk graph: chunk %v: %w", key, err)
	}
	return scan.finish(), nil
}

type oneWay struct {
	from int
	to   kernel.Cell
	cost int
}

// chunkScan floods one chunk into local areas, collecting its openings and one-way steps on the way.
type chunkScan struct {
	cfg     ChunkGraphConfig
	ground  *Space
	key     ChunkKey
	table   []int16
	oneWays []oneWay
	summary OpeningSummary
}

func (s *chunkScan) flood() error {
	s.table = make([]int16, ChunkCells)
	for slot := range s.table {
		s.table[slot] = -1
	}
	for slot := range ChunkCells {
		start := s.key.Cell(slot)
		if s.table[slot] >= 0 || !s.cfg.Bounds.Contains(start) {
			continue
		}
		standable, err := s.ground.Standable(start)
		if err != nil {
			return err
		}
		if !standable {
			continue
		}
		area := s.summary.Areas
		s.summary.Areas++
		s.table[slot] = int16(area)
		members := []kernel.Cell{start}
		for head := 0; head < len(members); head++ {
			reached, err := s.visit(members[head], area)
			if err != nil {
				return err
			}
			members = append(members, reached...)
		}
	}
	return nil
}

// visit tries the six steps from a cell of the area. A step out of the chunk is an opening; one that can be
// walked back joins its cell to the area; any other is a one-way step, resolved once every area is known.
func (s *chunkScan) visit(from kernel.Cell, area int) ([]kernel.Cell, error) {
	var reached []kernel.Cell
	for dir := range kernel.Dir(kernel.DirCount) {
		step, refusal, err := s.ground.Step(from, dir, walking)
		if err != nil {
			return nil, err
		}
		if refusal.Refused() {
			continue
		}
		to := step.To.Cell
		cost := CellDistance(from, to)
		if KeyOf(to) != s.key {
			if s.cfg.Bounds.Contains(to) {
				s.summary.Openings = append(s.summary.Openings, ChunkOpening{
					From: from, To: to, Cost: cost, FromArea: area, ToArea: -1,
				})
			}
			continue
		}
		if s.table[SlotOf(to)] >= 0 {
			if int(s.table[SlotOf(to)]) != area {
				s.oneWays = append(s.oneWays, oneWay{from: area, to: to, cost: cost})
			}
			continue
		}
		back := false
		if step.Kind != StepDrop {
			reverse, refusal, err := s.ground.Step(to, (dir+kernel.DirCount/2)%kernel.DirCount, walking)
			if err != nil {
				return nil, err
			}
			back = !refusal.Refused() && reverse.To.Cell == from
		}
		if !back {
			s.oneWays = append(s.oneWays, oneWay{from: area, to: to, cost: cost})
			continue
		}
		s.table[SlotOf(to)] = int16(area)
		reached = append(reached, to)
	}
	return reached, nil
}

func (s *chunkScan) finish() OpeningSummary {
	summary := s.summary
	slices.SortStableFunc(summary.Openings, func(a, b ChunkOpening) int {
		return cmp.Or(
			CompareKeys(KeyOf(a.To), KeyOf(b.To)),
			CompareCells(a.From, b.From),
			CompareCells(a.To, b.To),
		)
	})
	for _, way := range s.oneWays {
		if to := int(s.table[SlotOf(way.to)]); to >= 0 && to != way.from {
			summary.Joins = append(summary.Joins, AreaJoin{From: way.from, To: to, Cost: way.cost})
		}
	}
	slices.SortFunc(summary.Joins, func(a, b AreaJoin) int {
		return cmp.Or(cmp.Compare(a.From, b.From), cmp.Compare(a.To, b.To), cmp.Compare(a.Cost, b.Cost))
	})
	summary.Joins = slices.CompactFunc(summary.Joins, func(a, b AreaJoin) bool {
		return a.From == b.From && a.To == b.To
	})
	reach := max(s.cfg.Rules.MaxStepUp, s.cfg.Rules.MaxStepDown, s.cfg.Rules.MaxDrop)
	for slot, area := range s.table {
		if cell := s.key.Cell(slot); area >= 0 && nearFace(s.key, cell, reach) {
			summary.Border = append(summary.Border, BorderCell{Cell: cell, Area: int(area)})
		}
	}
	slices.SortFunc(summary.Border, func(a, b BorderCell) int { return CompareCells(a.Cell, b.Cell) })
	return summary
}

// areaOf is the local area of a border cell, or -1 when the cell is not one.
func (summary OpeningSummary) areaOf(cell kernel.Cell) int {
	at, found := slices.BinarySearchFunc(summary.Border, cell, func(b BorderCell, c kernel.Cell) int {
		return CompareCells(b.Cell, c)
	})
	if !found {
		return -1
	}
	return summary.Border[at].Area
}

// nearFace reports whether a step from cell could leave its chunk: one hex across from a side, or reach
// cells up or down from the top or bottom.
func nearFace(key ChunkKey, cell kernel.Cell, reach int) bool {
	origin := key.Origin()
	q, r, depth := cell.Hex.Q-origin.Hex.Q, cell.Hex.R-origin.Hex.R, cell.Depth-origin.Depth
	last := ChunkSize - 1
	return q == 0 || q == last || r == 0 || r == last || depth < reach || depth > last-reach
}

type graphKey struct {
	exportCount uint64
	key         ChunkKey
}

// graphEntry is a chunk's summary, and whether the areas its openings lead into have been looked up.
type graphEntry struct {
	summary  OpeningSummary
	resolved bool
}

// ChunkGraph is the world seen as chunks joined by the openings between them, for travel that never loads the
// ground. Each chunk's summary is worked out on first use and kept, keyed by export count and chunk key. Only
// the world's goroutine may call its methods; they spread the summarizing over other goroutines themselves.
type ChunkGraph struct {
	cfg       ChunkGraphConfig
	summaries map[graphKey]*graphEntry
}

// NewChunkGraph returns a graph over cfg with nothing summarized yet.
func NewChunkGraph(cfg ChunkGraphConfig) *ChunkGraph {
	return &ChunkGraph{cfg: cfg, summaries: map[graphKey]*graphEntry{}}
}

// Prepare summarizes every listed chunk not yet summarized. The summaries are computed on several goroutines
// and kept in [CompareKeys] order.
func (g *ChunkGraph) Prepare(keys []ChunkKey) error {
	var missing []ChunkKey
	listed := map[ChunkKey]bool{}
	for _, key := range keys {
		if _, ok := g.summaries[g.keyOf(key)]; !ok && !listed[key] {
			listed[key] = true
			missing = append(missing, key)
		}
	}
	slices.SortFunc(missing, CompareKeys)
	if len(missing) == 0 {
		return nil
	}
	count := g.cfg.Workers
	if count <= 0 {
		count = runtime.GOMAXPROCS(0)
	}
	count = min(count, len(missing))
	results := make([]OpeningSummary, len(missing))
	errs := make([]error, count)
	var wg sync.WaitGroup
	for i := range count {
		from, to := i*len(missing)/count, (i+1)*len(missing)/count
		wg.Go(func() {
			for j, key := range missing[from:to] {
				summary, err := Summarize(g.cfg, key)
				if err != nil {
					errs[i] = err
					return
				}
				results[from+j] = summary
			}
		})
	}
	wg.Wait()
	if err := errors.Join(errs...); err != nil {
		return err
	}
	for i, key := range missing {
		g.summaries[g.keyOf(key)] = &graphEntry{summary: results[i]}
	}
	return nil
}

func (g *ChunkGraph) keyOf(key ChunkKey) graphKey {
	return graphKey{exportCount: g.cfg.ExportCount, key: key}
}

// Summary returns a chunk's openings, each with the area it leads into. On a miss it summarizes the chunk's
// neighbors too, which it needs for those areas and a route through it is likely to ask for next. The
// summary's slices are the graph's own: a caller must not change them.
func (g *ChunkGraph) Summary(key ChunkKey) (OpeningSummary, error) {
	entry, ok := g.summaries[g.keyOf(key)]
	if ok && entry.resolved {
		return entry.summary, nil
	}
	if err := g.Prepare(append(ChunkNeighbors(key), key)); err != nil {
		return OpeningSummary{}, err
	}
	entry = g.summaries[g.keyOf(key)]
	// A step that crosses a side and drops may land in a chunk that shares no face with key.
	into := make([]ChunkKey, len(entry.summary.Openings))
	for i, opening := range entry.summary.Openings {
		into[i] = KeyOf(opening.To)
	}
	if err := g.Prepare(into); err != nil {
		return OpeningSummary{}, err
	}
	for i := range entry.summary.Openings {
		opening := &entry.summary.Openings[i]
		if into, ok := g.summaries[g.keyOf(KeyOf(opening.To))]; ok {
			opening.ToArea = into.summary.areaOf(opening.To)
		}
	}
	entry.resolved = true
	return entry.summary, nil
}

// Neighbors lists the chunks an opening leads into from key, in [CompareKeys] order, whatever local
// area of key each opening leaves from.
func (g *ChunkGraph) Neighbors(key ChunkKey) ([]ChunkLink, error) {
	summary, err := g.Summary(key)
	if err != nil {
		return nil, err
	}
	var links []ChunkLink
	from := center(key)
	for _, opening := range summary.Openings {
		into := KeyOf(opening.To)
		cost := CellDistance(from, opening.From) + opening.Cost + CellDistance(opening.To, center(into))
		if last := len(links) - 1; last >= 0 && links[last].To == into {
			links[last].Cost = min(links[last].Cost, cost)
			continue
		}
		links = append(links, ChunkLink{To: into, Cost: cost})
	}
	return links, nil
}

// center is the cell in the middle of a chunk.
func center(key ChunkKey) kernel.Cell {
	origin := key.Origin()
	half := ChunkSize / 2
	return kernel.Cell{Hex: kernel.Hex{Q: origin.Hex.Q + half, R: origin.Hex.R + half}, Depth: origin.Depth + half}
}

// ChunkCenter is the cell in the middle of a chunk, which a route's costs are counted from. It may be
// solid.
func ChunkCenter(key ChunkKey) kernel.Cell { return center(key) }

// areaNode is a local area of a chunk. Area -1 stands for the whole chunk, the start or end of a route.
type areaNode struct {
	key  ChunkKey
	area int
}

// ChunkArea is a local area of a chunk, or the whole chunk when Area is [AnyArea].
type ChunkArea struct {
	Key  ChunkKey
	Area int
}

// AnyArea stands for every local area of a chunk.
const AnyArea = -1

// AreaOf is the chunk area a route from the cell starts in: the cell's local area when it is a
// border cell of its chunk, which is the only area a step out of the chunk from it may leave by, and
// otherwise any area of its chunk.
func (g *ChunkGraph) AreaOf(c kernel.Cell) (ChunkArea, error) {
	key := KeyOf(c)
	summary, err := g.Summary(key)
	if err != nil {
		return ChunkArea{}, err
	}
	return ChunkArea{Key: key, Area: summary.areaOf(c)}, nil
}

// Route finds the cheapest way from one chunk area to another by A* over the chunks' local areas, so
// a route enters and leaves a chunk only where its areas join. ok is false when no way joins them,
// or when budget areas have been searched without finding one; a budget of 0 or less searches
// without limit. The cost is an estimate of the walk, counted from chunk center to chunk center,
// never less than the straight distance between the two centers.
func (g *ChunkGraph) Route(from, to ChunkArea, budget int) (Route, bool, error) {
	return g.route(from.Key, from.Area, to, budget)
}

func (g *ChunkGraph) route(from ChunkKey, startArea int, to ChunkArea, maxNodes int) (Route, bool, error) {
	start, dest := areaNode{key: from, area: AnyArea}, areaNode{key: to.Key, area: to.Area}
	search := &areaSearch{
		graph: g, start: start, dest: dest, startArea: startArea, maxNodes: maxNodes,
		costs: map[[2]areaNode]int{}, entries: map[[2]areaNode]kernel.Cell{},
	}
	price := func(a, b areaNode) float64 { return float64(search.costs[[2]areaNode{a, b}]) }
	heuristic := func(a, b areaNode) float64 { return float64(CellDistance(center(a.key), center(b.key))) }
	path := astar.FindPath[areaNode](search, start, dest, price, heuristic)
	if search.err != nil {
		return Route{}, false, search.err
	}
	if path == nil {
		return Route{}, false, nil
	}
	route := Route{Chunks: []ChunkKey{from}}
	for i := 1; i < len(path); i++ {
		route.Cost += search.costs[[2]areaNode{path[i-1], path[i]}]
		if key := path[i].key; key != route.Chunks[len(route.Chunks)-1] {
			route.Chunks = append(route.Chunks, key)
			route.Entries = append(route.Entries, search.entries[[2]areaNode{path[i-1], path[i]}])
		}
	}
	return route, true, nil
}

// areaSearch exposes the areas to astar, keeping each link's cost for the price function.
type areaSearch struct {
	graph       *ChunkGraph
	start, dest areaNode
	startArea   int
	maxNodes    int
	expanded    int
	costs       map[[2]areaNode]int
	entries     map[[2]areaNode]kernel.Cell
	err         error
}

// Neighbours implements astar.ChunkGraph.
func (s *areaSearch) Neighbours(node areaNode) iter.Seq[areaNode] {
	return func(yield func(areaNode) bool) {
		if s.err != nil || (s.maxNodes > 0 && s.expanded >= s.maxNodes) {
			return
		}
		s.expanded++
		links, err := s.links(node)
		if err != nil {
			s.err = err
			return
		}
		for _, link := range links {
			s.costs[[2]areaNode{node, link.to}] = link.cost
			s.entries[[2]areaNode{node, link.to}] = link.entry
			if !yield(link.to) {
				return
			}
		}
	}
}

type areaLink struct {
	to    areaNode
	cost  int
	entry kernel.Cell
}

// links lists where a step leads from an area: into a neighbor's area through an opening, into another area
// of the chunk by a one-way step, and to the route's end when the area lies in its chunk. The start leads
// into each area of its chunk.
func (s *areaSearch) links(node areaNode) ([]areaLink, error) {
	if node.area == AnyArea && node != s.start {
		return nil, nil
	}
	summary, err := s.graph.Summary(node.key)
	if err != nil {
		return nil, err
	}
	var links []areaLink
	if node.area < 0 {
		if s.startArea >= 0 {
			return []areaLink{{to: areaNode{key: node.key, area: s.startArea}}}, nil
		}
		for area := range summary.Areas {
			links = append(links, areaLink{to: areaNode{key: node.key, area: area}})
		}
		return links, nil
	}
	if s.dest.area == AnyArea && node.key == s.dest.key {
		links = append(links, areaLink{to: s.dest})
	}
	for _, join := range summary.Joins {
		if join.From == node.area {
			links = append(links, areaLink{to: areaNode{key: node.key, area: join.To}, cost: join.Cost})
		}
	}
	from := center(node.key)
	for _, opening := range summary.Openings {
		if opening.FromArea != node.area || opening.ToArea < 0 {
			continue
		}
		into := KeyOf(opening.To)
		cost := CellDistance(from, opening.From) + opening.Cost + CellDistance(opening.To, center(into))
		next := areaNode{key: into, area: opening.ToArea}
		if at := slices.IndexFunc(links, func(l areaLink) bool { return l.to == next }); at >= 0 {
			if cost < links[at].cost {
				links[at].cost, links[at].entry = cost, opening.To
			}
			continue
		}
		links = append(links, areaLink{to: next, cost: cost, entry: opening.To})
	}
	return links, nil
}

// walking is the ID a chunk graph's own space knows its one move profile by. It names no content
// record: the profile comes from the graph's config.
const walking registry.MoveID = "walking"

// ChunkNeighbors lists the chunks sharing a face with key: the six around it, then above and below.
func ChunkNeighbors(key ChunkKey) []ChunkKey {
	var out []ChunkKey
	for dir := range kernel.Dir(kernel.DirCount) {
		next := Prisms{}.Neighbor(kernel.Cell{Hex: kernel.Hex{Q: key.Q, R: key.R}}, dir).Cell
		out = append(out, ChunkKey{Q: next.Hex.Q, R: next.Hex.R, Depth: key.Depth})
	}
	return append(out,
		ChunkKey{Q: key.Q, R: key.R, Depth: key.Depth - 1},
		ChunkKey{Q: key.Q, R: key.R, Depth: key.Depth + 1},
	)
}

// SetChunkGraph replaces the space's chunk graph with an empty one over cfg.
func (m *Space) SetChunkGraph(cfg ChunkGraphConfig) { m.graph = NewChunkGraph(cfg) }

// ChunkGraph is the space's chunk graph, or nil before [Space.SetChunkGraph].
func (m *Space) ChunkGraph() *ChunkGraph { return m.graph }

// Route is the chunk graph's [ChunkGraph.Route]. With no graph there is no route.
func (m *Space) Route(from, to ChunkArea, budget int) (Route, bool, error) {
	if m.graph == nil {
		return Route{}, false, nil
	}
	return m.graph.Route(from, to, budget)
}

// AreaOf is the chunk graph's [ChunkGraph.AreaOf]. With no graph it is any area of the cell's chunk.
func (m *Space) AreaOf(c kernel.Cell) (ChunkArea, error) {
	if m.graph == nil {
		return ChunkArea{Key: KeyOf(c), Area: AnyArea}, nil
	}
	return m.graph.AreaOf(c)
}

// ChunkLinks is the chunk graph's [ChunkGraph.Neighbors]. With no graph there are none.
func (m *Space) ChunkLinks(key ChunkKey) ([]ChunkLink, error) {
	if m.graph == nil {
		return nil, nil
	}
	return m.graph.Neighbors(key)
}

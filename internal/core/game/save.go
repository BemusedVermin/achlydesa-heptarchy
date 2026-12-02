package game

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"

	arkserde "github.com/mlange-42/ark-serde"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/save"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// Save writes the whole game as one versioned document. Equal games write equal bytes.
func (g *Game) Save(w io.Writer) error {
	if g.broken != nil {
		return g.broken
	}
	snapshot, err := g.snapshot()
	if err != nil {
		return err
	}
	return save.Write(w, snapshot)
}

func (g *Game) snapshot() (save.Snapshot, error) {
	// Resources hold hooks and caches that content and Install rebuild, so only entities are saved.
	// The timeline, the one resource with state of its own, is exported by timeline.
	world, err := arkserde.Serialize(g.world.ECS, arkserde.Opts.SkipAllResources())
	if err != nil {
		return save.Snapshot{}, fmt.Errorf("game: save: world: %w", err)
	}
	if world, err = canonical(world); err != nil {
		return save.Snapshot{}, fmt.Errorf("game: save: world: %w", err)
	}
	streams, err := g.world.RNG.State()
	if err != nil {
		return save.Snapshot{}, fmt.Errorf("game: save: %w", err)
	}
	history := make([]json.RawMessage, 0, len(g.history))
	for i, cmd := range g.history {
		data, err := g.world.Codec.EncodeCommand(cmd)
		if err != nil {
			return save.Snapshot{}, fmt.Errorf("game: save: history command %d: %w", i, err)
		}
		history = append(history, data)
	}
	var edits []save.Edit
	for _, edit := range g.world.Space().Edits() {
		edits = append(edits, save.Edit{At: edit.Cell, Terrain: edit.Terrain.ID})
	}
	m := g.world.Space()
	positions := make([]save.Position, 0, len(m.Placed()))
	for _, uid := range m.Placed() {
		at, _ := m.Position(uid)
		positions = append(positions, save.Position{UID: uid, At: at})
	}
	return save.Snapshot{
		Header: save.Header{
			Format: save.Format, Version: save.CurrentVersion, ContentHash: g.world.Content.Hash(),
			Seed: g.world.RNG.Seed(), Tick: g.world.Now(),
		},
		World:     world,
		Store:     g.world.Store().Export(),
		Observe:   g.world.Observe().Export(),
		Links:     g.world.Links(),
		RNG:       streams,
		NextUID:   g.world.NextUID(),
		Timeline:  timeline.Export(g.world),
		Exports:   save.Exports{Count: g.world.Epoch, NextDay: g.world.NextExportDay},
		Pocket:    savedPocket(g.world),
		Edits:     edits,
		Positions: positions,
		History:   history,
		Log:       append([]api.LogLine{}, g.log...),
	}, nil
}

// Load reads a save into a game that carries on as if it had never stopped. It builds the game the
// way New does but skips the start scenario: cfg.Seed is ignored for the save's, and cfg.Spawn is
// not run, though cfg.Install is. A save made with different content still loads; the warnings say
// so.
func Load(cfg Config, r io.Reader) (*Game, []string, error) {
	snapshot, err := save.Read(r)
	if err != nil {
		return nil, nil, err
	}
	cfg.Seed = snapshot.Header.Seed
	g, err := build(cfg, func(w *gameworld.World) error {
		w.Epoch = snapshot.Exports.Count
		return w.Generate(loadedPocket(snapshot.Pocket))
	}, nil)
	if err != nil {
		return nil, nil, err
	}
	if err := g.restore(snapshot); err != nil {
		return nil, nil, err
	}
	return g, snapshot.Header.CheckContent(cfg.Content.Hash()), nil
}

func (g *Game) restore(snapshot save.Snapshot) error {
	w := g.world
	if err := arkserde.Deserialize(snapshot.World, w.ECS, arkserde.Opts.SkipAllResources()); err != nil {
		return fmt.Errorf("game: load: world (does Config.Install spawn entities?): %w", err)
	}
	if err := w.Restore(snapshot.Store, snapshot.Links); err != nil {
		return fmt.Errorf("game: load: %w", err)
	}
	if err := w.Observe().Import(snapshot.Observe); err != nil {
		return fmt.Errorf("game: load: %w", err)
	}
	w.SetNextUID(snapshot.NextUID)
	w.Warp(snapshot.Header.Tick)
	if err := w.RNG.Restore(snapshot.RNG); err != nil {
		return fmt.Errorf("game: load: %w", err)
	}
	w.Epoch, w.NextExportDay = snapshot.Exports.Count, snapshot.Exports.NextDay
	if err := applyEdits(w, snapshot.Edits); err != nil {
		return fmt.Errorf("game: load: %w", err)
	}
	for _, saved := range snapshot.Positions {
		if err := w.Space().Place(saved.UID, saved.At); err != nil {
			return fmt.Errorf("game: load: position: %w", err)
		}
	}
	if err := loadBodyChunks(w); err != nil {
		return fmt.Errorf("game: load: %w", err)
	}
	if err := timeline.Import(w, snapshot.Timeline); err != nil {
		return fmt.Errorf("game: load: %w", err)
	}
	g.history = make([]api.Command, 0, len(snapshot.History))
	for i, data := range snapshot.History {
		cmd, err := w.Codec.DecodeCommand(data)
		if err != nil {
			return fmt.Errorf("game: load: history command %d: %w", i, err)
		}
		g.history = append(g.history, cmd)
	}
	g.log = snapshot.Log
	if len(g.log) > 0 {
		g.logSeq = g.log[len(g.log)-1].Seq
	}
	return nil
}

func savedPocket(w *gameworld.World) save.Pocket {
	pocket := w.Generated().Pocket()
	out := save.Pocket{Openings: pocket.Openings}
	for _, chunk := range pocket.Chunks {
		saved := save.PocketChunk{Chunk: save.Chunk{Q: chunk.Key.Q, R: chunk.Key.R, Depth: chunk.Key.Depth}}
		for _, run := range chunk.Runs {
			saved.Runs = append(saved.Runs, save.Run{Terrain: run.Terrain, Count: run.Count})
		}
		out.Chunks = append(out.Chunks, saved)
	}
	return out
}

func loadedPocket(pocket save.Pocket) gen.Pocket {
	out := gen.Pocket{Openings: pocket.Openings}
	for _, chunk := range pocket.Chunks {
		loaded := gen.PocketChunk{
			Key: space.ChunkKey{Q: chunk.Chunk.Q, R: chunk.Chunk.R, Depth: chunk.Chunk.Depth},
		}
		for _, run := range chunk.Runs {
			loaded.Runs = append(loaded.Runs, gen.PocketRun{Terrain: run.Terrain, Count: run.Count})
		}
		out.Chunks = append(out.Chunks, loaded)
	}
	return out
}

// loadBodyChunks loads the chunk under every body, which a played game has by having walked there:
// a step from an unloaded chunk is refused.
func loadBodyChunks(w *gameworld.World) error {
	m := w.Space()
	if !m.HasCells() {
		return nil
	}
	var keys []space.ChunkKey
	for _, uid := range m.Placed() {
		at, _ := m.Position(uid)
		keys = append(keys, space.KeyOf(at))
	}
	slices.SortFunc(keys, space.CompareKeys)
	return w.Space().Prepare(slices.Compact(keys))
}

// applyEdits reapplies saved edits to the world; the space resolves each terrain from content.
func applyEdits(w *gameworld.World, edits []save.Edit) error {
	if len(edits) > 0 && !w.Space().HasCells() {
		return errors.New("saved edits but the world has no cells")
	}
	for _, edit := range edits {
		if err := w.Space().Edit(edit.At, edit.Terrain); err != nil {
			return fmt.Errorf("saved edit: %w", err)
		}
	}
	return nil
}

// canonical rewrites ark-serde's JSON so that equal worlds give equal bytes. ark-serde writes the
// component types and each entity's components in Go map order, and lists the entities in the order
// of the ECS's archetypes, which differs between a played world and a loaded one. So this sorts the
// type names, sorts the entities by ECS ID (keeping each one's components with it), and lets
// encoding/json sort every object's keys. Numbers pass through untouched.
func canonical(data []byte) (json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var dump struct {
		World      json.RawMessage
		Types      []string
		Components []json.RawMessage
		Resources  json.RawMessage
	}
	if err := decoder.Decode(&dump); err != nil {
		return nil, err
	}
	var pool struct {
		Alive []uint32
	}
	if err := json.Unmarshal(dump.World, &pool); err != nil {
		return nil, err
	}
	if len(pool.Alive) != len(dump.Components) {
		return nil, fmt.Errorf("%d entities but %d component sets", len(pool.Alive), len(dump.Components))
	}
	order := make([]int, len(pool.Alive))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(a, b int) int { return cmp.Compare(pool.Alive[a], pool.Alive[b]) })
	alive := make([]uint32, len(order))
	components := make([]json.RawMessage, len(order))
	for to, from := range order {
		alive[to], components[to] = pool.Alive[from], dump.Components[from]
	}
	slices.Sort(dump.Types)
	var world map[string]any
	worldDecoder := json.NewDecoder(bytes.NewReader(dump.World))
	worldDecoder.UseNumber()
	if err := worldDecoder.Decode(&world); err != nil {
		return nil, err
	}
	world["Alive"] = alive
	return normalize(map[string]any{
		"World": world, "Types": dump.Types, "Components": components, "Resources": dump.Resources,
	})
}

// normalize encodes v with every object's keys sorted: it decodes the encoding into generic maps and
// encodes that again.
func normalize(v any) (json.RawMessage, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	var generic any
	if err := decoder.Decode(&generic); err != nil {
		return nil, err
	}
	return json.Marshal(generic)
}

package space

import (
	"cmp"
	"errors"
	"fmt"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// floorWorld is open air above depth 1 and rock from depth 1 down, so a body at depth 0 stands on solid ground.
func floorWorld() *Space {
	return New(FuncSource(func(c kernel.Cell) Terrain {
		if c.Depth >= 1 {
			return rock
		}
		return air
	}), Prisms{}, catalog)
}

func dig(t *testing.T, m *Space, cells ...kernel.Cell) {
	t.Helper()
	for _, c := range cells {
		if err := m.Edit(c, air.ID); err != nil {
			t.Fatal(err)
		}
	}
}

func raise(t *testing.T, m *Space, cells ...kernel.Cell) {
	t.Helper()
	for _, c := range cells {
		if err := m.Edit(c, rock.ID); err != nil {
			t.Fatal(err)
		}
	}
}

const (
	walk  registry.MoveID = "move.walk"
	climb registry.MoveID = "move.climb"
)

var catalog = Fixed{
	Terrains: map[registry.TerrainID]Terrain{air.ID: air, rock.ID: rock, marker.ID: marker},
	Moves: map[registry.MoveID]MoveProfile{
		walk:  {MaxStepUp: 1, MaxStepDown: 1, MaxDrop: 8},
		climb: {MaxStepUp: 2, MaxStepDown: 1, MaxDrop: 8},
	},
	Sights: sights(),
}

// sights declares a profile for every radius and depth up to 8, named by [sight].
func sights() map[registry.SightID]SightProfile {
	out := map[registry.SightID]SightProfile{}
	for radius := range 9 {
		for depth := range 9 {
			out[sight(radius, depth)] = SightProfile{Radius: radius, Depth: depth}
		}
	}
	return out
}

func sight(radius, depth int) registry.SightID {
	return registry.SightID(fmt.Sprintf("sight.%d.%d", radius, depth))
}

func shaft(depth int) []kernel.Cell {
	cells := make([]kernel.Cell, 0, depth)
	for d := 1; d <= depth; d++ {
		cells = append(cells, cell(1, 0, d))
	}
	return cells
}

func TestStep(t *testing.T) {
	from := cell(0, 0, 0)
	east := cell(1, 0, 0)

	tests := []struct {
		name   string
		raise  []kernel.Cell
		dig    []kernel.Cell
		move   registry.MoveID
		want   Step
		wantOK bool
	}{
		{
			name:   "level",
			want:   Step{To: Link{Cell: east}, Kind: StepLevel},
			wantOK: true,
		},
		{
			name:   "up one",
			raise:  []kernel.Cell{east},
			want:   Step{To: Link{Cell: cell(1, 0, -1)}, Kind: StepUp},
			wantOK: true,
		},
		{
			name:  "up two refused",
			raise: []kernel.Cell{east, cell(1, 0, -1)},
		},
		{
			name:   "up two allowed with a higher limit",
			raise:  []kernel.Cell{east, cell(1, 0, -1)},
			move:   climb,
			want:   Step{To: Link{Cell: cell(1, 0, -2)}, Kind: StepUp},
			wantOK: true,
		},
		{
			name:  "up refused without headroom",
			raise: []kernel.Cell{east, cell(0, 0, -1)},
		},
		{
			name:   "down one",
			dig:    []kernel.Cell{cell(1, 0, 1)},
			want:   Step{To: Link{Cell: cell(1, 0, 1)}, Kind: StepDown},
			wantOK: true,
		},
		{
			name:   "drop of three",
			dig:    shaft(3),
			want:   Step{To: Link{Cell: cell(1, 0, 3)}, Kind: StepDrop, Fall: 3},
			wantOK: true,
		},
		{
			name:   "drop of eight allowed",
			dig:    shaft(8),
			want:   Step{To: Link{Cell: cell(1, 0, 8)}, Kind: StepDrop, Fall: 8},
			wantOK: true,
		},
		{
			name: "drop past MaxDrop refused",
			dig:  shaft(9),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := floorWorld()
			raise(t, m, tt.raise...)
			dig(t, m, tt.dig...)
			move := cmp.Or(tt.move, walk)
			got, refusal, err := m.Step(from, kernel.DirE, move)
			if err != nil {
				t.Fatal(err)
			}
			ok := !refusal.Refused()
			if ok != tt.wantOK || (ok && got != tt.want) {
				t.Errorf("Step = %+v, %v; want %+v, %v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestIDsTheCatalogLacksAreErrors(t *testing.T) {
	m := floorWorld()
	if _, _, err := m.Step(cell(0, 0, 0), kernel.DirE, "move.nope"); !errors.Is(err, ErrUnknownMove) {
		t.Errorf("Step with an unknown move = %v, want ErrUnknownMove", err)
	}
	if _, _, err := m.Path(cell(0, 0, 0), cell(1, 0, 0), "move.nope", nil, 10); !errors.Is(err, ErrUnknownMove) {
		t.Errorf("Path with an unknown move = %v, want ErrUnknownMove", err)
	}
	if err := m.Edit(cell(0, 0, 0), "terrain.nope"); !errors.Is(err, ErrUnknownTerrain) {
		t.Errorf("Edit to an unknown terrain = %v, want ErrUnknownTerrain", err)
	}
}

func TestStepRejectsBadDirection(t *testing.T) {
	if _, _, err := floorWorld().Step(cell(0, 0, 0), kernel.Dir(9), walk); err == nil {
		t.Error("Step with a bad direction gave no error")
	}
}

// TestStepKeepsOverlappingTunnelsApart crosses two tunnels over the same hexes at depths 0 and 4.
func TestStepKeepsOverlappingTunnelsApart(t *testing.T) {
	inTunnel := func(c kernel.Cell) bool {
		return c.Hex.R == 0 && c.Hex.Q >= 0 && c.Hex.Q <= 5 && (c.Depth == 0 || c.Depth == 4)
	}
	m := New(FuncSource(func(c kernel.Cell) Terrain {
		if inTunnel(c) {
			return air
		}
		return rock
	}), Prisms{}, catalog)

	for _, depth := range []int{0, 4} {
		for q := range 6 {
			from := cell(q, 0, depth)
			for dir := kernel.DirE; dir.Valid(); dir++ {
				step, refusal, err := m.Step(from, dir, walk)
				if err != nil {
					t.Fatal(err)
				}
				if refusal.Refused() {
					continue
				}
				if step.To.Cell.Depth != depth || step.Kind != StepLevel || !inTunnel(step.To.Cell) {
					t.Errorf("step from %v dir %d left the tunnel: %+v", from, dir, step)
				}
			}
		}
	}
}

package gen_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/gen"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

func populatedSource(t *testing.T, mind *registry.SpawnMind) *gen.Source {
	t.Helper()
	f := newFixture(t)
	src, err := gen.Compose(gen.Config{
		Seed:   3,
		Bounds: f.fixed.Bounds(),
		Geography: registry.GeographyDef{
			Stages: []registry.StageDef{{Stage: "scatter"}},
			Spawns: []registry.GeographySpawn{{
				Template: "template.test.dummy", Weight: 1, MaxDepth: 63, Density: 0.01, Mind: mind,
			}},
		},
		Stages: f.stages,
		Fixed:  f.fixed,
	})
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func TestPopulateAllDoesNotDependOnTheWorkers(t *testing.T) {
	src := populatedSource(t, nil)
	one, err := src.AllSpawns(1)
	if err != nil {
		t.Fatal(err)
	}
	many, err := src.AllSpawns(7)
	if err != nil {
		t.Fatal(err)
	}
	if len(one) == 0 || !slices.Equal(one, many) {
		t.Errorf("1 worker gave %d spawns, 7 workers gave %d, want the same and some", len(one), len(many))
	}
}

func TestSpawnsTakeThePlannerOnlyByChance(t *testing.T) {
	for _, test := range []struct {
		chance float64
		want   string
	}{{0, ""}, {1, "goap"}} {
		spawns, err := populatedSource(t, &registry.SpawnMind{Planner: "goap", Chance: test.chance}).AllSpawns(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(spawns) == 0 {
			t.Fatal("no spawns")
		}
		for _, spawn := range spawns {
			if spawn.Planner != test.want {
				t.Fatalf("chance %v: planner %q, want %q", test.chance, spawn.Planner, test.want)
			}
		}
	}
}

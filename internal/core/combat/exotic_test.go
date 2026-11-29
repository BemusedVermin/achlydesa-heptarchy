package combat_test

import (
	"slices"
	"testing"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
)

func TestATamedClayTakesThePartItSevers(t *testing.T) {
	r := newRig(t)
	clay, err := r.w.Spawn("template.creature.tamed_clay", &here)
	if err != nil {
		t.Fatal(err)
	}
	arm := r.partsOf(r.reaper, "arm")[0]
	if got := r.partsOf(clay, "arm"); len(got) != 0 {
		t.Fatalf("the clay starts with %d arms", len(got))
	}
	r.apply(t, &effects.Context{World: r.w, Source: clay, Target: r.reaper, TargetPart: arm},
		contenttest.Do("sever", "parts", "target_part"))
	if got := r.partsOf(clay, "arm"); len(got) != 1 || got[0] != arm {
		t.Errorf("the clay's arms = %v, want the severed one", got)
	}
	if got := ecs.NewMap[comp.Part](r.w.ECS).Get(arm).Grants; len(got) == 0 {
		t.Error("the taken arm grants nothing")
	}
}

func TestOnlyHumanRecruitsAreGraftable(t *testing.T) {
	r := newRig(t)
	for template, want := range map[string]bool{
		"template.person.guard": true, "template.person.miner": true, "template.person.field_hand": true,
		"template.creature.tamed_clay": false,
	} {
		def, ok := r.w.Content.Template(api.ContentID(template))
		if !ok {
			t.Fatalf("no template %s", template)
		}
		if got := slices.Contains(def.Tags, "graftable"); got != want {
			t.Errorf("%s graftable = %v, want %v", template, got, want)
		}
	}
}

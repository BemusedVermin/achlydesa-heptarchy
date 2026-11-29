package contenttest

import (
	"encoding/json"
	"path/filepath"
	"runtime"
	"slices"
	"sync"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// T is the part of testing.TB the helpers use, which rapid.T shares.
type T interface {
	Helper()
	Fatal(args ...any)
}

// sample loads the test content once. The registry is never written to, which makes it the one shared
// value tests may hold.
var sample = sync.OnceValues(func() (*content.Registry, error) { return content.Load(Dir()) })

// Dir is the path of the test content directory, whatever package the test runs in.
func Dir() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "..", "content", "test")
}

// Sample returns the registry of the test content, shared by every test in the binary. A test that
// changes content takes SampleBundle instead.
func Sample(t T) *content.Registry {
	t.Helper()
	reg, err := sample()
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

var sampleBundle = sync.OnceValues(func() ([]byte, error) {
	bundle, err := content.LoadBundle(Dir())
	if err != nil {
		return nil, err
	}
	return json.Marshal(bundle)
})

// SampleBundle returns a copy of the test content that the test may change. The CUE is parsed once
// per binary; each call decodes its own copy.
func SampleBundle(t T) content.Bundle {
	t.Helper()
	encoded, err := sampleBundle()
	if err != nil {
		t.Fatal(err)
	}
	var bundle content.Bundle
	if err := json.Unmarshal(encoded, &bundle); err != nil {
		t.Fatal(err)
	}
	return bundle
}

// Deep grows the test world to 200 by 200 hexes and 32 depth steps and generates the deep between the
// test places, for tests of a world too large to load whole.
func Deep(bundle *content.Bundle) {
	bundle.World.Cols, bundle.World.Rows, bundle.World.MaxDepth = 200, 200, 31
	bundle.World.Geography = "geography.deep"
}

// Registry builds a registry from the bundle, failing the test if the content is invalid.
func Registry(t T, bundle content.Bundle) *content.Registry {
	t.Helper()
	reg, err := content.New(bundle)
	if err != nil {
		t.Fatal(err)
	}
	return reg
}

// Edit applies f to the record at key and stores the result back, because map values aren't addressable.
func Edit[V any](m map[string]V, key string, f func(*V)) {
	v := m[key]
	f(&v)
	m[key] = v
}

// StandingCrawler keeps the test moving clay where it is, so random walkers aren't killed.
func StandingCrawler(bundle *content.Bundle) {
	Edit(bundle.Templates, "template.creature.moving_clay", func(clay *content.Template) {
		clay.Actor = &content.ActorDef{Controller: "still"}
		clay.Actions = nil
		clay.Lists = nil
	})
}

// StepOnlyParty teaches the test party members only the step, and frees them of needs. A member
// who can also fight is still ready while its legs recover, which tests that walk don't want.
func StepOnlyParty(bundle *content.Bundle) {
	NoPartyNeeds(bundle)
	for _, id := range []string{"template.person.reaper", "template.person.salken"} {
		Edit(bundle.Templates, id, func(person *content.Template) {
			person.Actions = []api.ContentID{"action.step"}
		})
	}
}

// NoPartyNeeds frees the test party members of hunger, thirst and fatigue, for tests that run for
// days without eating.
func NoPartyNeeds(bundle *content.Bundle) {
	for _, id := range []string{"template.person.reaper", "template.person.salken"} {
		Edit(bundle.Templates, id, func(person *content.Template) { person.Drives = nil })
	}
}

// NoPartyMeals takes the rations from the test party and makes lake water undrinkable, so that no
// member is ever offered a consume. Tests that count options or wait on events want that.
func NoPartyMeals(bundle *content.Bundle) {
	Edit(bundle.Templates, "template.party.main", func(party *content.Template) {
		party.Inventory = slices.DeleteFunc(party.Inventory, func(stack content.StackDef) bool {
			return stack.Item == "item.ration"
		})
	})
	Edit(bundle.Items, "item.lake_water", func(water *content.Item) {
		water.Tags = slices.DeleteFunc(water.Tags, func(tag string) bool { return tag == "drinkable" })
		water.OnConsume = nil
	})
}

// NoStart removes the start scenario, for tests that spawn their own party.
func NoStart(bundle *content.Bundle) { bundle.Start = content.Start{} }

// Do builds an effect reference from the primitive's name and its parameters as name, value pairs.
func Do(name string, params ...string) content.EffectRef {
	ref := content.EffectRef{Do: name, Params: map[string]string{}}
	for i := 0; i+1 < len(params); i += 2 {
		ref.Params[params[i]] = params[i+1]
	}
	return ref
}

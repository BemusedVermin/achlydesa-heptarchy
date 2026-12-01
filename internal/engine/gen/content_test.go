package gen_test

import (
	"encoding/json"
	"sync"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

const testContent = "../../../content/test"

// These twin contenttest, which the engine may not import.
var (
	sampleRegistry = sync.OnceValues(func() (*registry.Registry, error) { return registry.Load(testContent) })
	sampleJSON     = sync.OnceValues(func() ([]byte, error) {
		bundle, err := registry.LoadBundle(testContent)
		if err != nil {
			return nil, err
		}
		return json.Marshal(bundle)
	})
)

func sample(tb testing.TB) *registry.Registry {
	tb.Helper()
	reg, err := sampleRegistry()
	if err != nil {
		tb.Fatal(err)
	}
	return reg
}

func sampleBundle(tb testing.TB) registry.Bundle {
	tb.Helper()
	encoded, err := sampleJSON()
	if err != nil {
		tb.Fatal(err)
	}
	var bundle registry.Bundle
	if err := json.Unmarshal(encoded, &bundle); err != nil {
		tb.Fatal(err)
	}
	return bundle
}

func newRegistry(tb testing.TB, bundle registry.Bundle) *registry.Registry {
	tb.Helper()
	reg, err := registry.New(bundle)
	if err != nil {
		tb.Fatal(err)
	}
	return reg
}

func edit[V any](m map[string]V, key string, f func(*V)) {
	v := m[key]
	f(&v)
	m[key] = v
}

func noStart(bundle *registry.Bundle) { bundle.Start = registry.Start{} }

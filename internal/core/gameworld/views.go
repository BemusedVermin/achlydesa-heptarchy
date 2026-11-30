package gameworld

import (
	"fmt"
	"sync"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// ViewBuilder fills in one section of the view.
type ViewBuilder struct {
	Name  string
	After []string
	Build func(w *World, v *api.View) error
}

// Views holds the view builders. Safe for concurrent use; the lock is never
// held while a builder runs.
type Views struct {
	mu       sync.RWMutex
	builders map[string]ViewBuilder
}

// NewViews returns an empty registry.
func NewViews() *Views {
	return &Views{builders: make(map[string]ViewBuilder)}
}

// Register adds a builder. A duplicate name is an error.
func (v *Views) Register(b ViewBuilder) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	if b.Build == nil {
		return fmt.Errorf("gameworld: view builder %q has no Build func", b.Name)
	}
	if _, dup := v.builders[b.Name]; dup {
		return fmt.Errorf("gameworld: duplicate view builder %q", b.Name)
	}
	v.builders[b.Name] = b
	return nil
}

// Build runs the builders in sorted order (After, then name) over a fresh view
// whose Tick is w.Now().
func (v *Views) Build(w *World) (api.View, error) {
	v.mu.RLock()
	items := make([]kernel.Named, 0, len(v.builders))
	builders := make(map[string]ViewBuilder, len(v.builders))
	for name, b := range v.builders {
		items = append(items, kernel.Named{Name: b.Name, After: b.After})
		builders[name] = b
	}
	v.mu.RUnlock()
	order, err := kernel.SortByAfter("view builder", items)
	if err != nil {
		return api.View{}, fmt.Errorf("gameworld: %w", err)
	}
	view := api.View{Tick: w.Now()}
	for _, name := range order {
		if err := builders[name].Build(w, &view); err != nil {
			return api.View{}, fmt.Errorf("gameworld: view builder %q: %w", name, err)
		}
	}
	return view, nil
}

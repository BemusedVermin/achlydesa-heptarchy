package game

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/agents"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/combat"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/explore"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
)

// installAll calls each package's Install in a fixed order. This is the only place packages are
// named: adding a feature package adds one line here.
func installAll(w *gameworld.World) error {
	steps := []func() error{
		func() error { return anatomy.Install(w) },
		func() error { return timeline.Install(w) },
		func() error { return inventory.Install(w) },
		func() error { return effects.Install(w) },
		func() error { return actions.Install(w) },
		func() error { return combat.Install(w) },
		func() error { return explore.Install(w) },
		func() error { return agents.Install(w) },
	}
	for _, step := range steps {
		if err := step(); err != nil {
			return err
		}
	}
	return nil
}

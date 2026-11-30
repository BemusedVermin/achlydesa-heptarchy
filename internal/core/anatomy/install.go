package anatomy

import (
	"errors"
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// Install registers the body and protected spawners. It must run before timeline.Install, and
// before any entity with a body is spawned.
func Install(w *gameworld.World) error {
	if w.Content == nil {
		return errors.New("anatomy: install: world has no content")
	}
	if err := w.RegisterSpawner(gameworld.Spawner{Name: "body", Apply: spawnBody}); err != nil {
		return err
	}
	if err := w.RegisterSpawner(gameworld.Spawner{Name: "protected", Apply: spawnProtected}); err != nil {
		return err
	}
	return nil
}

// spawnBody builds the body's parts from its plan: one part entity per plan entry, each PartOf the
// body, in plan order so UIDs follow it. Parts have no position while they are attached.
func spawnBody(w *gameworld.World, body ecs.Entity, t content.Template) error {
	if t.Body == nil {
		return nil
	}
	plan, ok := w.Content.Body(*t.Body)
	if !ok {
		return fmt.Errorf("unknown body plan %q", *t.Body)
	}
	bodies := ecs.NewMap[comp.Body](w.ECS)
	partData := ecs.NewMap[comp.Part](w.ECS)
	partOf := ecs.NewMap[comp.PartOf](w.ECS)
	bodies.Add(body, &comp.Body{Plan: *t.Body})
	for i, entry := range plan.Parts {
		def, ok := w.Content.Part(entry.Part)
		if !ok {
			return fmt.Errorf("body plan %q part %d: unknown part %q", *t.Body, i, entry.Part)
		}
		material := def.Material
		if entry.Material != "" {
			material = entry.Material
		}
		part := w.NewIdentified(entry.Part)
		partData.Add(part, &comp.Part{
			Template: entry.Part, Slot: def.Slot, Material: material,
			Integrity: def.Integrity, MaxIntegrity: def.Integrity,
			Grants: append([]comp.Grant(nil), def.Grants...), Vital: def.Vital,
		})
		partOf.Add(part, &comp.PartOf{}, body)
	}
	return nil
}

// spawnProtected gives plot armor to the templates that ask for it.
func spawnProtected(w *gameworld.World, e ecs.Entity, t content.Template) error {
	if t.Protected {
		ecs.NewMap[comp.Protected](w.ECS).Add(e, &comp.Protected{})
	}
	return nil
}

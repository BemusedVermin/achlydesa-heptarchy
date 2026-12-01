package agents

import (
	"fmt"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/effects"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// pickerFor finds the picker named name: one registered from Go, else one content declares.
func pickerFor(w *gameworld.World, name string) (Picker, bool) {
	if picker, ok := mindsOf(w).pickers[name]; ok {
		return picker, true
	}
	def, ok := w.Content.Picker(name)
	switch {
	case !ok:
		return nil, false
	case def.Finished != "":
		return rulePicker{name: name, def: def}, true
	}
	return rulePick{name: name, def: def}, true
}

// rulePick is a picker content declares, whose rule picks.
type rulePick struct {
	name string
	def  content.PickerDef
}

func (p rulePick) call(w *gameworld.World, body ecs.Entity, rule string) (any, error) {
	keywords := make(map[string]any, len(p.def.Params))
	for key, value := range p.def.Params {
		keywords[key] = value
	}
	ctx := &effects.Context{World: w, Source: body}
	result, err := effects.CallRule(ctx, false, rule, []any{w.UIDOf(body)}, keywords)
	if err != nil {
		return nil, fmt.Errorf("agents: picker %q: %w", p.name, err)
	}
	return result, nil
}

// Pick aims the step at the direction the rule returns, if any.
func (p rulePick) Pick(w *gameworld.World, body ecs.Entity, _ Step) (actions.Intent, bool, error) {
	result, err := p.call(w, body, p.def.Pick)
	if err != nil || result == nil {
		return actions.Intent{}, false, err
	}
	aim, ok := result.(map[string]any)
	if !ok {
		return actions.Intent{}, false, fmt.Errorf("agents: picker %q: want None or a dict, got %T", p.name, result)
	}
	var intent actions.Intent
	if dir, given := aim["dir"]; given {
		n, isInt := dir.(int64)
		if !isInt || n < 0 || n >= api.DirCount {
			return actions.Intent{}, false, fmt.Errorf("agents: picker %q: %v is not a direction", p.name, dir)
		}
		d := api.Dir(n)
		intent.Dir = &d
	}
	return intent, true, nil
}

// rulePicker is a declared picker whose step repeats until its finished rule says it is done.
type rulePicker struct {
	name string
	def  content.PickerDef
}

// Pick aims as rulePick does.
func (p rulePicker) Pick(w *gameworld.World, body ecs.Entity, step Step) (actions.Intent, bool, error) {
	return rulePick(p).Pick(w, body, step)
}

// Finished asks the finished rule. A rule that fails is reported through the bus and the step goes on.
func (p rulePicker) Finished(w *gameworld.World, body ecs.Entity, _ Step) bool {
	result, err := rulePick(p).call(w, body, p.def.Finished)
	if err != nil {
		w.Bus.Fail(err)
		return false
	}
	done, _ := result.(bool)
	return done
}

// validatePickers checks that each declared picker names rules that exist, and none takes the name
// of a picker registered from Go.
func validatePickers(w *gameworld.World) []error {
	program, err := effects.Program(w)
	if err != nil {
		return []error{err}
	}
	var problems []error
	for _, name := range w.Content.PickerNames() {
		def, _ := w.Content.Picker(name)
		if _, taken := mindsOf(w).pickers[name]; taken {
			problems = append(problems, fmt.Errorf("pickers[%q]: a picker registered from Go has that name", name))
		}
		for _, rule := range []string{def.Pick, def.Finished} {
			if rule != "" && !program.Has(rule) {
				problems = append(problems, fmt.Errorf("pickers[%q]: no rule %q", name, rule))
			}
		}
	}
	return problems
}

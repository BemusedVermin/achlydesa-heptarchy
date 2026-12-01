package rules

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// Program is the world's content's rule modules, compiled the first time a rule runs after the
// content changes.
func (r *Rules) Program() (*Program, error) {
	reg := r.world.Registry()
	if r.programFor != reg || r.program == nil && r.programErr == nil {
		r.program, r.programErr = Compile(reg.Modules(), r.world.Extras(), reg.HasID)
		r.programFor = reg
	}
	return r.program, r.programErr
}

// CallRule runs a rule for the call, as a check when checking is set: a check's verbs refuse.
func (r *Rules) CallRule(call *Call, checking bool, rule string, args []any, keywords map[string]any) (any, error) {
	program, err := r.Program()
	if err != nil {
		return nil, err
	}
	return program.Call(r.world.Host(call, checking), rule, args, keywords)
}

// stepVerb is the verb for a step content declares, which runs its rule.
func (r *Rules) stepVerb(name string, def registry.StepDef) Verb {
	kinds := map[registry.StepKind]Kind{
		registry.StepChannels: KindChannels, registry.StepEntities: KindEntities, registry.StepText: KindText,
		registry.StepInt: KindExpr, registry.StepIntEach: KindExpr, registry.StepID: KindText,
	}
	verb := Verb{Name: name, Params: slices.Sorted(maps.Keys(def.Params)), Kinds: map[string]Kind{}}
	for param, kind := range def.Params {
		verb.Kinds[param] = kinds[kind]
	}
	verb.Apply = func(call *Call, p Params) error {
		keywords, err := stepArgs(def, p)
		if err != nil {
			return err
		}
		_, err = r.CallRule(call, false, def.Rule, nil, keywords)
		return err
	}
	refusal := func(rule string) func(call *Call, p Params) (bool, kernel.Text) {
		return func(call *Call, p Params) (bool, kernel.Text) {
			keywords, err := stepArgs(def, p)
			if err == nil {
				var reason any
				if reason, err = r.CallRule(call, true, rule, nil, keywords); err == nil {
					text, refused := reason.(string)
					return refused, kernel.Text{ID: kernel.ContentID(text)}
				}
			}
			r.world.Fail(fmt.Errorf("effects: %s: %w", name, err))
			return true, kernel.Text{}
		}
	}
	if def.Check != "" {
		check := refusal(def.Check)
		verb.Check = func(call *Call, p Params) (bool, kernel.Text) {
			refused, reason := check(call, p)
			return !refused, reason
		}
	}
	if def.Impossible != "" {
		verb.Impossible = refusal(def.Impossible)
	}
	return verb
}

// stepArgs reads a declared step's parameters for its rule, in name order.
func stepArgs(def registry.StepDef, p Params) (map[string]any, error) {
	keywords := make(map[string]any, len(def.Params))
	channels := map[kernel.UID]timeline.Channel{}
	for _, name := range slices.Sorted(maps.Keys(def.Params)) {
		var err error
		switch def.Params[name] {
		case registry.StepChannels:
			var selected []timeline.Channel
			if selected, err = p.Channels(name); err == nil {
				uids := make([]kernel.UID, len(selected))
				for i, c := range selected {
					uids[i] = c.ID
					channels[c.ID] = c
				}
				keywords[name] = uids
			}
		case registry.StepEntities:
			keywords[name], err = p.Entities(name)
		case registry.StepText, registry.StepID:
			keywords[name], err = p.String(name)
		case registry.StepInt:
			keywords[name], err = p.Int(name)
		case registry.StepIntEach:
			keywords[name] = Func(func(args []any) (any, error) {
				if len(args) != 1 {
					return nil, errors.New("want one of the step's selected entities")
				}
				id, _ := args[0].(kernel.UID)
				c, ok := channels[id]
				if !ok {
					return nil, errors.New("want one of the step's selected entities")
				}
				return p.For(c).Int(name)
			})
		}
		if err != nil {
			return nil, err
		}
	}
	return keywords, nil
}

// validateSteps checks that the declared steps compile, name rules that exist, and don't shadow a
// verb.
func (r *Rules) validateSteps() []error {
	program, err := r.Program()
	if err != nil {
		return []error{err}
	}
	reg := r.world.Registry()
	var problems []error
	for _, name := range reg.StepNames() {
		def, _ := reg.Step(name)
		_, engine := r.verbs[name]
		if _, game := r.world.Verb(name); engine || game {
			problems = append(problems, fmt.Errorf("steps[%q]: a primitive has that name", name))
		}
		for _, rule := range []string{def.Rule, def.Check, def.Impossible} {
			if rule != "" && !program.Has(rule) {
				problems = append(problems, fmt.Errorf("steps[%q]: no rule %q", name, rule))
			}
		}
	}
	return problems
}

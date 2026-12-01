package rules

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// ErrTooManySteps is wrapped by Call's error when a rule takes more than MaxSteps steps.
var ErrTooManySteps = errors.New("rules: a rule took too many steps")

// fileOptions are Starlark's defaults: no while, no recursion, no reassigning a global, and no
// control flow outside a function.
var fileOptions = &syntax.FileOptions{}

// loadPrefix starts every load path: modules are named from the repository root.
const loadPrefix = "//"

// Program is a content set's rule modules, compiled and frozen. It never changes, so one Program
// may serve any number of worlds.
type Program struct {
	rules map[string]*starlark.Function
}

// Compile loads every module, each module a load names first, and checks each call of the
// vocabulary and of extras. A string shaped like a content ID must be one known reports, unless
// known is nil. A rule is a module's top-level function whose name doesn't start with "_", named
// "<module>.<function>" after the module's file name, which must be unique.
func Compile(modules []registry.Module, extras []Extra, known func(id string) bool) (*Program, error) {
	predeclared, err := builtins(extras)
	if err != nil {
		return nil, err
	}
	specs := map[string]spec{}
	for _, entry := range Vocabulary {
		specs[entry.Name] = spec{params: entry.Params, keywords: entry.Keywords}
	}
	for _, extra := range extras {
		specs[extra.Name] = spec{params: extra.Params}
	}
	c := &compiler{
		sources:     map[string]string{},
		predeclared: predeclared,
		specs:       specs,
		known:       known,
		loaded:      map[string]starlark.StringDict{},
		loading:     map[string]bool{},
	}
	stems := map[string]string{}
	var problems []error
	for _, module := range modules {
		stem := strings.TrimSuffix(path.Base(module.Path), ".star")
		if other, dup := stems[stem]; dup {
			problems = append(
				problems,
				fmt.Errorf("rules: %s and %s share the module name %q", other, module.Path, stem),
			)
		}
		stems[stem] = module.Path
		c.sources[module.Path] = module.Source
	}
	program := &Program{rules: map[string]*starlark.Function{}}
	for _, name := range slices.Sorted(maps.Keys(c.sources)) {
		globals, err := c.load(name)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		stem := strings.TrimSuffix(path.Base(name), ".star")
		for global, value := range globals {
			if fn, ok := value.(*starlark.Function); ok && !strings.HasPrefix(global, "_") &&
				fn.Position().Filename() == name {
				program.rules[stem+"."+global] = fn
			}
		}
	}
	if err := errors.Join(problems...); err != nil {
		return nil, err
	}
	return program, nil
}

type compiler struct {
	sources     map[string]string
	predeclared starlark.StringDict
	specs       map[string]spec
	known       func(id string) bool
	loaded      map[string]starlark.StringDict
	loading     map[string]bool
}

func (c *compiler) load(name string) (starlark.StringDict, error) {
	if globals, done := c.loaded[name]; done {
		return globals, nil
	}
	source, ok := c.sources[name]
	if !ok {
		return nil, fmt.Errorf("rules: no module %s", name)
	}
	if c.loading[name] {
		return nil, fmt.Errorf("rules: %s loads itself through a cycle", name)
	}
	c.loading[name] = true
	defer delete(c.loading, name)
	file, compiled, err := starlark.SourceProgramOptions(fileOptions, name, source, c.predeclared.Has)
	if err != nil {
		return nil, fmt.Errorf("rules: %w", err)
	}
	if err := check(file, c.specs, c.known); err != nil {
		return nil, err
	}
	thread := &starlark.Thread{
		Name: name,
		Load: func(_ *starlark.Thread, module string) (starlark.StringDict, error) {
			if !strings.HasPrefix(module, loadPrefix) {
				return nil, fmt.Errorf(
					"load %q: name a module from the repository root, as %q",
					module,
					"//content/lib/body.star",
				)
			}
			return c.load(strings.TrimPrefix(module, loadPrefix))
		},
	}
	thread.SetMaxExecutionSteps(MaxSteps)
	globals, err := compiled.Init(thread, c.predeclared)
	if err != nil {
		return nil, located(name, err)
	}
	globals.Freeze()
	c.loaded[name] = globals
	return globals, nil
}

// Has reports whether the program has the rule.
func (p *Program) Has(rule string) bool {
	_, ok := p.rules[rule]
	return ok
}

// Rules lists every rule, sorted.
func (p *Program) Rules() []string { return slices.Sorted(maps.Keys(p.rules)) }

// Call runs a rule against host. Arguments are converted as for a [Func]'s; keyword arguments are
// passed in key order. A rule's error names the file and line it stopped at.
func (p *Program) Call(host Host, rule string, args []any, keywords map[string]any) (any, error) {
	fn, ok := p.rules[rule]
	if !ok {
		return nil, fmt.Errorf("rules: no rule %q", rule)
	}
	positional := make(starlark.Tuple, len(args))
	for i, arg := range args {
		value, err := toValue(arg)
		if err != nil {
			return nil, fmt.Errorf("rules: %s: argument %d: %w", rule, i, err)
		}
		positional[i] = value
	}
	named := make([]starlark.Tuple, 0, len(keywords))
	for _, key := range slices.Sorted(maps.Keys(keywords)) {
		value, err := toValue(keywords[key])
		if err != nil {
			return nil, fmt.Errorf("rules: %s: %s: %w", rule, key, err)
		}
		named = append(named, starlark.Tuple{starlark.String(key), value})
	}
	thread := &starlark.Thread{Name: rule}
	thread.SetLocal(hostKey, host)
	thread.SetMaxExecutionSteps(MaxSteps)
	result, err := starlark.Call(thread, fn, positional, named)
	if err != nil {
		if thread.ExecutionSteps() >= MaxSteps {
			return nil, fmt.Errorf("%w: %w", ErrTooManySteps, located(rule, err))
		}
		return nil, located(rule, err)
	}
	converted, err := fromValue(result)
	if err != nil {
		return nil, fmt.Errorf("rules: %s: %w", rule, err)
	}
	return converted, nil
}

// located names the innermost line of a module the error passed through.
func located(what string, err error) error {
	var eval *starlark.EvalError
	if !errors.As(err, &eval) {
		return fmt.Errorf("rules: %s: %w", what, err)
	}
	for i := range len(eval.CallStack) {
		if frame := eval.CallStack.At(i); frame.Pos.Filename() != "<builtin>" {
			return fmt.Errorf("rules: %s: %s: %s", what, frame.Pos, eval.Msg)
		}
	}
	return fmt.Errorf("rules: %s: %s", what, eval.Msg)
}

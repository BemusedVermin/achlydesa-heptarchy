package rules

import (
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"

	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// rollStream is the random stream effect formulas draw their roll from.
const rollStream = "effects"

// Call is what a verb acts on: the entities an action or an event names.
type Call struct {
	// Source is the acting entity, or 0.
	Source kernel.UID
	// SourcePart is the source's related entity acting for it when a trigger that entity carries
	// fired, or 0.
	SourcePart kernel.UID
	// Used lists the channels the action occupies.
	Used       []timeline.Channel
	Target     kernel.UID
	TargetPart kernel.UID
	Dir        *kernel.Dir
	// Choices are the action's chosen values, such as "type": "type.soak", or an event's params.
	Choices map[string]string
	// Action is the action being worked out, or empty when something else caused the verb.
	Action kernel.ContentID
}

// Kind says how a verb reads one of its parameters. The zero value is an Expr.
type Kind uint8

// The kinds of parameter.
const (
	// KindExpr is an Expr compiled against registry.EffectEnv: an Int, Float or Bool.
	KindExpr Kind = iota
	// KindText is a literal string, or a formula when it starts with "=", read with String.
	KindText
	// KindEntities is an entity selector, read with Entities.
	KindEntities
	// KindChannels is a channel selector, read with Channels.
	KindChannels
)

// Verb is something content names in a `do:` that changes the world.
type Verb struct {
	Name string
	// Params names the required parameters. Optional names the ones that may be left out.
	Params   []string
	Optional []string
	// Kinds says how each parameter is read; a parameter not listed is an Expr.
	Kinds map[string]Kind
	// Verify, when set, checks a reference's raw parameters at content load, for rules that span
	// several parameters (such as "give exactly one of these").
	Verify func(raw map[string]string) error
	// VerifyContent, when set, checks a reference's literal parameters against content at load.
	// It runs after Verify passes.
	VerifyContent func(reg *registry.Registry, raw map[string]string) error
	Apply         func(call *Call, p Params) error
	// Check, when set, says whether the verb could apply now, and why not. It must not change the
	// world.
	Check func(call *Call, p Params) (ok bool, reason kernel.Text)
	// Impossible, when set, says whether an action with this verb is not worth offering at all for
	// this target and these choices, rather than offered disabled, and why. It must not change the
	// world.
	Impossible func(call *Call, p Params) (impossible bool, reason kernel.Text)
	// Confirm, when set, returns the question to ask the player before the verb applies, or an
	// empty text. It must not change the world.
	Confirm func(call *Call, p Params) kernel.Text
	// Detail, when set, returns text to show in the label of an action with this verb, such as what
	// it costs, or "". It must not change the world.
	Detail func(call *Call, p Params) string
}

// Params gives a verb its parameters, evaluated against the call.
type Params interface {
	// Has reports whether the reference gave the parameter.
	Has(name string) bool
	Int(name string) (int, error)
	Float(name string) (float64, error)
	Bool(name string) (bool, error)
	// String is a literal, or the result of a text formula ("= <formula>").
	String(name string) (string, error)
	// Entities is an entity selector, sorted by UID.
	Entities(name string) ([]kernel.UID, error)
	// Channels is a channel selector, sorted by UID.
	Channels(name string) ([]timeline.Channel, error)
	// For returns the same parameters evaluated for one channel: its owner is the target and, when
	// the channel is a related entity, so is that entity as the target part. A verb that acts on a
	// channel selector reads its other parameters through it, once per channel.
	For(c timeline.Channel) Params
}

// formulaPrefix starts a text parameter that is a formula rather than a literal.
const formulaPrefix = "="

// IsFormula reports whether a text parameter's value is a formula.
func IsFormula(value string) bool { return strings.HasPrefix(value, formulaPrefix) }

func formulaSource(value string) string {
	return strings.TrimSpace(strings.TrimPrefix(value, formulaPrefix))
}

// programKey identifies one compiled formula.
type programKey struct {
	src string
	// as is "int", "float", "bool" or "string".
	as string
}

type formula struct {
	vm       *vm.Program
	usesRoll bool
}

// Rules runs what content names in its `do:` lists and its triggers against one world: the
// engine's verbs, the declared steps whose behavior is a rule, and the verbs the game still writes
// in Go. It keeps compiled formulas and rules, rebuilt whenever the world's content changes.
type Rules struct {
	world World
	verbs map[string]Verb
	// formulasFor is the hash of the content the formulas were compiled against: with named
	// formulas inlined, one source can compile to something else after the content changes.
	formulas    map[programKey]*formula
	formulasFor string
	triggers    *triggerIndex
	program     *Program
	programErr  error
	programFor  *registry.Registry
}

// New returns the rules for a world, with the engine's verbs.
func New(world World) *Rules {
	r := &Rules{world: world, verbs: map[string]Verb{}, formulas: map[programKey]*formula{}}
	for _, verb := range r.timingVerbs() {
		r.verbs[verb.Name] = verb
	}
	return r
}

// EngineVerbs lists the names of the engine's own verbs, sorted.
func (r *Rules) EngineVerbs() []string { return slices.Sorted(maps.Keys(r.verbs)) }

// verb finds what content means by name: an engine verb, then one of the game's, then a declared
// step.
func (r *Rules) verb(name string) (Verb, bool) {
	if verb, ok := r.verbs[name]; ok {
		return verb, true
	}
	if verb, ok := r.world.Verb(name); ok {
		return verb, true
	}
	reg := r.world.Registry()
	if reg == nil {
		return Verb{}, false
	}
	def, ok := reg.Step(name)
	if !ok {
		return Verb{}, false
	}
	return r.stepVerb(name, def), true
}

func (r *Rules) params(call *Call, verb Verb, raw map[string]string, checking bool) *params {
	return &params{r: r, call: call, verb: verb, raw: raw, checking: checking}
}

// Apply runs each reference in order and stops at the first error.
func (r *Rules) Apply(call *Call, refs []registry.EffectRef) error {
	for i, ref := range refs {
		verb, ok := r.verb(ref.Do)
		if !ok {
			return fmt.Errorf("rules: effect %d: unknown primitive %q", i, ref.Do)
		}
		if err := verb.Apply(call, r.params(call, verb, ref.Params, false)); err != nil {
			return fmt.Errorf("rules: effect %d (%s): %w", i, ref.Do, err)
		}
	}
	return nil
}

// Check asks each reference whether it could apply now and returns the first reason one could not.
func (r *Rules) Check(call *Call, refs []registry.EffectRef) (bool, kernel.Text) {
	for _, ref := range refs {
		verb, ok := r.verb(ref.Do)
		if !ok || verb.Check == nil {
			continue
		}
		if ok, reason := verb.Check(call, r.params(call, verb, ref.Params, true)); !ok {
			return false, reason
		}
	}
	return true, kernel.Text{}
}

// Impossible asks each reference whether its action is not worth offering for the call's target
// and choices, and returns the first one's reason.
func (r *Rules) Impossible(call *Call, refs []registry.EffectRef) (bool, kernel.Text) {
	for _, ref := range refs {
		verb, ok := r.verb(ref.Do)
		if !ok || verb.Impossible == nil {
			continue
		}
		if impossible, reason := verb.Impossible(call, r.params(call, verb, ref.Params, true)); impossible {
			return true, reason
		}
	}
	return false, kernel.Text{}
}

// Confirm returns the first question a reference asks before it applies, or an empty text.
func (r *Rules) Confirm(call *Call, refs []registry.EffectRef) kernel.Text {
	for _, ref := range refs {
		verb, ok := r.verb(ref.Do)
		if !ok || verb.Confirm == nil {
			continue
		}
		if question := verb.Confirm(call, r.params(call, verb, ref.Params, true)); question.ID != "" {
			return question
		}
	}
	return kernel.Text{}
}

// Details returns the label text each reference adds, in the order they are listed.
func (r *Rules) Details(call *Call, refs []registry.EffectRef) []string {
	var out []string
	for _, ref := range refs {
		verb, ok := r.verb(ref.Do)
		if !ok || verb.Detail == nil {
			continue
		}
		if text := verb.Detail(call, r.params(call, verb, ref.Params, true)); text != "" {
			out = append(out, text)
		}
	}
	return out
}

// Validate checks references against the verbs: unknown verbs, unknown or missing parameters,
// formulas that do not compile and malformed selectors. Every problem is reported, each naming path.
func (r *Rules) Validate(path string, refs []registry.EffectRef) error {
	var problems []error
	for i, ref := range refs {
		at := fmt.Sprintf("%s[%d]", path, i)
		verb, ok := r.verb(ref.Do)
		if !ok {
			problems = append(problems, fmt.Errorf("%s: unknown primitive %q", at, ref.Do))
			continue
		}
		problems = append(problems, validateRef(at, r.world.Registry(), verb, ref)...)
	}
	return errors.Join(problems...)
}

func validateRef(at string, reg *registry.Registry, verb Verb, ref registry.EffectRef) []error {
	var problems []error
	known := slices.Concat(verb.Params, verb.Optional)
	for _, name := range verb.Params {
		if _, ok := ref.Params[name]; !ok {
			problems = append(problems, fmt.Errorf("%s (%s): missing parameter %q", at, ref.Do, name))
		}
	}
	for _, name := range slices.Sorted(maps.Keys(ref.Params)) {
		if !slices.Contains(known, name) {
			problems = append(problems, fmt.Errorf("%s (%s): unknown parameter %q", at, ref.Do, name))
			continue
		}
		src := ref.Params[name]
		var err error
		switch verb.Kinds[name] {
		case KindEntities:
			_, err = ParseEntities(src)
		case KindChannels:
			_, err = ParseChannels(src)
		case KindExpr:
			err = validateFormula(reg, verb, src, nil)
		case KindText:
			if IsFormula(src) {
				err = validateFormula(reg, verb, formulaSource(src), expr.AsKind(reflect.String))
			}
		}
		if err != nil {
			problems = append(problems, fmt.Errorf("%s (%s).%s: %w", at, ref.Do, name, err))
		}
	}
	if verb.Verify != nil && len(problems) == 0 {
		if err := verb.Verify(ref.Params); err != nil {
			problems = append(problems, fmt.Errorf("%s (%s): %w", at, ref.Do, err))
		}
	}
	if verb.VerifyContent != nil && reg != nil && len(problems) == 0 {
		literals := make(map[string]string, len(ref.Params))
		for name, value := range ref.Params {
			if verb.Kinds[name] != KindText || !IsFormula(value) {
				literals[name] = value
			}
		}
		if err := verb.VerifyContent(reg, literals); err != nil {
			problems = append(problems, fmt.Errorf("%s (%s): %w", at, ref.Do, err))
		}
	}
	return problems
}

// validateFormula compiles a parameter's formula and refuses a read of roll where the verb has a
// Check, since checks must not draw from the stream.
func validateFormula(reg *registry.Registry, verb Verb, src string, option expr.Option) error {
	if reg == nil {
		return nil
	}
	var options []expr.Option
	if option != nil {
		options = append(options, option)
	}
	if _, err := reg.Compile(src, registry.EffectEnv{}, options...); err != nil {
		return err
	}
	if verb.Check == nil && verb.Confirm == nil && verb.Impossible == nil && verb.Detail == nil {
		return nil
	}
	reads, err := reg.ReadsVariable(src, "roll")
	if err != nil {
		return err
	}
	if reads {
		return errors.New("a primitive with a Check cannot read roll: checks must not draw from the RNG")
	}
	return nil
}

// ValidateContent checks every effect site, trigger and declared step in the world's content.
func (r *Rules) ValidateContent() error {
	reg := r.world.Registry()
	var problems []error
	for _, site := range reg.EffectSites() {
		if err := r.Validate(site.Path, site.Refs); err != nil {
			problems = append(problems, err)
		}
	}
	problems = append(problems, r.validateTriggers()...)
	problems = append(problems, r.validateSteps()...)
	if err := errors.Join(problems...); err != nil {
		return fmt.Errorf("rules: content names effects that do not exist or are malformed: %w", err)
	}
	return nil
}

// params is Params for one reference.
type params struct {
	r    *Rules
	call *Call
	verb Verb
	raw  map[string]string
	// checking is set while a check runs. A check must not change the world, so a formula that
	// reads roll is an error there rather than a draw from the stream.
	checking bool
	// base is the formula environment before roll, worked out the first time a formula runs.
	base *registry.EffectEnv
}

func (p *params) Has(name string) bool {
	_, ok := p.raw[name]
	return ok
}

func (p *params) source(name string, want Kind) (string, error) {
	if got := p.verb.Kinds[name]; got != want {
		return "", fmt.Errorf("parameter %q is not read that way", name)
	}
	src, ok := p.raw[name]
	if !ok {
		return "", fmt.Errorf("missing parameter %q", name)
	}
	return src, nil
}

func (p *params) eval(name, as string, option expr.Option) (any, error) {
	src, err := p.source(name, KindExpr)
	if err != nil {
		return nil, err
	}
	return p.run(name, src, as, option)
}

// run compiles (once per content) and runs a formula. A formula that reads roll draws a fresh one;
// one that does not leaves the stream alone.
func (p *params) run(name, src, as string, option expr.Option) (any, error) {
	r := p.r
	reg := r.world.Registry()
	if hash := reg.Hash(); r.formulasFor != hash {
		r.formulas, r.formulasFor = map[programKey]*formula{}, hash
	}
	key := programKey{src: src, as: as}
	prog, ok := r.formulas[key]
	if !ok {
		compiled, err := reg.Compile(src, registry.EffectEnv{}, option)
		if err != nil {
			return nil, fmt.Errorf("parameter %q: %w", name, err)
		}
		reads, err := reg.ReadsVariable(src, "roll")
		if err != nil {
			return nil, fmt.Errorf("parameter %q: %w", name, err)
		}
		prog = &formula{vm: compiled, usesRoll: reads}
		r.formulas[key] = prog
	}
	if prog.usesRoll && p.checking {
		return nil, fmt.Errorf("parameter %q: a check cannot read roll", name)
	}
	out, err := expr.Run(prog.vm, p.env(prog.usesRoll))
	if err != nil {
		return nil, fmt.Errorf("parameter %q: %w", name, err)
	}
	return out, nil
}

// env is the formula environment, drawing a fresh roll only when asked. The rest is worked out the
// first time and kept for the reference's other formulas.
func (p *params) env(withRoll bool) registry.EffectEnv {
	if p.base == nil {
		base := p.r.world.Env(p.call)
		p.base = &base
	}
	env := *p.base
	if withRoll {
		env.Roll = p.r.world.Stream(rollStream).Float64()
	}
	return env
}

func (p *params) Int(name string) (int, error) {
	out, err := p.eval(name, "int", expr.AsInt64())
	if err != nil {
		return 0, err
	}
	return int(out.(int64)), nil
}

func (p *params) Float(name string) (float64, error) {
	out, err := p.eval(name, "float", expr.AsFloat64())
	if err != nil {
		return 0, err
	}
	return out.(float64), nil
}

func (p *params) Bool(name string) (bool, error) {
	out, err := p.eval(name, "bool", expr.AsBool())
	if err != nil {
		return false, err
	}
	return out.(bool), nil
}

func (p *params) String(name string) (string, error) {
	src, err := p.source(name, KindText)
	if err != nil {
		return "", err
	}
	if !IsFormula(src) {
		return src, nil
	}
	out, err := p.run(name, formulaSource(src), "string", expr.AsKind(reflect.String))
	if err != nil {
		return "", err
	}
	return out.(string), nil
}

func (p *params) For(c timeline.Channel) Params {
	call := *p.call
	call.Target, call.TargetPart = c.Owner, 0
	if c.ID != c.Owner {
		call.TargetPart = c.ID
	}
	return &params{r: p.r, call: &call, verb: p.verb, raw: p.raw, checking: p.checking}
}

func (p *params) Entities(name string) ([]kernel.UID, error) {
	src, err := p.source(name, KindEntities)
	if err != nil {
		return nil, err
	}
	sel, err := ParseEntities(src)
	if err != nil {
		return nil, fmt.Errorf("parameter %q: %w", name, err)
	}
	return p.r.resolveEntities(sel, p.call)
}

func (p *params) Channels(name string) ([]timeline.Channel, error) {
	src, err := p.source(name, KindChannels)
	if err != nil {
		return nil, err
	}
	sel, err := ParseChannels(src)
	if err != nil {
		return nil, fmt.Errorf("parameter %q: %w", name, err)
	}
	return p.r.resolveChannels(sel, p.call)
}

// Formula runs one Expr bool against the call, as a trigger's condition is run.
func (r *Rules) Formula(call *Call, src string) (bool, error) {
	return r.params(call, Verb{}, map[string]string{"if": src}, false).Bool("if")
}

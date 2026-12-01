package effects

import (
	"errors"
	"fmt"
	"maps"
	"slices"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/store"
)

// Extras are the builtins rules may call beside the engine vocabulary: mechanics still in Go,
// each run by the function a package registers with RegisterExtra.
//
// TODO(C2-15): the engine's verbs replace these as each mechanic's task moves it to content.
var Extras = []rules.Extra{
	{
		Name: "sever", Mutates: true,
		Params: []rules.Param{{Name: "part", Kind: rules.ArgEntity}, {Name: "cause", Kind: rules.ArgName}},
		Doc:    "Takes the part off its body; the cause is worn or cut.",
	},
	{
		Name: "sense", Mutates: true, Params: []rules.Param{{Name: "agent", Kind: rules.ArgEntity}},
		Doc: "Lets the agent look around and remember what it sees.",
	},
	{
		Name: "believed_hostiles", Params: []rules.Param{{Name: "agent", Kind: rules.ArgEntity}},
		Doc: "The cells the agent believes hostiles near it stand in, by their UID.",
	},
	{
		Name: "held_cells", Params: []rules.Param{{Name: "agent", Kind: rules.ArgEntity}},
		Doc: "The cells other agents stand in.",
	},
	{Name: "has_cells", Doc: "Whether the world has cells yet, rather than positions alone."},
}

// ExtraFunc runs an extra for a rule. ctx is the effect's context, or one holding only the world
// and the agent for a picker.
type ExtraFunc func(ctx *Context, args []any) (any, error)

// Emitter publishes a rule's event as the game's event, from its parameters.
type Emitter func(ctx *Context, params map[string]any) error

// RegisterExtra gives the extra named name its Go function. Names are unique and come from Extras.
func RegisterExtra(w *gameworld.World, name string, fn ExtraFunc) error {
	st := stateOf(w)
	if !slices.ContainsFunc(Extras, func(e rules.Extra) bool { return e.Name == name }) {
		return fmt.Errorf("effects: %q is not one of the extras", name)
	}
	if _, dup := st.extras[name]; dup {
		return fmt.Errorf("effects: extra %q already registered", name)
	}
	st.extras[name] = fn
	return nil
}

// RegisterEmitter makes event, emitted by a rule, publish what emit returns.
//
// TODO(C2-15): events become content declarations the shell decodes, and emitters go.
func RegisterEmitter(w *gameworld.World, event string, emit Emitter) error {
	st := stateOf(w)
	if _, dup := st.emitters[event]; dup {
		return fmt.Errorf("effects: event %q already has an emitter", event)
	}
	st.emitters[event] = emit
	return nil
}

// Program is the world's content's rule modules, compiled the first time a rule runs after the
// content changes.
func Program(w *gameworld.World) (*rules.Program, error) {
	st := stateOf(w)
	if st.programFor != w.Content || st.program == nil && st.programErr == nil {
		st.program, st.programErr = rules.Compile(w.Content.Modules(), Extras)
		st.programFor = w.Content
	}
	return st.program, st.programErr
}

// CallRule runs a rule for an effect, a check when checking is set: a check's verbs refuse.
func CallRule(ctx *Context, checking bool, rule string, args []any, keywords map[string]any) (any, error) {
	program, err := Program(ctx.World)
	if err != nil {
		return nil, err
	}
	return program.Call(&host{ctx: ctx, st: stateOf(ctx.World), checking: checking}, rule, args, keywords)
}

// host is the game's world as rules see it.
type host struct {
	ctx      *Context
	st       *state
	checking bool
}

func (h *host) entity(uid kernel.UID) (ecs.Entity, bool) {
	e, ok := h.ctx.World.ByUID(uid)
	if !ok || !h.ctx.World.Alive(e) {
		return ecs.Entity{}, false
	}
	return e, true
}

// arkField reads and writes the fields rules use that still live in Ark components.
//
// TODO(C2-19): integrity and max_integrity become declared fields. TODO(C2-18): so does rest_place.
func (h *host) arkField(e ecs.Entity, field string) (get func() any, set func(any) error, ok bool) {
	w := h.ctx.World
	switch field {
	case "integrity", "max_integrity":
		parts := ecs.NewMap[comp.Part](w.ECS)
		if !parts.Has(e) {
			return func() any { return nil }, func(any) error { return fmt.Errorf("%s: not a part", field) }, true
		}
		part := parts.Get(e)
		value := &part.Integrity
		if field == "max_integrity" {
			value = &part.MaxIntegrity
		}
		return func() any { return int64(*value) }, func(v any) error {
			n, isInt := v.(int64)
			if !isInt {
				return fmt.Errorf("%s: want an int, got %T", field, v)
			}
			*value = int(n)
			return nil
		}, true
	case "rest_place":
		places := ecs.NewMap[comp.RestPlace](w.ECS)
		return func() any {
				if !places.Has(e) {
					return nil
				}
				return places.Get(e).At
			}, func(v any) error {
				cell, isCell := v.(kernel.Cell)
				if !isCell {
					return fmt.Errorf("%s: want a cell, got %T", field, v)
				}
				gameworld.Put(w, e, comp.RestPlace{At: cell})
				return nil
			}, true
	}
	return nil, nil, false
}

func (h *host) storeField(field string) (*store.Store, registry.FieldID, registry.Field, error) {
	s := h.ctx.World.Store()
	id, ok := s.Schema().FieldID(field)
	if !ok {
		return nil, 0, registry.Field{}, fmt.Errorf("no field %q", field)
	}
	return s, id, s.Schema().Field(id), nil
}

// Get is the entity's value of the field, or nil when it has none or is gone.
func (h *host) Get(uid kernel.UID, field string) (any, error) {
	e, alive := h.entity(uid)
	if !alive {
		return nil, nil
	}
	if get, _, ok := h.arkField(e, field); ok {
		return get(), nil
	}
	s, id, def, err := h.storeField(field)
	if err != nil || !s.HasField(uid, id) {
		return nil, err
	}
	switch def.Kind {
	case registry.KindInteger:
		v, _ := s.Int(uid, id)
		return v, nil
	case registry.KindNumber:
		v, _ := s.Number(uid, id)
		return v, nil
	case registry.KindFlag:
		return s.Flag(uid, id), nil
	case registry.KindString:
		v, _ := s.String(uid, id)
		return v, nil
	case registry.KindID:
		v, _ := s.ID(uid, id)
		return s.Schema().Name(v), nil
	case registry.KindCounter:
	}
	return nil, fmt.Errorf("get: %q is a %s field", field, def.Kind)
}

// Set changes the entity's field.
func (h *host) Set(uid kernel.UID, field string, value any) error {
	e, alive := h.entity(uid)
	if !alive {
		return fmt.Errorf("set: entity %d is gone", uid)
	}
	if _, set, ok := h.arkField(e, field); ok {
		return set(value)
	}
	s, id, def, err := h.storeField(field)
	if err != nil {
		return err
	}
	switch v := value.(type) {
	case int64:
		if def.Kind == registry.KindNumber {
			return s.SetNumber(uid, id, float64(v))
		}
		return s.SetInt(uid, id, v)
	case float64:
		return s.SetNumber(uid, id, v)
	case bool:
		return s.SetFlag(uid, id, v)
	case string:
		if def.Kind == registry.KindID {
			name, ok := s.Schema().NameID(v)
			if !ok {
				return fmt.Errorf("set: %q is not a name the content declares", v)
			}
			return s.SetID(uid, id, name)
		}
		return s.SetString(uid, id, v)
	}
	return fmt.Errorf("set: %q can't hold a %T", field, value)
}

// Add adds delta to an integer field.
func (h *host) Add(uid kernel.UID, field string, delta int64) (int64, error) {
	current, err := h.Get(uid, field)
	if err != nil {
		return 0, err
	}
	n, ok := current.(int64)
	if !ok {
		return 0, fmt.Errorf("add: entity %d has no integer %q", uid, field)
	}
	if err := h.Set(uid, field, n+delta); err != nil {
		return 0, err
	}
	after, err := h.Get(uid, field)
	if err != nil {
		return 0, err
	}
	return after.(int64), nil
}

func (h *host) relation(name string) (registry.RelationID, error) {
	id, ok := h.ctx.World.Store().Schema().RelationID(name)
	if !ok {
		return 0, fmt.Errorf("no relation %q", name)
	}
	return id, nil
}

// TargetOf is the entity the relation links uid to.
func (h *host) TargetOf(uid kernel.UID, relation string) (kernel.UID, bool, error) {
	id, err := h.relation(relation)
	if err != nil {
		return 0, false, err
	}
	target, ok := h.ctx.World.Store().Target(uid, id)
	return target, ok, nil
}

// SourcesOf lists the entities the relation links to uid.
func (h *host) SourcesOf(uid kernel.UID, relation string) ([]kernel.UID, error) {
	id, err := h.relation(relation)
	if err != nil {
		return nil, err
	}
	return slices.Clone(h.ctx.World.Store().Sources(uid, id)), nil
}

// Alive reports whether the entity exists.
func (h *host) Alive(uid kernel.UID) bool {
	_, alive := h.entity(uid)
	return alive
}

// Position is the cell the entity is in.
func (h *host) Position(uid kernel.UID) (kernel.Cell, bool) { return h.ctx.World.Space().Position(uid) }

// Space is the world's cells.
func (h *host) Space() *space.Space { return h.ctx.World.Space() }

// Nearest finds the nearest landmark giving the affordance named by tag: an entity with
// affordances that isn't a body.
//
// TODO(C2-20): affordances become a declared tag set, and this any entity carrying the tag.
func (h *host) Nearest(from kernel.Cell, tag string, radius int) (kernel.UID, bool, error) {
	w := h.ctx.World
	affordances, bodies := ecs.NewMap[comp.Affordance](w.ECS), ecs.NewMap[comp.Body](w.ECS)
	m := w.Space()
	best, found, bestDistance := kernel.UID(0), false, radius+1
	for _, uid := range m.Placed() {
		landmark, ok := w.ByUID(uid)
		if !ok || bodies.Has(landmark) || !affordances.Has(landmark) ||
			!slices.Contains(affordances.Get(landmark).Tags, api.ContentID(tag)) {
			continue
		}
		at, _ := m.Position(uid)
		if distance := space.CellDistance(from, at); distance < bestDistance {
			best, found, bestDistance = uid, true, distance
		}
	}
	return best, found, nil
}

// Delegate hands the agent to the controller.
func (h *host) Delegate(uid kernel.UID, controller string) error {
	e, alive := h.entity(uid)
	if !alive {
		return fmt.Errorf("delegate: entity %d is gone", uid)
	}
	return timeline.DelegateTo(h.ctx.World, e, controller)
}

// Emit publishes the event through its emitter.
func (h *host) Emit(event string, params map[string]any) error {
	emit, ok := h.st.emitters[event]
	if !ok {
		return fmt.Errorf("emit: no event %q", event)
	}
	return emit(h.ctx, params)
}

// Now is the current tick.
func (h *host) Now() int64 { return h.ctx.World.Now() }

// Stream is the named random stream.
func (h *host) Stream(name string) *kernel.Stream { return h.ctx.World.Stream(name) }

// Extra runs a registered extra.
func (h *host) Extra(name string, args []any) (any, error) {
	fn, ok := h.st.extras[name]
	if !ok {
		return nil, fmt.Errorf("%s: no package installed it", name)
	}
	return fn(h.ctx, args)
}

// Checking reports whether the rule only checks.
func (h *host) Checking() bool { return h.checking }

// EntityArg reads an extra's argument as a living entity.
func EntityArg(w *gameworld.World, args []any, index int) (ecs.Entity, error) {
	if index >= len(args) {
		return ecs.Entity{}, fmt.Errorf("argument %d: missing", index)
	}
	uid, ok := args[index].(kernel.UID)
	if !ok {
		return ecs.Entity{}, fmt.Errorf("argument %d: want an entity, got %T", index, args[index])
	}
	e, ok := w.ByUID(uid)
	if !ok {
		return ecs.Entity{}, fmt.Errorf("argument %d: entity %d is gone", index, uid)
	}
	return e, nil
}

func installRules(w *gameworld.World) error {
	return RegisterExtra(w, "has_cells", func(ctx *Context, _ []any) (any, error) {
		return ctx.World.Space().HasCells(), nil
	})
}

// stepPrimitive is the primitive for a step content declares, which runs its rule.
func stepPrimitive(name string, def content.StepDef) Primitive {
	kinds := map[content.StepKind]Kind{
		registry.StepChannels: KindChannels, registry.StepEntities: KindBodies, registry.StepText: KindText,
		registry.StepInt: KindExpr, registry.StepIntEach: KindExpr,
	}
	prim := Primitive{Name: name, Params: slices.Sorted(maps.Keys(def.Params)), Kinds: map[string]Kind{}}
	for param, kind := range def.Params {
		prim.Kinds[param] = kinds[kind]
	}
	prim.Apply = func(ctx *Context, p Params) error {
		keywords, err := stepArgs(ctx.World, def, p)
		if err != nil {
			return err
		}
		_, err = CallRule(ctx, false, def.Rule, nil, keywords)
		return err
	}
	refusal := func(rule string) func(ctx *Context, p Params) (bool, api.Text) {
		return func(ctx *Context, p Params) (bool, api.Text) {
			keywords, err := stepArgs(ctx.World, def, p)
			if err == nil {
				var reason any
				if reason, err = CallRule(ctx, true, rule, nil, keywords); err == nil {
					text, refused := reason.(string)
					return refused, api.Text{ID: api.ContentID(text)}
				}
			}
			ctx.World.Bus.Fail(fmt.Errorf("effects: %s: %w", name, err))
			return true, api.Text{}
		}
	}
	if def.Check != "" {
		check := refusal(def.Check)
		prim.Check = func(ctx *Context, p Params) (bool, api.Text) {
			refused, reason := check(ctx, p)
			return !refused, reason
		}
	}
	if def.Impossible != "" {
		prim.Impossible = refusal(def.Impossible)
	}
	return prim
}

// stepArgs reads a declared step's parameters for its rule.
func stepArgs(w *gameworld.World, def content.StepDef, p Params) (map[string]any, error) {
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
					uids[i] = w.UIDOf(c.Entity)
					channels[uids[i]] = c
				}
				keywords[name] = uids
			}
		case registry.StepEntities:
			var selected []ecs.Entity
			if selected, err = p.Bodies(name); err == nil {
				uids := make([]kernel.UID, len(selected))
				for i, e := range selected {
					uids[i] = w.UIDOf(e)
				}
				keywords[name] = uids
			}
		case registry.StepText:
			keywords[name], err = p.String(name)
		case registry.StepInt:
			keywords[name], err = p.Int(name)
		case registry.StepIntEach:
			keywords[name] = rules.Func(func(args []any) (any, error) {
				uid, _ := args[0].(kernel.UID)
				c, ok := channels[uid]
				if len(args) != 1 || !ok {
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

// primitive finds the Go primitive or the content's declared step named name.
func primitive(w *gameworld.World, st *state, name string) (Primitive, bool) {
	if prim, ok := st.primitives[name]; ok {
		return prim, true
	}
	if w.Content == nil {
		return Primitive{}, false
	}
	def, ok := w.Content.Step(name)
	if !ok {
		return Primitive{}, false
	}
	return stepPrimitive(name, def), true
}

// validateSteps checks that the declared steps compile, name rules that exist, and don't shadow a
// Go primitive.
func validateSteps(w *gameworld.World) []error {
	program, err := Program(w)
	if err != nil {
		return []error{err}
	}
	st := stateOf(w)
	var problems []error
	for _, name := range w.Content.StepNames() {
		def, _ := w.Content.Step(name)
		if _, taken := st.primitives[name]; taken {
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

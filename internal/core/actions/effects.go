package actions

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/anatomy"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/comp"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/inventory"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
	enginetimeline "github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// triggerSystem names the bus subscriber that runs content triggers.
const triggerSystem = "rules.triggers"

// interrupted is the reason given when a verb cancels an action.
const interrupted api.ContentID = "text.effects.interrupted"

// EffectContext is what one of the game's Go primitives acts on: rules.Call, with the game's
// entities.
//
// TODO(C2-20): the game's primitives move to content and take rules.Call, and this goes.
type EffectContext struct {
	World *gameworld.World
	// Source is the acting body, or zero.
	Source ecs.Entity
	// SourcePart is the part acting for the body when a trigger it carries fired, or zero.
	SourcePart ecs.Entity
	// Used lists the channels the action occupies.
	Used       []timeline.Channel
	Target     ecs.Entity
	TargetPart ecs.Entity
	Dir        *api.Dir
	// Choices are the action's chosen values, such as "type": "type.soak".
	Choices map[string]string
	// Action is the action being worked out, or empty when something else caused the effect.
	Action api.ContentID
}

// EffectParams gives a primitive its parameters, evaluated against its context.
type EffectParams interface {
	// Has reports whether the reference gave the parameter.
	Has(name string) bool
	Int(name string) (int, error)
	Float(name string) (float64, error)
	Bool(name string) (bool, error)
	// String is a literal, or the result of a text formula ("= <formula>").
	String(name string) (string, error)
	// Bodies is an entity selector, sorted by UID.
	Bodies(name string) ([]ecs.Entity, error)
	// Channels is a channel selector, sorted by UID.
	Channels(name string) ([]timeline.Channel, error)
	// For returns the same parameters evaluated for one channel: its body is the target and, when
	// the channel is a part, so is the part.
	For(c timeline.Channel) EffectParams
}

// Primitive is one of the game's verbs still written in Go, as rules.Verb is with the game's
// entities.
type Primitive struct {
	Name     string
	Params   []string
	Optional []string
	// Kinds says how each parameter is read; a parameter not listed is an Expr.
	Kinds         map[string]rules.Kind
	Verify        func(raw map[string]string) error
	VerifyContent func(reg *content.Registry, raw map[string]string) error
	Apply         func(ctx *EffectContext, p EffectParams) error
	Check         func(ctx *EffectContext, p EffectParams) (ok bool, reason api.Text)
	Impossible    func(ctx *EffectContext, p EffectParams) (impossible bool, reason api.Text)
	Confirm       func(ctx *EffectContext, p EffectParams) api.Text
	Detail        func(ctx *EffectContext, p EffectParams) string
}

// ExtraFunc runs an extra for a rule. ctx is the effect's context, or one holding only the world
// and the agent for a picker.
type ExtraFunc func(ctx *EffectContext, args []any) (any, error)

// Emitter completes a rule's event, decoded into its api type, and publishes it.
//
// TODO(C2-19): the log lines emitters write move to content, and emitters go.
type Emitter func(ctx *EffectContext, e api.Event) error

// Extras are the builtins rules may call beside the engine vocabulary: mechanics still in Go,
// each run by the function a package registers with RegisterExtra.
//
// TODO(C2-20): the engine's verbs replace these as each mechanic's task moves it to content.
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
	{
		Name: "percept", Params: []rules.Param{{Name: "agent", Kind: rules.ArgEntity}},
		Doc: "What the agent perceives: tick, sight radius and depth, own and seen fields, seen entities and cells.",
	},
	{
		Name: "thing_of", Params: []rules.Param{{Name: "entity", Kind: rules.ArgEntity}},
		Doc: "Whether a seen entity is a body, carries affordances, is dead, and what it gives now.",
	},
	{
		Name: "ground_level", Params: []rules.Param{{Name: "depth", Kind: rules.ArgInt}},
		Doc: "The decay level of the ground at a depth, or None without a geography.",
	},
	{
		Name: "learn", Mutates: true, Params: []rules.Param{
			{Name: "agent", Kind: rules.ArgEntity}, {Name: "subject", Kind: rules.ArgEntity},
			{Name: "claim", Kind: rules.ArgAny}, {Name: "value", Kind: rules.ArgAny},
			{Name: "origin", Kind: rules.ArgAny}, {Name: "confidence", Kind: rules.ArgAny},
		},
		Doc: "Has the agent believe a claim about an entity.",
	},
	{
		Name: "learn_cell", Mutates: true, Params: []rules.Param{
			{Name: "agent", Kind: rules.ArgEntity}, {Name: "cell", Kind: rules.ArgCell},
			{Name: "claim", Kind: rules.ArgAny}, {Name: "value", Kind: rules.ArgAny},
			{Name: "origin", Kind: rules.ArgAny}, {Name: "confidence", Kind: rules.ArgAny},
		},
		Doc: "Has the agent believe a claim about a cell.",
	},
	{
		Name: "cell_value", Params: []rules.Param{{Name: "cell", Kind: rules.ArgCell}},
		Doc: "A cell written as a fact's value.",
	},
	{Name: "has_cells", Doc: "Whether the world has cells yet, rather than positions alone."},
	{Name: "day", Doc: "The current day, counting from 1."},
	{
		Name: "export_schedule",
		Doc:  "The calendar's export schedule: the first day, then the least and the most days between exports.",
	},
	{Name: "next_export_day", Doc: "The day of the next export, or 0 before the first is scheduled."},
	{
		Name: "set_next_export_day", Mutates: true, Params: []rules.Param{{Name: "day", Kind: rules.ArgInt}},
		Doc: "Schedules the next export on the day.",
	},
	{Name: "begin_export", Mutates: true, Doc: "Begins an export today, which regenerates the deep."},
}

// effectState is the world's rules and the game's own primitives, hooks and extras.
type effectState struct {
	rules      *rules.Rules
	primitives map[string]rules.Verb
	hostile    func(w *gameworld.World, a, b ecs.Entity) bool
	extras     map[string]ExtraFunc
	emitters   map[string]Emitter
	// storeRunning is set while store events run their triggers, so the writes those make queue
	// behind the rest rather than running first.
	storeRunning bool
}

func effectsOf(w *gameworld.World) *effectState {
	res := ecs.NewResource[effectState](w.ECS)
	if res.Has() {
		return res.Get()
	}
	st := &effectState{
		primitives: map[string]rules.Verb{},
		extras:     map[string]ExtraFunc{},
		emitters:   map[string]Emitter{},
		hostile:    func(*gameworld.World, ecs.Entity, ecs.Entity) bool { return false },
	}
	st.rules = rules.New(effectWorld{w: w, st: st})
	res.Add(st)
	return st
}

// Rules is the world's rule runtime.
func Rules(w *gameworld.World) *rules.Rules { return effectsOf(w).rules }

// InstallEffects registers the events the timing verbs and knowledge publish and the has_cells
// extra, and subscribes the trigger runner.
func InstallEffects(w *gameworld.World) error {
	st := effectsOf(w)
	for _, register := range []func(*api.Codec) error{
		api.RegisterEvent[api.ChannelsLocked],
		api.RegisterEvent[api.ActionsInterrupted],
		api.RegisterEvent[api.ChannelsDelayed],
		api.RegisterEvent[api.ChannelsReadied],
		api.RegisterEvent[api.FactLearned],
		api.RegisterEvent[api.FactNoticed],
		api.RegisterEvent[api.Spawned],
		api.RegisterEvent[api.Despawned],
		api.RegisterEvent[api.TagExpired],
		api.RegisterEvent[api.Changed],
	} {
		if err := register(w.Codec); err != nil {
			return err
		}
	}
	err := RegisterExtra(w, "has_cells", func(ctx *EffectContext, _ []any) (any, error) {
		return ctx.World.Space().HasCells(), nil
	})
	if err != nil {
		return err
	}
	// One subscriber to every event, after each kind's own subscribers: the kinds content's
	// triggers name change when content is swapped.
	w.Bus.SubscribeAll(triggerSystem, func(w *gameworld.World, e api.Event) {
		if err := storeTriggers(w, st); err != nil {
			w.Bus.Fail(err)
			return
		}
		if err := st.rules.Handle(e); err != nil {
			w.Bus.Fail(err)
		}
	})
	w.Queue(true)
	return nil
}

var storeKinds = []string{api.SpawnedKind, api.DespawnedKind, api.TagExpiredKind, api.ChangedKind}

// storeTriggers runs the triggers on the events the store has queued, in the order of its writes.
// They never reach the bus, so a world being built floods neither the bus nor what Game.Apply
// returns. The store keeps queuing only while content has a trigger on one of its events.
func storeTriggers(w *gameworld.World, st *effectState) error {
	if st.storeRunning {
		return nil
	}
	if !w.Queuing() {
		w.Queue(slices.ContainsFunc(storeKinds, st.rules.Listens))
		return nil
	}
	st.storeRunning = true
	defer func() { st.storeRunning = false }()
	handled := 0
	for events := w.TakeEvents(); len(events) > 0; events = w.TakeEvents() {
		for _, e := range events {
			declared, ok := e.(kernel.Declared)
			if !ok || !st.rules.Listens(declared.Kind) {
				continue
			}
			if handled++; handled > kernel.MaxCascade {
				return fmt.Errorf("actions: store event cascade exceeded %d events (next was %q)",
					kernel.MaxCascade, declared.Kind)
			}
			decoded, err := w.Codec.DecodeDeclared(declared)
			if err != nil {
				return err
			}
			if err := st.rules.Handle(decoded); err != nil {
				return err
			}
		}
	}
	w.Queue(slices.ContainsFunc(storeKinds, st.rules.Listens))
	return nil
}

// RegisterPrimitive makes p available to content by name. Names are unique.
//
// TODO(C2-20): each primitive moves to content as a library rule, and this goes.
func RegisterPrimitive(w *gameworld.World, p Primitive) error {
	if p.Name == "" || p.Apply == nil {
		return errors.New("actions: a primitive needs a name and an Apply function")
	}
	st := effectsOf(w)
	if _, dup := st.primitives[p.Name]; dup || slices.Contains(st.rules.EngineVerbs(), p.Name) {
		return fmt.Errorf("actions: primitive %q already registered", p.Name)
	}
	seen := map[string]bool{}
	for _, name := range slices.Concat(p.Params, p.Optional) {
		if seen[name] {
			return fmt.Errorf("actions: primitive %q lists parameter %q twice", p.Name, name)
		}
		seen[name] = true
	}
	for name := range p.Kinds {
		if !seen[name] {
			return fmt.Errorf("actions: primitive %q gives a kind to unknown parameter %q", p.Name, name)
		}
	}
	st.primitives[p.Name] = verbOf(w, p)
	return nil
}

// verbOf is the primitive as the rules run it.
func verbOf(w *gameworld.World, p Primitive) rules.Verb {
	verb := rules.Verb{Name: p.Name, Params: p.Params, Optional: p.Optional, Kinds: p.Kinds, Verify: p.Verify}
	if p.VerifyContent != nil {
		verb.VerifyContent = p.VerifyContent
	}
	verb.Apply = func(call *rules.Call, params rules.Params) error {
		return p.Apply(contextOf(w, call), gameParams{params, w})
	}
	if p.Check != nil {
		verb.Check = func(call *rules.Call, params rules.Params) (bool, kernel.Text) {
			return p.Check(contextOf(w, call), gameParams{params, w})
		}
	}
	if p.Impossible != nil {
		verb.Impossible = func(call *rules.Call, params rules.Params) (bool, kernel.Text) {
			return p.Impossible(contextOf(w, call), gameParams{params, w})
		}
	}
	if p.Confirm != nil {
		verb.Confirm = func(call *rules.Call, params rules.Params) kernel.Text {
			return p.Confirm(contextOf(w, call), gameParams{params, w})
		}
	}
	if p.Detail != nil {
		verb.Detail = func(call *rules.Call, params rules.Params) string {
			return p.Detail(contextOf(w, call), gameParams{params, w})
		}
	}
	return verb
}

func entityOf(w *gameworld.World, uid kernel.UID) ecs.Entity {
	if uid == 0 {
		return ecs.Entity{}
	}
	e, _ := w.ByUID(uid)
	return e
}

// contextOf is the call with the game's entities.
func contextOf(w *gameworld.World, call *rules.Call) *EffectContext {
	ctx := &EffectContext{
		World: w, Source: entityOf(w, call.Source), SourcePart: entityOf(w, call.SourcePart),
		Target: entityOf(w, call.Target), TargetPart: entityOf(w, call.TargetPart),
		Dir: call.Dir, Choices: call.Choices, Action: call.Action,
	}
	if len(call.Used) > 0 {
		ctx.Used = make([]timeline.Channel, len(call.Used))
		for i, c := range call.Used {
			ctx.Used[i] = gameChannel(w, c)
		}
	}
	return ctx
}

// callOf is the context as the rules take it.
func callOf(ctx *EffectContext) *rules.Call {
	w := ctx.World
	call := &rules.Call{
		Source: w.UIDOf(ctx.Source), SourcePart: w.UIDOf(ctx.SourcePart),
		Target: w.UIDOf(ctx.Target), TargetPart: w.UIDOf(ctx.TargetPart),
		Dir: ctx.Dir, Choices: ctx.Choices, Action: ctx.Action,
	}
	if len(ctx.Used) > 0 {
		call.Used = make([]enginetimeline.Channel, len(ctx.Used))
		for i, c := range ctx.Used {
			call.Used[i] = engineChannel(w, c)
		}
	}
	return call
}

func gameChannel(w *gameworld.World, c enginetimeline.Channel) timeline.Channel {
	channel := timeline.Channel{Entity: entityOf(w, c.ID), Tags: c.Tags}
	if c.ID != c.Owner {
		channel.Body = entityOf(w, c.Owner)
	}
	return channel
}

func engineChannel(w *gameworld.World, c timeline.Channel) enginetimeline.Channel {
	owner := c.Body
	if owner.IsZero() {
		owner = c.Entity
	}
	return enginetimeline.Channel{ID: w.UIDOf(c.Entity), Owner: w.UIDOf(owner), Tags: c.Tags}
}

// gameParams is rules.Params with the game's entities.
type gameParams struct {
	rules.Params
	w *gameworld.World
}

func (p gameParams) Bodies(name string) ([]ecs.Entity, error) {
	uids, err := p.Entities(name)
	if err != nil {
		return nil, err
	}
	out := make([]ecs.Entity, len(uids))
	for i, uid := range uids {
		out[i] = entityOf(p.w, uid)
	}
	return out, nil
}

func (p gameParams) Channels(name string) ([]timeline.Channel, error) {
	channels, err := p.Params.Channels(name)
	if err != nil {
		return nil, err
	}
	return gameChannels(p.w, channels), nil
}

func (p gameParams) For(c timeline.Channel) EffectParams {
	return gameParams{p.Params.For(engineChannel(p.w, c)), p.w}
}

// ApplyEffects runs each effect in order and stops at the first error.
func ApplyEffects(ctx *EffectContext, refs []content.EffectRef) error {
	if err := Rules(ctx.World).Apply(callOf(ctx), refs); err != nil {
		return err
	}
	return storeTriggers(ctx.World, effectsOf(ctx.World))
}

// CheckEffects asks each effect whether it could apply right now and returns the first reason it
// could not.
func CheckEffects(ctx *EffectContext, refs []content.EffectRef) (bool, api.Text) {
	return Rules(ctx.World).Check(callOf(ctx), refs)
}

// ImpossibleEffects asks each effect whether its action is not worth offering for the context's
// target and choices, and returns the first effect's reason.
func ImpossibleEffects(ctx *EffectContext, refs []content.EffectRef) (bool, api.Text) {
	return Rules(ctx.World).Impossible(callOf(ctx), refs)
}

// ConfirmEffects returns the first question an effect asks before it applies, or an empty text.
func ConfirmEffects(ctx *EffectContext, refs []content.EffectRef) api.Text {
	return Rules(ctx.World).Confirm(callOf(ctx), refs)
}

// EffectDetails returns the label text each effect adds, in the order the effects are listed.
func EffectDetails(ctx *EffectContext, refs []content.EffectRef) []string {
	return Rules(ctx.World).Details(callOf(ctx), refs)
}

// ValidateEffects checks effect references; every problem is reported, each naming path.
func ValidateEffects(w *gameworld.World, path string, refs []content.EffectRef) error {
	return Rules(w).Validate(path, refs)
}

// ValidateEffectContent checks every effect site, trigger and declared step in the world's
// content.
func ValidateEffectContent(w *gameworld.World) error { return Rules(w).ValidateContent() }

// ResolveBodies resolves an entity selector for the context.
func ResolveBodies(ctx *EffectContext, sel rules.EntitySelector) ([]ecs.Entity, error) {
	uids, err := Rules(ctx.World).Entities(sel, callOf(ctx))
	if err != nil {
		return nil, err
	}
	out := make([]ecs.Entity, len(uids))
	for i, uid := range uids {
		out[i] = entityOf(ctx.World, uid)
	}
	return out, nil
}

// ResolveChannels resolves a channel selector for the context.
func ResolveChannels(ctx *EffectContext, sel rules.ChannelSelector) ([]timeline.Channel, error) {
	channels, err := Rules(ctx.World).Channels(sel, callOf(ctx))
	if err != nil {
		return nil, err
	}
	return gameChannels(ctx.World, channels), nil
}

func gameChannels(w *gameworld.World, channels []enginetimeline.Channel) []timeline.Channel {
	out := make([]timeline.Channel, len(channels))
	for i, c := range channels {
		out[i] = gameChannel(w, c)
	}
	return out
}

// SetHostile replaces the test for whether a is hostile to b. The default is that nobody is
// hostile; combat sets it from factions.
func SetHostile(w *gameworld.World, fn func(w *gameworld.World, a, b ecs.Entity) bool) {
	effectsOf(w).hostile = fn
}

// Hostile reports whether a is hostile to b, as the world's hostility hook says.
func Hostile(w *gameworld.World, a, b ecs.Entity) bool { return effectsOf(w).hostile(w, a, b) }

// WindingUp lists the pending actions that use the channel, so taking the channel away can cancel
// them.
func WindingUp(w *gameworld.World, c timeline.Channel) []timeline.PendingID {
	uid := w.UIDOf(c.Entity)
	body := c.Body
	if body.IsZero() {
		body = c.Entity
	}
	var out []timeline.PendingID
	for _, id := range timeline.PendingOf(w, w.UIDOf(body)) {
		if uses(w, id, uid) {
			out = append(out, id)
		}
	}
	return out
}

func uses(w *gameworld.World, pending timeline.PendingID, channel kernel.UID) bool {
	p, landing, _ := timeline.Get(w, pending)
	return p.Channel == channel || (landing != nil && slices.Contains(landing.Channels, channel))
}

// BodyEnvOf is what a formula sees of a body and one of its parts: their records and facts. An
// entity that is gone, zero or has no such component reads as an empty record.
func BodyEnvOf(w *gameworld.World, body, part ecs.Entity) content.BodyEnv {
	env := content.BodyEnv{
		Template: content.EmptyRecord(), Part: content.EmptyRecord(), Material: content.EmptyRecord(),
	}
	if w.Alive(body) {
		if w.UIDOf(body) != 0 {
			env.Template, _ = w.Content.Record(w.TemplateOf(body))
		}
		env.WindingUp = len(timeline.PendingOf(w, w.UIDOf(body))) > 0
		if statuses := ecs.NewMap[comp.Statuses](w.ECS); statuses.Has(body) {
			for _, entry := range statuses.Get(body).Active {
				env.Statuses = append(env.Statuses, string(entry.Status))
			}
		}
		grafts := ecs.NewMap[comp.Graft](w.ECS)
		for _, attached := range anatomy.Parts(w, body) {
			if grafts.Has(attached) {
				env.Grafts++
			}
		}
	}
	if w.Alive(part) {
		if parts := ecs.NewMap[comp.Part](w.ECS); parts.Has(part) {
			data := parts.Get(part)
			env.Part, _ = w.Content.Record(data.Template)
			env.Material, _ = w.Content.Record(data.Material)
			env.Integrity, env.MaxIntegrity = data.Integrity, data.MaxIntegrity
			env.Graft = ecs.NewMap[comp.Graft](w.ECS).Has(part)
			env.Locked = timeline.Locked(w, timeline.Channel{Entity: part, Body: body})
		}
	}
	return env
}

// ChosenRecords reads each choice's value as the record it names. A value that names no record,
// such as a direction, is a record with just that ID.
func ChosenRecords(w *gameworld.World, choices map[string]string) map[string]content.Record {
	out := make(map[string]content.Record, len(choices))
	for name, value := range choices {
		out[name], _ = w.Content.Record(api.ContentID(value))
	}
	return out
}

// effectEnv works out everything in the formula environment except roll.
func effectEnv(ctx *EffectContext) content.EffectEnv {
	w := ctx.World
	env := content.EffectEnv{Now: w.Now(), Chosen: ChosenRecords(w, ctx.Choices)}
	// Absent or malformed means no fall.
	env.Cells, _ = strconv.Atoi(ctx.Choices["cells"])
	env.Source = BodyEnvOf(w, ctx.Source, timeline.FirstPart(ctx.Used))
	env.Target = BodyEnvOf(w, ctx.Target, ctx.TargetPart)
	env.Inventory = inventory.Usable(w, ctx.Source, ctx.Target)
	a, sourcePlaced := w.Position(ctx.Source)
	b, targetPlaced := w.Position(ctx.Target)
	if w.Alive(ctx.Source) && w.Alive(ctx.Target) && sourcePlaced && targetPlaced {
		env.Distance = space.Distance(a.Hex, b.Hex)
		env.Height = b.Depth - a.Depth
	}
	return env
}

// KnownIDs checks that each parameter of raw named in known is an ID its lookup finds. The error
// names the parameter as the kind of record, so name ID parameters after what they refer to.
func KnownIDs(raw map[string]string, known map[string]func(api.ContentID) bool) error {
	var problems []error
	for _, name := range slices.Sorted(maps.Keys(known)) {
		value, ok := raw[name]
		if ok && !known[name](api.ContentID(value)) {
			problems = append(problems, fmt.Errorf("unknown %s %q", name, value))
		}
	}
	return errors.Join(problems...)
}

// Known adapts a registry lookup, such as reg.Item, for [KnownIDs].
func Known[T any](lookup func(api.ContentID) (T, bool)) func(api.ContentID) bool {
	return func(id api.ContentID) bool {
		_, ok := lookup(id)
		return ok
	}
}

// effectWorld is the game's world as the rules reach it.
type effectWorld struct {
	w  *gameworld.World
	st *effectState
}

func (e effectWorld) Registry() *registry.Registry            { return e.w.Content }
func (e effectWorld) Timeline() *enginetimeline.Timeline      { return e.w.Time }
func (e effectWorld) Stream(name string) *kernel.Stream       { return e.w.Stream(name) }
func (e effectWorld) Fail(err error)                          { e.w.Bus.Fail(err) }
func (e effectWorld) Extras() []rules.Extra                   { return Extras }
func (e effectWorld) Env(call *rules.Call) registry.EffectEnv { return effectEnv(contextOf(e.w, call)) }

func (e effectWorld) Emit(event kernel.Event) {
	if declared, ok := event.(kernel.Declared); ok {
		decoded, err := e.w.Codec.DecodeDeclared(declared)
		if err != nil {
			e.w.Bus.Fail(err)
			return
		}
		event = decoded
	}
	e.w.Bus.Publish(event)
}

func (e effectWorld) Alive(id kernel.UID) bool {
	entity, ok := e.w.ByUID(id)
	return ok && e.w.Alive(entity)
}

func (e effectWorld) IsAgent(id kernel.UID) bool {
	entity, ok := e.w.ByUID(id)
	return ok && ecs.NewMap[comp.Actor](e.w.ECS).Has(entity)
}

func (e effectWorld) Uses(pending enginetimeline.PendingID, channel kernel.UID) bool {
	return uses(e.w, pending, channel)
}

func (e effectWorld) Interrupt(pending enginetimeline.PendingID) {
	timeline.Cancel(e.w, pending, interrupted)
}

// InSight lists the bodies (entities on the timeline with a position) standing in a cell the
// viewer sees by the content's selector sight, the viewer itself included.
func (e effectWorld) InSight(viewer kernel.UID) ([]kernel.UID, error) {
	w := e.w
	m := w.Space()
	body := entityOf(w, viewer)
	from, placed := w.Position(body)
	if !w.Alive(body) || !placed || !m.HasCells() {
		return nil, nil
	}
	id := w.Content.Combat().SelectorSight
	sight, err := m.Sight(id)
	if err != nil {
		return nil, fmt.Errorf("effects: sight: %w", err)
	}
	cells, err := m.Visible(from, id)
	if err != nil {
		return nil, fmt.Errorf("effects: sight: %w", err)
	}
	seen := make(map[api.Cell]bool, len(cells))
	for _, cell := range cells {
		seen[cell] = true
	}
	actors := ecs.NewMap[comp.Actor](w.ECS)
	var out []kernel.UID
	for uid := range m.Within(from, sight.Radius, sight.Depth) {
		entity, ok := w.ByUID(uid)
		if at, _ := m.Position(uid); ok && actors.Has(entity) && seen[at] {
			out = append(out, uid)
		}
	}
	return out, nil
}

func (e effectWorld) Hostile(a, b kernel.UID) bool {
	return e.st.hostile(e.w, entityOf(e.w, a), entityOf(e.w, b))
}

func (e effectWorld) TemplateTags(id kernel.UID) []string {
	return BodyEnvOf(e.w, entityOf(e.w, id), ecs.Entity{}).Template.Tags
}

// Carries reports whether the entity is something the trigger's owner applies to: a template's
// entity, a part made of the material, a body under the status or a holder of the item.
func (e effectWorld) Carries(id kernel.UID, site registry.TriggerSite) bool {
	w := e.w
	entity := entityOf(w, id)
	switch site.Owner {
	case content.OwnerTemplate:
		return w.TemplateOf(entity) == site.OwnerID
	case content.OwnerMaterial:
		parts := ecs.NewMap[comp.Part](w.ECS)
		return parts.Has(entity) && parts.Get(entity).Material == site.OwnerID
	case content.OwnerStatus:
		statuses := ecs.NewMap[comp.Statuses](w.ECS)
		return statuses.Has(entity) &&
			slices.ContainsFunc(statuses.Get(entity).Active, func(entry comp.StatusEntry) bool {
				return entry.Status == site.OwnerID
			})
	case content.OwnerItem:
		inventories := ecs.NewMap[comp.Inventory](w.ECS)
		return inventories.Has(entity) &&
			slices.ContainsFunc(inventories.Get(entity).Stacks, func(stack comp.ItemStack) bool {
				return stack.Item == site.OwnerID && stack.Count > 0
			})
	}
	return false
}

func (e effectWorld) Related(id kernel.UID) []kernel.UID {
	parts := anatomy.Parts(e.w, entityOf(e.w, id))
	out := make([]kernel.UID, len(parts))
	for i, part := range parts {
		out[i] = e.w.UIDOf(part)
	}
	return out
}

func (e effectWorld) RelatedTo(id kernel.UID) (kernel.UID, bool) {
	part, ok := e.w.ByUID(id)
	if !ok {
		return 0, false
	}
	body, ok := e.w.Target(part, e.w.Lib().PartOf)
	if !ok {
		return 0, false
	}
	return e.w.UIDOf(body), true
}

// CarriesFor reports whether the part carries the trigger itself: a graft carries its piece's.
func (e effectWorld) CarriesFor(related kernel.UID, site registry.TriggerSite) bool {
	if site.Owner != content.OwnerItem {
		return false
	}
	grafts := ecs.NewMap[comp.Graft](e.w.ECS)
	part := entityOf(e.w, related)
	return grafts.Has(part) && grafts.Get(part).Piece == site.OwnerID
}

func (e effectWorld) KnownEvent(kind string) bool { return e.w.Codec.HasEvent(kind) }

func (e effectWorld) Verb(name string) (rules.Verb, bool) {
	verb, ok := e.st.primitives[name]
	return verb, ok
}

func (e effectWorld) Host(call *rules.Call, checking bool) rules.Host {
	return &host{ctx: contextOf(e.w, call), st: e.st, checking: checking}
}

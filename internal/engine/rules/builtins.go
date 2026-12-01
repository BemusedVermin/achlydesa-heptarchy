package rules

import (
	"errors"
	"fmt"
	"math"

	"go.starlark.net/starlark"
	"go.starlark.net/starlarkstruct"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

// hostKey is the thread-local slot that holds the call's Host.
const hostKey = "rules.host"

var stepKinds = map[space.StepKind]string{
	space.StepLevel: "level", space.StepUp: "up", space.StepDown: "down", space.StepDrop: "drop",
}

// builtins makes the predeclared names every module sees: the vocabulary, then the host's extras.
func builtins(extras []Extra) (starlark.StringDict, error) {
	predeclared := starlark.StringDict{}
	for _, entry := range Vocabulary {
		predeclared[entry.Name] = starlark.NewBuiltin(entry.Name, func(
			thread *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple,
		) (starlark.Value, error) {
			host, err := hostFor(thread, entry.Name, entry.Kind == VerbEntry || entry.Draws)
			if err != nil {
				return nil, err
			}
			bound, keywords, err := bind(entry.Name, entry.Params, entry.Keywords, args, kwargs)
			if err != nil {
				return nil, err
			}
			return entry.call(host, bound, keywords)
		})
	}
	for _, extra := range extras {
		if _, taken := predeclared[extra.Name]; taken {
			return nil, fmt.Errorf("rules: extra %q has the name of a vocabulary entry or another extra", extra.Name)
		}
		predeclared[extra.Name] = starlark.NewBuiltin(extra.Name, func(
			thread *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple,
		) (starlark.Value, error) {
			host, err := hostFor(thread, extra.Name, extra.Mutates)
			if err != nil {
				return nil, err
			}
			bound, _, err := bind(extra.Name, extra.Params, false, args, kwargs)
			if err != nil {
				return nil, err
			}
			goArgs := make([]any, len(bound))
			for i, arg := range bound {
				if arg == nil {
					continue
				}
				if goArgs[i], err = fromValue(arg); err != nil {
					return nil, err
				}
			}
			result, err := host.Extra(extra.Name, goArgs)
			if err != nil {
				return nil, err
			}
			return toValue(result)
		})
	}
	return predeclared, nil
}

func hostFor(thread *starlark.Thread, name string, mutates bool) (Host, error) {
	host, ok := thread.Local(hostKey).(Host)
	if !ok {
		return nil, fmt.Errorf("%s: no world while a module loads", name)
	}
	if mutates && host.Checking() {
		return nil, fmt.Errorf("%s: a check must not change the world", name)
	}
	return host, nil
}

// bind puts the arguments in parameter order, nil for an optional one left out, and returns the
// keyword arguments no parameter takes when the entry takes any.
func bind(
	name string, params []Param, keywords bool, args starlark.Tuple, kwargs []starlark.Tuple,
) ([]starlark.Value, map[string]any, error) {
	if len(args) > len(params) {
		return nil, nil, fmt.Errorf("%s: takes at most %d arguments, got %d", name, len(params), len(args))
	}
	bound := make([]starlark.Value, len(params))
	copy(bound, args)
	var extra map[string]any
	for _, kwarg := range kwargs {
		key := string(kwarg[0].(starlark.String))
		index := -1
		for i, p := range params {
			if p.Name == key {
				index = i
			}
		}
		switch {
		case index >= 0 && bound[index] != nil:
			return nil, nil, fmt.Errorf("%s: %s given twice", name, key)
		case index >= 0:
			bound[index] = kwarg[1]
		case keywords:
			value, err := fromValue(kwarg[1])
			if err != nil {
				return nil, nil, fmt.Errorf("%s: %s: %w", name, key, err)
			}
			if extra == nil {
				extra = map[string]any{}
			}
			extra[key] = value
		default:
			return nil, nil, fmt.Errorf("%s: no parameter %s", name, key)
		}
	}
	for i, p := range params {
		if bound[i] == starlark.None && p.Optional {
			bound[i] = nil
		}
		if bound[i] == nil && !p.Optional {
			return nil, nil, fmt.Errorf("%s: missing %s", name, p.Name)
		}
	}
	return bound, extra, nil
}

func entityOrNone(uid kernel.UID, ok bool) starlark.Value {
	if !ok {
		return starlark.None
	}
	return Entity(uid)
}

func callSet(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	field, err := asString(args[1], "field")
	if err != nil {
		return nil, err
	}
	value, err := fromValue(args[2])
	if err != nil {
		return nil, err
	}
	return starlark.None, host.Set(entity, field, value)
}

func callAdd(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	field, err := asString(args[1], "field")
	if err != nil {
		return nil, err
	}
	delta, err := asInt(args[2], "delta")
	if err != nil {
		return nil, err
	}
	value, err := host.Add(entity, field, delta)
	if err != nil {
		return nil, err
	}
	return starlark.MakeInt64(value), nil
}

func callDelegate(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	controller, err := asString(args[1], "controller")
	if err != nil {
		return nil, err
	}
	return starlark.None, host.Delegate(entity, controller)
}

func callEmit(host Host, args []starlark.Value, params map[string]any) (starlark.Value, error) {
	event, err := asString(args[0], "event")
	if err != nil {
		return nil, err
	}
	return starlark.None, host.Emit(event, params)
}

func asEntities(value starlark.Value, name string) ([]kernel.UID, error) {
	list, ok := value.(starlark.Indexable)
	if !ok {
		return nil, fmt.Errorf("%s: want a list of entities, got %s", name, value.Type())
	}
	out := make([]kernel.UID, list.Len())
	for i := range list.Len() {
		entity, ok := list.Index(i).(Entity)
		if !ok {
			return nil, fmt.Errorf("%s: want a list of entities, got a %s in it", name, list.Index(i).Type())
		}
		out[i] = kernel.UID(entity)
	}
	return out, nil
}

// asFlag reads an optional bool parameter, which is false when left out.
func asFlag(value starlark.Value, name string) (bool, error) {
	if value == nil {
		return false, nil
	}
	flag, ok := value.(starlark.Bool)
	if !ok {
		return false, fmt.Errorf("%s: want a bool, got %s", name, value.Type())
	}
	return bool(flag), nil
}

func channelsAndInt(args []starlark.Value, name string) ([]kernel.UID, int64, error) {
	channels, err := asEntities(args[0], "channels")
	if err != nil {
		return nil, 0, err
	}
	n, err := asInt(args[1], name)
	return channels, n, err
}

func callOccupy(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	channels, ticks, err := channelsAndInt(args, "ticks")
	if err != nil {
		return nil, err
	}
	locked, err := asFlag(args[2], "locked")
	if err != nil {
		return nil, err
	}
	return starlark.None, host.Occupy(channels, ticks, locked)
}

func callExtend(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	channels, ticks, err := channelsAndInt(args, "ticks")
	if err != nil {
		return nil, err
	}
	return starlark.None, host.Extend(channels, ticks)
}

func callRelease(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	channels, count, err := channelsAndInt(args, "count")
	if err != nil {
		return nil, err
	}
	if count > math.MaxInt32 {
		return nil, fmt.Errorf("count: %d is out of range", count)
	}
	return starlark.None, host.Release(channels, int(count))
}

func callCancelActions(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	if args[1] != nil {
		when, err := asFlag(args[1], "when")
		if err != nil {
			return nil, err
		}
		if !when {
			return starlark.None, nil
		}
	}
	return starlark.None, host.CancelActions(entity)
}

func callGet(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	field, err := asString(args[1], "field")
	if err != nil {
		return nil, err
	}
	value, err := host.Get(entity, field)
	if err != nil {
		return nil, err
	}
	return toValue(value)
}

func callTargetOf(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	relation, err := asString(args[1], "relation")
	if err != nil {
		return nil, err
	}
	target, ok, err := host.TargetOf(entity, relation)
	if err != nil {
		return nil, err
	}
	return entityOrNone(target, ok), nil
}

func callSourcesOf(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	relation, err := asString(args[1], "relation")
	if err != nil {
		return nil, err
	}
	sources, err := host.SourcesOf(entity, relation)
	if err != nil {
		return nil, err
	}
	return toValue(sources)
}

func callAlive(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	return starlark.Bool(host.Alive(entity)), nil
}

func callPosition(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	entity, err := asEntity(args[0])
	if err != nil {
		return nil, err
	}
	at, ok := host.Position(entity)
	if !ok {
		return starlark.None, nil
	}
	return Cell(at), nil
}

func callDistance(_ Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	from, err := asCell(args[0], "from")
	if err != nil {
		return nil, err
	}
	to, err := asCell(args[1], "to")
	if err != nil {
		return nil, err
	}
	return starlark.MakeInt(space.CellDistance(from, to)), nil
}

func callStepTo(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	from, err := asCell(args[0], "cell")
	if err != nil {
		return nil, err
	}
	dir, err := asInt(args[1], "dir")
	if err != nil {
		return nil, err
	}
	if dir < 0 || dir >= kernel.DirCount {
		return nil, fmt.Errorf("dir: %d is not a direction", dir)
	}
	move, err := asString(args[2], "move")
	if err != nil {
		return nil, err
	}
	step, refusal, err := host.Space().Step(from, kernel.Dir(dir), kernel.ContentID(move))
	if err != nil {
		return nil, err
	}
	if refusal.Refused() {
		return starlark.None, nil
	}
	return starlarkstruct.FromStringDict(starlark.String("step"), starlark.StringDict{
		"to":   Cell(step.To.Cell),
		"kind": starlark.String(stepKinds[step.Kind]),
		"drop": starlark.MakeInt(step.Fall),
	}), nil
}

func callNearest(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	from, err := asCell(args[0], "cell")
	if err != nil {
		return nil, err
	}
	tag, err := asString(args[1], "tag")
	if err != nil {
		return nil, err
	}
	radius, err := asIntBounded(args[2], "radius")
	if err != nil {
		return nil, err
	}
	found, ok, err := host.Nearest(from, tag, radius)
	if err != nil {
		return nil, err
	}
	return entityOrNone(found, ok), nil
}

func callNow(host Host, _ []starlark.Value, _ map[string]any) (starlark.Value, error) {
	return starlark.MakeInt64(host.Now()), nil
}

func callRandom(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	stream, err := asString(args[0], "stream")
	if err != nil {
		return nil, err
	}
	return starlark.Float(host.Stream(stream).Float64()), nil
}

func callRandomInt(host Host, args []starlark.Value, _ map[string]any) (starlark.Value, error) {
	stream, err := asString(args[0], "stream")
	if err != nil {
		return nil, err
	}
	n, err := asIntBounded(args[1], "n")
	if err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, errors.New("n: must be positive")
	}
	return starlark.MakeInt(host.Stream(stream).IntN(n)), nil
}

package rules

import (
	"fmt"
	"maps"
	"math"
	"slices"

	"go.starlark.net/starlark"
	"go.starlark.net/syntax"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// Entity holds an entity's UID for a rule; entities compare and sort by UID.
type Entity kernel.UID

// String shows the UID.
func (e Entity) String() string        { return fmt.Sprintf("entity(%d)", uint64(e)) }
// Type is "entity".
func (e Entity) Type() string          { return "entity" }
// Freeze does nothing: an entity is a value.
func (e Entity) Freeze()               {}
// Truth is always true.
func (e Entity) Truth() starlark.Bool  { return starlark.True }
// Hash lets an entity key a dict.
func (e Entity) Hash() (uint32, error) { return uint32(e) ^ uint32(uint64(e)>>32), nil }

// CompareSameType orders entities by UID.
func (e Entity) CompareSameType(op syntax.Token, other starlark.Value, _ int) (bool, error) {
	return threeway(op, compareUint(uint64(e), uint64(other.(Entity)))), nil
}

// Cell holds a cell for a rule, with the attributes q, r and depth. Cells hash, so they may key a dict.
type Cell kernel.Cell

// String shows q, r and depth.
func (c Cell) String() string {
	return fmt.Sprintf("cell(%d, %d, %d)", c.Hex.Q, c.Hex.R, c.Depth)
}
// Type is "cell".
func (c Cell) Type() string         { return "cell" }
// Freeze does nothing: a cell is a value.
func (c Cell) Freeze()              {}
// Truth is always true.
func (c Cell) Truth() starlark.Bool { return starlark.True }
// Hash lets a cell key a dict.
func (c Cell) Hash() (uint32, error) {
	return uint32(c.Hex.Q)*73856093 ^ uint32(c.Hex.R)*19349663 ^ uint32(c.Depth)*83492791, nil
}

// Attr reads q, r or depth.
func (c Cell) Attr(name string) (starlark.Value, error) {
	switch name {
	case "q":
		return starlark.MakeInt(c.Hex.Q), nil
	case "r":
		return starlark.MakeInt(c.Hex.R), nil
	case "depth":
		return starlark.MakeInt(c.Depth), nil
	}
	return nil, nil
}

// AttrNames lists the cell's attributes.
func (c Cell) AttrNames() []string { return []string{"depth", "q", "r"} }

// CompareSameType says whether two cells are the same; cells have no order.
func (c Cell) CompareSameType(op syntax.Token, other starlark.Value, _ int) (bool, error) {
	switch op {
	case syntax.EQL:
		return c == other.(Cell), nil
	case syntax.NEQ:
		return c != other.(Cell), nil
	default:
		return false, fmt.Errorf("cells have no order (%s)", op)
	}
}

func compareUint(a, b uint64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func threeway(op syntax.Token, cmp int) bool {
	switch op {
	case syntax.EQL:
		return cmp == 0
	case syntax.NEQ:
		return cmp != 0
	case syntax.LE:
		return cmp <= 0
	case syntax.LT:
		return cmp < 0
	case syntax.GE:
		return cmp >= 0
	default:
		return cmp > 0
	}
}

// Func is a Go function passed to a rule as an argument, such as a formula worked out per entity.
type Func func(args []any) (any, error)

// toValue converts a Go value for a rule: nil, bool, int, int64, float64, string, kernel.UID,
// kernel.Cell, a slice of UIDs or of any of these, a map with string keys, or a Func.
func toValue(value any) (starlark.Value, error) {
	switch v := value.(type) {
	case nil:
		return starlark.None, nil
	case starlark.Value:
		return v, nil
	case bool:
		return starlark.Bool(v), nil
	case int:
		return starlark.MakeInt(v), nil
	case int64:
		return starlark.MakeInt64(v), nil
	case float64:
		return starlark.Float(v), nil
	case string:
		return starlark.String(v), nil
	case kernel.UID:
		return Entity(v), nil
	case kernel.Cell:
		return Cell(v), nil
	case []kernel.UID:
		list := make([]starlark.Value, len(v))
		for i, uid := range v {
			list[i] = Entity(uid)
		}
		return starlark.NewList(list), nil
	case []any:
		list := make([]starlark.Value, len(v))
		for i, item := range v {
			converted, err := toValue(item)
			if err != nil {
				return nil, err
			}
			list[i] = converted
		}
		return starlark.NewList(list), nil
	case map[string]any:
		dict := starlark.NewDict(len(v))
		for _, key := range slices.Sorted(maps.Keys(v)) {
			converted, err := toValue(v[key])
			if err != nil {
				return nil, err
			}
			if err := dict.SetKey(starlark.String(key), converted); err != nil {
				return nil, err
			}
		}
		return dict, nil
	case Func:
		return starlark.NewBuiltin("func", func(
			_ *starlark.Thread, _ *starlark.Builtin, args starlark.Tuple, _ []starlark.Tuple,
		) (starlark.Value, error) {
			goArgs := make([]any, len(args))
			for i, arg := range args {
				converted, err := fromValue(arg)
				if err != nil {
					return nil, err
				}
				goArgs[i] = converted
			}
			result, err := v(goArgs)
			if err != nil {
				return nil, err
			}
			return toValue(result)
		}), nil
	}
	return nil, fmt.Errorf("rules: no rule value for %T", value)
}

// fromValue converts a rule's value for Go: None to nil, ints to int64, floats to float64, an
// entity to kernel.UID, a cell to kernel.Cell, lists and tuples to []any and dicts with string
// keys to map[string]any.
func fromValue(value starlark.Value) (any, error) {
	switch v := value.(type) {
	case starlark.NoneType:
		return nil, nil
	case starlark.Bool:
		return bool(v), nil
	case starlark.Int:
		n, ok := v.Int64()
		if !ok {
			return nil, fmt.Errorf("%s is too large", v)
		}
		return n, nil
	case starlark.Float:
		return float64(v), nil
	case starlark.String:
		return string(v), nil
	case Entity:
		return kernel.UID(v), nil
	case Cell:
		return kernel.Cell(v), nil
	case starlark.Indexable:
		list := make([]any, v.Len())
		for i := range v.Len() {
			converted, err := fromValue(v.Index(i))
			if err != nil {
				return nil, err
			}
			list[i] = converted
		}
		return list, nil
	case *starlark.Dict:
		out := make(map[string]any, v.Len())
		for _, item := range v.Items() {
			key, ok := item[0].(starlark.String)
			if !ok {
				return nil, fmt.Errorf("a dict key is %s, not a string", item[0].Type())
			}
			converted, err := fromValue(item[1])
			if err != nil {
				return nil, err
			}
			out[string(key)] = converted
		}
		return out, nil
	}
	return nil, fmt.Errorf("a rule gave a %s, which the engine can't hold", value.Type())
}

func asEntity(value starlark.Value) (kernel.UID, error) {
	entity, ok := value.(Entity)
	if !ok {
		return 0, fmt.Errorf("entity: want an entity, got %s", value.Type())
	}
	return kernel.UID(entity), nil
}

func asCell(value starlark.Value, name string) (kernel.Cell, error) {
	cell, ok := value.(Cell)
	if !ok {
		return kernel.Cell{}, fmt.Errorf("%s: want a cell, got %s", name, value.Type())
	}
	return kernel.Cell(cell), nil
}

func asString(value starlark.Value, name string) (string, error) {
	text, ok := value.(starlark.String)
	if !ok {
		return "", fmt.Errorf("%s: want a string, got %s", name, value.Type())
	}
	return string(text), nil
}

func asInt(value starlark.Value, name string) (int64, error) {
	var n int64
	if err := starlark.AsInt(value, &n); err != nil {
		return 0, fmt.Errorf("%s: want an int, got %s", name, value.Type())
	}
	return n, nil
}

func asIntBounded(value starlark.Value, name string) (int, error) {
	n, err := asInt(value, name)
	if err != nil {
		return 0, err
	}
	if n < math.MinInt32 || n > math.MaxInt32 {
		return 0, fmt.Errorf("%s: %d is out of range", name, n)
	}
	return int(n), nil
}

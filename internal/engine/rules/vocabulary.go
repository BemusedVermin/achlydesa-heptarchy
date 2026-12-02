package rules

//go:generate go run ./vocabdoc ../../../docs/engine-vocabulary.md

import (
	"fmt"
	"strings"

	"go.starlark.net/starlark"
)

// EntryKind says whether a vocabulary entry changes the world.
type EntryKind string

// The kinds of entry.
const (
	// VerbEntry entries change state, so a rule that only checks may not call them.
	VerbEntry EntryKind = "verb"
	// QueryEntry entries only read.
	QueryEntry EntryKind = "query"
)

// ArgKind is the kind of value a parameter takes, which the load-time check holds literals to.
type ArgKind string

// The kinds of argument.
const (
	ArgEntity ArgKind = "entity"
	// ArgEntities is a list of entities, such as the channels a step's channels parameter passes.
	ArgEntities ArgKind = "entities"
	ArgBool     ArgKind = "bool"
	ArgCell     ArgKind = "cell"
	ArgInt      ArgKind = "int"
	ArgNumber   ArgKind = "number"
	// ArgName is a string naming something content declares: a field, relation, tag, stream,
	// event, controller or content ID.
	ArgName ArgKind = "name"
	// ArgDir is one of the six horizontal directions, 0 to 5.
	ArgDir ArgKind = "dir"
	ArgAny ArgKind = "any"
	// ArgEvent names an event kind, which is not a content ID even when it is shaped like one.
	ArgEvent ArgKind = "event"
	// ArgStream names a random stream, which is not a content ID even when it is shaped like one.
	ArgStream ArgKind = "stream"
)

// Param is one parameter of a vocabulary entry.
type Param struct {
	Name     string
	Kind     ArgKind
	Optional bool
}

// Entry is one verb or query a rule may call.
type Entry struct {
	Name   string
	Kind   EntryKind
	Params []Param
	// Keywords says the entry takes any further keyword arguments.
	Keywords bool
	// Draws says the entry advances a random stream, so a check may not call it either.
	Draws   bool
	Returns string
	Doc     string
	call    func(host Host, args []starlark.Value, keywords map[string]any) (starlark.Value, error)
}

// Extra is a builtin the host supplies beside the vocabulary, run through [Host.Extra].
type Extra struct {
	Name   string
	Params []Param
	// Mutates says the builtin changes the world, so a check may not call it.
	Mutates bool
	Doc     string
}

// MaxSteps is how many Starlark steps one rule call may take before it is stopped. It is a guard
// against a rule that never ends, not a tuning number.
const MaxSteps = 1_000_000

// Vocabulary is every verb and query the engine gives rules, in the order the reference lists them.
var Vocabulary = []Entry{
	{
		Name:    "set",
		Kind:    VerbEntry,
		Params:  []Param{{"entity", ArgEntity, false}, {"field", ArgName, false}, {"value", ArgAny, false}},
		Returns: "None",
		Doc:     "Sets the entity's field.",
		call:    callSet,
	},
	{
		Name:    "add",
		Kind:    VerbEntry,
		Params:  []Param{{"entity", ArgEntity, false}, {"field", ArgName, false}, {"delta", ArgInt, false}},
		Returns: "int",
		Doc:     "Adds delta to an integer field and returns the new value, clamped to the field's bounds.",
		call:    callAdd,
	},
	{
		Name:    "delegate",
		Kind:    VerbEntry,
		Params:  []Param{{"entity", ArgEntity, false}, {"controller", ArgName, false}},
		Returns: "None",
		Doc:     "Hands the agent to another controller until it resumes.",
		call:    callDelegate,
	},
	{
		Name: "emit", Kind: VerbEntry, Params: []Param{{"event", ArgEvent, false}}, Keywords: true,
		Returns: "None", Doc: "Emits an event with the keyword arguments as its parameters.", call: callEmit,
	},
	{
		Name: "occupy",
		Kind: VerbEntry,
		Params: []Param{
			{"channels", ArgEntities, false}, {"ticks", ArgInt, false}, {"locked", ArgBool, true},
		},
		Returns: "None",
		Doc:     "Cancels what the channels were winding up and keeps them busy ticks longer, held by a lock when locked is True.",
		call:    callOccupy,
	},
	{
		Name:    "extend",
		Kind:    VerbEntry,
		Params:  []Param{{"channels", ArgEntities, false}, {"ticks", ArgInt, false}},
		Returns: "None",
		Doc:     "Pushes the channels' busy time back by ticks.",
		call:    callExtend,
	},
	{
		Name:    "release",
		Kind:    VerbEntry,
		Params:  []Param{{"channels", ArgEntities, false}, {"count", ArgInt, false}},
		Returns: "None",
		Doc:     "Frees up to count of the busy channels that aren't winding anything up.",
		call:    callRelease,
	},
	{
		Name:    "cancel_actions",
		Kind:    VerbEntry,
		Params:  []Param{{"entity", ArgEntity, false}, {"when", ArgBool, true}},
		Returns: "None",
		Doc:     "Cancels every action the entity has pending, unless when is False.",
		call:    callCancelActions,
	},
	{
		Name: "get", Kind: QueryEntry, Params: []Param{{"entity", ArgEntity, false}, {"field", ArgName, false}},
		Returns: "value or None", Doc: "The entity's value of the field, or None when it has none.", call: callGet,
	},
	{
		Name:    "target_of",
		Kind:    QueryEntry,
		Params:  []Param{{"entity", ArgEntity, false}, {"relation", ArgName, false}},
		Returns: "entity or None",
		Doc:     "The entity the relation links this one to.",
		call:    callTargetOf,
	},
	{
		Name:    "sources_of",
		Kind:    QueryEntry,
		Params:  []Param{{"entity", ArgEntity, false}, {"relation", ArgName, false}},
		Returns: "[entity]",
		Doc:     "The entities whose relation links them to this one, in UID order.",
		call:    callSourcesOf,
	},
	{
		Name: "alive", Kind: QueryEntry, Params: []Param{{"entity", ArgEntity, false}},
		Returns: "bool", Doc: "Whether the entity still exists.", call: callAlive,
	},
	{
		Name: "position", Kind: QueryEntry, Params: []Param{{"entity", ArgEntity, false}},
		Returns: "cell or None", Doc: "The cell the entity is in.", call: callPosition,
	},
	{
		Name: "distance", Kind: QueryEntry, Params: []Param{{"from", ArgCell, false}, {"to", ArgCell, false}},
		Returns: "int", Doc: "Hexes between two cells, plus their difference in depth.", call: callDistance,
	},
	{
		Name:    "step_to",
		Kind:    QueryEntry,
		Params:  []Param{{"cell", ArgCell, false}, {"dir", ArgDir, false}, {"move", ArgName, false}},
		Returns: "step or None",
		Doc:     "Where one step from the cell in the direction leads under the move profile: `step.to`, `step.kind` (`level`, `up`, `down` or `drop`) and `step.drop`, the cells fallen. None when the move refuses it.",
		call:    callStepTo,
	},
	{
		Name:    "nearest",
		Kind:    QueryEntry,
		Params:  []Param{{"cell", ArgCell, false}, {"tag", ArgName, false}, {"radius", ArgInt, false}},
		Returns: "entity or None",
		Doc:     "The placed entity carrying the tag nearest the cell within radius hexes, the lowest UID among equals.",
		call:    callNearest,
	},
	{Name: "now", Kind: QueryEntry, Returns: "int", Doc: "The current tick.", call: callNow},
	{
		Name:    "random",
		Kind:    QueryEntry,
		Draws:   true,
		Params:  []Param{{"stream", ArgStream, false}},
		Returns: "float",
		Doc:     "A draw in [0, 1) from the named stream: the only randomness a rule has.",
		call:    callRandom,
	},
	{
		Name:    "random_int",
		Kind:    QueryEntry,
		Draws:   true,
		Params:  []Param{{"stream", ArgStream, false}, {"n", ArgInt, false}},
		Returns: "int",
		Doc:     "A draw in [0, n) from the named stream.",
		call:    callRandomInt,
	},
}

// Signature is the entry as a rule calls it, such as `add(entity, field, delta) -> int`.
func (e Entry) Signature() string {
	return signature(e.Name, e.Params, e.Keywords) + " -> " + e.Returns
}

func signature(name string, params []Param, keywords bool) string {
	names := make([]string, 0, len(params)+1)
	for _, p := range params {
		if p.Optional {
			names = append(names, p.Name+"=None")
		} else {
			names = append(names, p.Name)
		}
	}
	if keywords {
		names = append(names, "**params")
	}
	return fmt.Sprintf("%s(%s)", name, strings.Join(names, ", "))
}

// Reference is the engine vocabulary's reference page, in Markdown.
func Reference() string {
	var out strings.Builder
	out.WriteString("<!-- Generated by `go generate ./internal/engine/rules` from vocabulary.go. Do not edit. -->\n\n")
	out.WriteString("# The engine vocabulary\n\n")
	out.WriteString("These are the only verbs and queries a rule may call. Rules are Starlark modules beside each ")
	out.WriteString("content set's CUE; the content guide says how to write one.\n\n")
	fmt.Fprintf(
		&out,
		"- A rule call that takes more than %d Starlark steps is stopped with an error naming its file and line.\n",
		MaxSteps,
	)
	out.WriteString(
		"- A rule holds no state: globals are frozen once a module loads, and a function may not assign to one.\n",
	)
	out.WriteString("- Randomness comes only from `random` and `random_int`, each drawing from a named stream.\n")
	out.WriteString("- A rule that only checks may call no verb, nor draw from a stream.\n")
	out.WriteString(
		"- Each call's arity, and the kind of each literal argument, are checked when the module loads.\n\n",
	)
	out.WriteString(
		"Values: an entity, a cell (`cell.q`, `cell.r`, `cell.depth`), a direction (0 to 5), ints, floats, ",
	)
	out.WriteString("strings, bools, lists and None.\n")
	for _, kind := range []EntryKind{VerbEntry, QueryEntry} {
		title := map[EntryKind]string{VerbEntry: "Verbs (they change state)", QueryEntry: "Queries (they only read)"}[kind]
		fmt.Fprintf(&out, "\n## %s\n\n| Call | What it does |\n| --- | --- |\n", title)
		for _, entry := range Vocabulary {
			if entry.Kind == kind {
				fmt.Fprintf(&out, "| `%s` | %s |\n", entry.Signature(), entry.Doc)
			}
		}
	}
	return out.String()
}

package registry

import (
	"slices"
)

// EventParamKind says what one parameter of a declared event holds.
type EventParamKind string

// The kinds of event parameter.
const (
	ParamEntity   EventParamKind = "entity"
	ParamEntities EventParamKind = "entities"
	ParamInt      EventParamKind = "int"
	ParamFlag     EventParamKind = "flag"
	ParamString   EventParamKind = "string"
	ParamID       EventParamKind = "id"
	ParamIDs      EventParamKind = "ids"
	ParamCell     EventParamKind = "cell"
	// ParamText is player-facing text: a text ID and its arguments.
	ParamText EventParamKind = "text"
	// ParamFact is one fact a knower holds.
	ParamFact EventParamKind = "fact"
	// ParamChoices maps each of an action's choices to the record chosen.
	ParamChoices EventParamKind = "choices"
)

// EventParamKinds lists every kind of event parameter.
func EventParamKinds() []EventParamKind {
	return []EventParamKind{
		ParamEntity, ParamEntities, ParamInt, ParamFlag, ParamString, ParamID, ParamIDs, ParamCell,
		ParamText, ParamFact, ParamChoices,
	}
}

// EventDef declares one kind of event: what it is called and the parameters it carries.
type EventDef struct {
	Params map[string]EventParamKind `json:"params,omitempty"`
}

// Event returns the declared event of the given kind.
func (r *Registry) Event(kind string) (EventDef, bool) {
	def, ok := r.bundle.Events[kind]
	return def, ok
}

// EventKinds lists every declared event's kind in order.
func (r *Registry) EventKinds() []string { return sortedKeys(r.bundle.Events) }

func (r *Registry) checkEvents() []error {
	p := r.problems()
	for _, kind := range sortedKeys(r.bundle.Events) {
		for _, param := range sortedKeys(r.bundle.Events[kind].Params) {
			if got := r.bundle.Events[kind].Params[param]; !slices.Contains(EventParamKinds(), got) {
				p.addf("events[%q].params.%s: unknown kind %q", kind, param, got)
			}
		}
	}
	return p.errs
}

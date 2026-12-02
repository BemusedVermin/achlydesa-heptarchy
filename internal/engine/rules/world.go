package rules

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// World is the game's world as verbs, selectors and triggers reach it. The game supplies it for
// what the engine doesn't own yet.
type World interface {
	Registry() *registry.Registry
	Timeline() *timeline.Timeline
	Stream(name string) *kernel.Stream
	// Emit passes an event on to the game, which decodes it by kind.
	Emit(e kernel.Event)
	// Fail records an error met where none can be returned, such as in a check.
	Fail(err error)
	Alive(id kernel.UID) bool
	// IsAgent reports whether the entity decides on the timeline, so its channels may be taken.
	IsAgent(id kernel.UID) bool
	// Uses reports whether the pending action occupies the channel.
	Uses(pending timeline.PendingID, channel kernel.UID) bool
	// Interrupt cancels a pending action because a verb took its channel or stopped it.
	Interrupt(pending timeline.PendingID)
	// InSight lists, in UID order, the agents a viewer sees, the viewer itself included; none when
	// the viewer is gone or unplaced.
	InSight(viewer kernel.UID) ([]kernel.UID, error)
	Hostile(a, b kernel.UID) bool
	// TemplateTags are the tags of the record the entity was spawned from.
	TemplateTags(id kernel.UID) []string
	// Env is the formula environment for the call, without roll.
	Env(call *Call) registry.EffectEnv
	// Carries reports whether the entity is one the trigger's owner applies to.
	Carries(id kernel.UID, site registry.TriggerSite) bool
	// Related lists, in UID order, the entities related to id by the channel relation.
	Related(id kernel.UID) []kernel.UID
	// RelatedTo is the entity id is related to by the channel relation.
	RelatedTo(id kernel.UID) (kernel.UID, bool)
	// CarriesFor reports whether a related entity carries the trigger itself, so it answers for the
	// entity it is related to.
	CarriesFor(related kernel.UID, site registry.TriggerSite) bool
	// KnownEvent reports whether a trigger may listen for the kind.
	KnownEvent(kind string) bool
	// Verb is one of the game's own verbs, still written in Go.
	//
	// TODO(C2-20): the game's verbs move to content, and this goes.
	Verb(name string) (Verb, bool)
	// Host is the world as a rule called for the call sees it.
	Host(call *Call, checking bool) Host
	// Extras are the builtins rules may call beside the vocabulary.
	Extras() []Extra
}

package rules

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// triggerIndex is the content's triggers grouped by the event kind they listen for, in the order
// content lists them. It is built once per content.
type triggerIndex struct {
	reg    *registry.Registry
	byKind map[string][]registry.TriggerSite
}

func (r *Rules) index() *triggerIndex {
	reg := r.world.Registry()
	if r.triggers != nil && r.triggers.reg == reg {
		return r.triggers
	}
	index := &triggerIndex{reg: reg, byKind: map[string][]registry.TriggerSite{}}
	for _, site := range reg.TriggerSites() {
		index.byKind[site.Trigger.On] = append(index.byKind[site.Trigger.On], site)
	}
	r.triggers = index
	return index
}

// Listens reports whether any trigger listens for the kind of event.
func (r *Rules) Listens(kind string) bool { return len(r.index().byKind[kind]) > 0 }

// validateTriggers checks that every trigger listens for an event the world knows.
func (r *Rules) validateTriggers() []error {
	var problems []error
	for _, site := range r.world.Registry().TriggerSites() {
		if site.Trigger.On != "" && !r.world.KnownEvent(site.Trigger.On) {
			problems = append(problems, fmt.Errorf("%s.on: unknown event kind %q", site.Path, site.Trigger.On))
		}
	}
	return problems
}

// firing is one trigger that matched, and the entity it matched through.
type firing struct {
	carrier kernel.UID
	site    registry.TriggerSite
	// order is the site's place in the index, for a stable order among one carrier's triggers.
	order int
	// related says the carrier is related to the subject through the channel relation, and carries
	// the trigger for it.
	related bool
}

// Handle runs the triggers that listen for e. Matches fire in UID order of the entity that carries
// them, then in the order content lists them. An event no trigger names costs one lookup.
func (r *Rules) Handle(e kernel.Event) error {
	sites := r.index().byKind[e.EventKind()]
	if len(sites) == 0 {
		return nil
	}
	var choices map[string]string
	if withParams, ok := e.(kernel.Params); ok {
		choices = withParams.Params()
	}
	for _, site := range sites {
		if site.Owner != registry.OwnerWorld {
			continue
		}
		if err := r.fire(&Call{Choices: choices}, site.Trigger); err != nil {
			return fmt.Errorf("effects: trigger %s: %w", site.Path, err)
		}
	}
	subjected, ok := e.(kernel.Subjected)
	if !ok {
		return nil
	}
	w := r.world
	subjects := subjected.Subjects()
	var firings []firing
	for order, site := range sites {
		if site.Owner == registry.OwnerWorld {
			continue
		}
		for _, id := range roleUIDs(subjects, site.Trigger.Role) {
			if !w.Alive(id) {
				continue
			}
			if w.Carries(id, site) {
				firings = append(firings, firing{carrier: id, site: site, order: order})
			}
			if site.Trigger.Role == registry.RoleSource || site.Trigger.Role == registry.RoleTarget {
				for _, related := range w.Related(id) {
					if w.CarriesFor(related, site) {
						firings = append(firings, firing{carrier: related, site: site, order: order, related: true})
					}
				}
			}
		}
	}
	slices.SortFunc(firings, func(a, b firing) int {
		return cmp.Or(cmp.Compare(a.carrier, b.carrier), cmp.Compare(a.order, b.order))
	})
	for _, f := range firings {
		call := &Call{
			Source: subjects[kernel.SubjectSource], Target: subjects[kernel.SubjectTarget],
			TargetPart: subjects[kernel.SubjectPart], Choices: choices,
		}
		if f.related && f.site.Trigger.Role == registry.RoleSource {
			call.SourcePart = f.carrier
		}
		if err := r.fire(call, f.site.Trigger); err != nil {
			return fmt.Errorf("effects: trigger %s: %w", f.site.Path, err)
		}
	}
	return nil
}

func (r *Rules) fire(call *Call, trigger registry.Trigger) error {
	if trigger.If != "" {
		holds, err := r.Formula(call, trigger.If)
		if err != nil {
			return err
		}
		if !holds {
			return nil
		}
	}
	return r.Apply(call, trigger.Do)
}

// roleUIDs lists the subjects a trigger of the role could apply to, in UID order.
func roleUIDs(subjects map[string]kernel.UID, role registry.TriggerRole) []kernel.UID {
	var uids []kernel.UID
	if role == registry.RoleAny {
		for _, id := range subjects {
			if id != 0 && !slices.Contains(uids, id) {
				uids = append(uids, id)
			}
		}
		slices.Sort(uids)
		return uids
	}
	if id := subjects[string(role)]; id != 0 {
		uids = append(uids, id)
	}
	return uids
}

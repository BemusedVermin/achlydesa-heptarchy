package registry

import (
	"fmt"
	"math"
	"slices"
)

// RecruitBundle is the count of each tag a hire asks: each want's count scaled by worth and rounded
// up.
func RecruitBundle(def RecruitDef) []WantDef {
	out := make([]WantDef, len(def.Wants))
	for i, want := range def.Wants {
		out[i] = WantDef{Tag: want.Tag, Count: int(math.Ceil(float64(want.Count) * def.Worth))}
	}
	return out
}

// checkRecruits checks the wants and worth of each hirable template, and that it can plan its own
// departure.
func (r *Registry) checkRecruits() []error {
	p := r.problems()
	itemTags := r.bundle.Vocabulary.Tags[string(CollectionItems)]
	for _, key := range sortedKeys(r.bundle.Templates) {
		def := r.bundle.Templates[key].Recruit
		if def == nil {
			continue
		}
		path := fmt.Sprintf("templates[%q].recruit", key)
		if len(def.Wants) == 0 {
			p.addf("%s.wants: a recruit wants at least one item tag", path)
		}
		if def.Worth <= 0 {
			p.addf("%s.worth: must be above 0, got %v", path, def.Worth)
		}
		for i, want := range def.Wants {
			at := fmt.Sprintf("%s.wants[%d]", path, i)
			if !slices.Contains(itemTags, want.Tag) {
				p.addf(
					"%s.tag: %q is not an item tag in vocabulary.tags.items (want one of %v)",
					at,
					want.Tag,
					itemTags,
				)
			}
			if want.Count < 1 {
				p.addf("%s.count: must be at least 1, got %d", at, want.Count)
			}
		}
		if r.bundle.Templates[key].Mind == nil {
			p.addf("%s: a recruit needs a mind to decide to quit", path)
		}
	}
	return p.errs
}

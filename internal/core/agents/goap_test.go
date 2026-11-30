package agents

import (
	"slices"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

const (
	storeGoal   = api.ContentID("goal.test.stock")
	toStoreOp   = "operator.test.go_to_store"
	unusableOp  = "operator.test.unusable"
	stockOp     = "operator.test.stock"
	waterTag    = api.ContentID("affordance.water")
	storeTag    = api.ContentID("affordance.store")
	stockDrive  = api.ContentID("drive.test.stocked")
	stockedPlan = "operator.go_to>operator.take>operator.test.go_to_store>operator.test.stock"
)

func goapContent(tb testing.TB, edit func(*content.Bundle)) *content.Registry {
	tb.Helper()
	bundle := contenttest.SampleBundle(tb)
	bundle.Operators[toStoreOp] = content.Operator{
		Pre: []content.Condition{
			{Fact: content.FactKnown, Tag: storeTag},
			{Fact: content.FactNear, Tag: storeTag, Not: true},
		},
		Eff:  []content.Condition{{Fact: content.FactNear, Tag: storeTag}},
		Cost: 2,
		Does: content.Does{Action: "action.step", Target: "go_to"},
		Kind: "travel",
	}
	bundle.Operators[unusableOp] = content.Operator{
		Pre:  []content.Condition{{Fact: content.FactKnown, Tag: "affordance.the_dead"}},
		Eff:  []content.Condition{{Fact: content.FactNear, Tag: storeTag}, {Fact: content.FactNear, Tag: waterTag}},
		Cost: 0.1, Does: content.Does{Action: "action.step", Target: "go_to"}, Kind: "travel",
	}
	bundle.Operators[stockOp] = content.Operator{
		Pre: []content.Condition{
			{Fact: content.FactHas, Tag: "drinkable", N: 1},
			{Fact: content.FactNear, Tag: storeTag},
		},
		Eff: []content.Condition{
			{Fact: content.FactHas, Tag: "drinkable", N: -1},
			{Fact: content.FactDriveMet, Tag: stockDrive},
		},
		Cost: 1,
		Does: content.Does{Action: "action.put", Target: "put"},
		Kind: "work",
	}
	stocked := bundle.Drives["drive.food"]
	stocked.Name = "text.drive.test.stocked"
	bundle.Drives[string(stockDrive)] = stocked
	bundle.Text["text.drive.test.stocked"] = "Stocked"
	bundle.Goals[string(storeGoal)] = content.Goal{Weight: "0.5", Want: []content.Condition{
		{Fact: content.FactDriveMet, Tag: stockDrive},
	}}
	if edit != nil {
		edit(&bundle)
	}
	return contenttest.Registry(tb, bundle)
}

var (
	waterAt = Target{Subject: 7, At: api.Cell{Hex: api.Hex{Q: 3}}}
	storeAt = Target{Subject: 9, At: api.Cell{Hex: api.Hex{Q: -3}}}
)

func goapSnapshot(reg *content.Registry) Snapshot {
	return Snapshot{Content: reg, Beliefs: State{
		{Kind: content.FactKnown, Tag: storeTag}, {Kind: content.FactKnown, Tag: waterTag},
	}, Nearest: map[api.ContentID]Target{waterTag: waterAt, storeTag: storeAt}}
}

func operatorsOf(plan Plan) string {
	ids := make([]string, len(plan.Steps))
	for i, step := range plan.Steps {
		ids[i] = string(step.Operator)
	}
	return strings.Join(ids, ">")
}

// planGOAP plans storeGoal from goapSnapshot(reg) and fails the test on a planning error.
func planGOAP(tb testing.TB, planner *goap, reg *content.Registry) (Plan, bool) {
	tb.Helper()
	plan, found, err := planner.Plan(goapSnapshot(reg), storeGoal)
	if err != nil {
		tb.Fatal(err)
	}
	return plan, found
}

func TestGOAPPlansFromBeliefsToTheGoal(t *testing.T) {
	reg := goapContent(t, nil)
	plan, ok := planGOAP(t, newGOAP(), reg)
	if !ok || operatorsOf(plan) != stockedPlan {
		t.Fatalf("plan = %q, %v; want %q", operatorsOf(plan), ok, stockedPlan)
	}
	if to := plan.Steps[0].Target; to == nil || *to != waterAt {
		t.Errorf("the walk to water goes to %v, want the nearest water %v", to, waterAt)
	}
	if to := plan.Steps[2].Target; to == nil || *to != storeAt {
		t.Errorf("the walk to the store goes to %v, want the nearest store %v", to, storeAt)
	}
}

func TestGOAPNeverUsesAnOperatorWhosePreconditionsFail(t *testing.T) {
	reg := goapContent(t, nil)
	plan, _ := planGOAP(t, newGOAP(), reg)
	if slices.ContainsFunc(plan.Steps, func(s Step) bool { return s.Operator == unusableOp }) {
		t.Errorf("plan %q uses an operator whose precondition does not hold", operatorsOf(plan))
	}
}

func TestGOAPGivesUpAtItsCaps(t *testing.T) {
	cases := []struct {
		name string
		edit func(*content.Bundle)
	}{
		{"node cap", func(b *content.Bundle) { b.Agents.GoapNodes = 3 }},
		{"depth cap", func(b *content.Bundle) { b.Agents.GoapDepth = 3 }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			plan, ok := planGOAP(t, newGOAP(), goapContent(t, tc.edit))
			if ok {
				t.Errorf("found plan %q within the %s", operatorsOf(plan), tc.name)
			}
		})
	}
}

func TestGOAPGivesTheSamePlanEveryTimeAndFromItsCache(t *testing.T) {
	reg := goapContent(t, nil)
	cached := newGOAP()
	first, _ := planGOAP(t, cached, reg)
	for range 5 {
		fresh, _ := planGOAP(t, newGOAP(), reg)
		again, _ := planGOAP(t, cached, reg)
		if operatorsOf(fresh) != operatorsOf(first) || operatorsOf(again) != operatorsOf(first) {
			t.Fatalf("plans differ: %q, %q, %q", operatorsOf(first), operatorsOf(fresh), operatorsOf(again))
		}
	}
}

func BenchmarkGOAPPlan(b *testing.B) {
	snapshot := goapSnapshot(goapContent(b, nil))
	for b.Loop() {
		searchGOAP(snapshot, storeGoal)
	}
}

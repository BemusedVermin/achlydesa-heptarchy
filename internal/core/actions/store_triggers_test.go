package actions_test

import (
	"fmt"
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

const alarmStar = `"""Raising an alarm, for a trigger on changed."""

def raise_alarm(who):
    for me in who:
        set(me, "alarm", 1)
`

func TestATriggerOnChangedFiresWhenARuleChangesAWatchedField(t *testing.T) {
	r := mustTriggerRig(t, func(b *content.Bundle) {
		b.Schema.Fields["alarm"] = content.FieldDef{Kind: registry.KindInteger, Watched: true}
		b.Modules = append(b.Modules, registry.Module{Path: "content/test/rules/alarm.star", Source: alarmStar})
		b.Steps["raise_alarm"] = registry.StepDef{
			Rule: "alarm.raise_alarm", Params: map[string]registry.StepKind{"who": "entities"},
		}
		crawler := b.Templates["template.test.crawler"]
		crawler.Triggers = []content.Trigger{
			trigger("store.changed", content.RoleTarget, "", contenttest.Do("note", "text", "changed")),
		}
		b.Templates["template.test.crawler"] = crawler
	})
	ctx := &actions.EffectContext{World: r.w, Target: r.a}
	for range 2 {
		if err := r.apply(t, ctx, contenttest.Do("raise_alarm", "who", "target")); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{fmt.Sprintf("changed:%d", r.w.UIDOf(r.a))}
	if !slices.Equal(r.notes, want) {
		t.Errorf("notes = %v, want %v: once, since the second write changes nothing", r.notes, want)
	}
}

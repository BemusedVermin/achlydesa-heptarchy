package actions_test

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

const timingStar = `"""The timing verbs, called from rules."""

def lock(channels, ticks):
    occupy(channels, ticks, locked = True)

def push(channels, ticks):
    extend(channels, ticks)

def free(channels, count):
    release(channels, count)

def stop(who):
    for me in who:
        cancel_actions(me)
`

func withTimingRules(b *content.Bundle) {
	crawler := b.Templates["template.test.crawler"]
	crawler.Actor = &content.ActorDef{Controller: "idle"}
	b.Templates["template.test.crawler"] = crawler
	b.Modules = append(b.Modules, registry.Module{Path: "content/test/rules/timing.star", Source: timingStar})
	b.Steps["rule_lock"] = registry.StepDef{
		Rule: "timing.lock", Params: map[string]registry.StepKind{"channels": "channels", "ticks": "int"},
	}
	b.Steps["rule_push"] = registry.StepDef{
		Rule: "timing.push", Params: map[string]registry.StepKind{"channels": "channels", "ticks": "int"},
	}
	b.Steps["rule_free"] = registry.StepDef{
		Rule: "timing.free", Params: map[string]registry.StepKind{"channels": "channels", "count": "int"},
	}
	b.Steps["rule_stop"] = registry.StepDef{
		Rule:   "timing.stop",
		Params: map[string]registry.StepKind{"who": "entities"},
	}
}

type channelTime struct {
	until  timeline.Tick
	locked bool
}

// TestRulesCallTheTimingVerbsAsDoListsDo applies each timing verb to crawler a through a do: list
// and to crawler b through a rule, and compares their channels and pending actions afterwards.
func TestRulesCallTheTimingVerbsAsDoListsDo(t *testing.T) {
	tests := []struct {
		name     string
		do, rule []content.EffectRef
	}{
		{
			"occupy",
			[]content.EffectRef{contenttest.Do("occupy", "channels", "target:all", "ticks", "4", "locked", "true")},
			[]content.EffectRef{contenttest.Do("rule_lock", "channels", "target:all", "ticks", "4")},
		},
		{
			"extend",
			[]content.EffectRef{contenttest.Do("extend", "channels", "target:all", "ticks", "3")},
			[]content.EffectRef{contenttest.Do("rule_push", "channels", "target:all", "ticks", "3")},
		},
		{
			"release",
			[]content.EffectRef{
				contenttest.Do("extend", "channels", "target:all", "ticks", "3"),
				contenttest.Do("release", "channels", "target:all", "count", "2"),
			},
			[]content.EffectRef{
				contenttest.Do("extend", "channels", "target:all", "ticks", "3"),
				contenttest.Do("rule_free", "channels", "target:all", "count", "2"),
			},
		},
		{
			"cancel_actions",
			[]content.EffectRef{contenttest.Do("cancel_actions", "bodies", "target")},
			[]content.EffectRef{contenttest.Do("rule_stop", "who", "target")},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := mustTriggerRig(t, withTimingRules)
			snapshot := func(body kernel.UID) ([]channelTime, int) {
				var out []channelTime
				for _, c := range r.w.Time.Channels(body) {
					out = append(out, channelTime{r.w.Time.BusyUntil(c.ID), r.w.Time.Locked(c.ID)})
				}
				return out, len(r.w.Time.Pending(body))
			}
			for _, body := range []kernel.UID{r.w.UIDOf(r.a), r.w.UIDOf(r.b)} {
				if _, err := r.w.Time.Start(timeline.Pending{
					Kind: "test.wait", Actor: body, Channel: body, Lands: r.w.Time.Now() + 10,
				}); err != nil {
					t.Fatal(err)
				}
			}
			beforeChannels, beforePending := snapshot(r.w.UIDOf(r.a))
			if err := r.apply(t, &actions.EffectContext{World: r.w, Target: r.a}, tt.do...); err != nil {
				t.Fatal(err)
			}
			if err := r.apply(t, &actions.EffectContext{World: r.w, Target: r.b}, tt.rule...); err != nil {
				t.Fatal(err)
			}
			doChannels, doPending := snapshot(r.w.UIDOf(r.a))
			ruleChannels, rulePending := snapshot(r.w.UIDOf(r.b))
			if len(doChannels) != len(ruleChannels) {
				t.Fatalf("a has %d channels and b %d", len(doChannels), len(ruleChannels))
			}
			for i := range doChannels {
				if doChannels[i] != ruleChannels[i] {
					t.Errorf("channel %d: by do %+v, by rule %+v", i, doChannels[i], ruleChannels[i])
				}
			}
			if slices.Equal(doChannels, beforeChannels) && doPending == beforePending {
				t.Fatalf("the do: list changed nothing, so the test shows nothing")
			}
			if doPending != rulePending {
				t.Errorf("pending actions: by do %d, by rule %d", doPending, rulePending)
			}
		})
	}
}

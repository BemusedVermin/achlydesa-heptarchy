package rules_test

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/rules"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/space"
)

type fakeHost struct {
	fields   map[kernel.UID]map[string]any
	emitted  []string
	checking bool
	streams  *kernel.Streams
}

func newHost() *fakeHost {
	return &fakeHost{fields: map[kernel.UID]map[string]any{}, streams: kernel.NewStreams(1)}
}

func (h *fakeHost) Get(entity kernel.UID, field string) (any, error) {
	return h.fields[entity][field], nil
}

func (h *fakeHost) Set(entity kernel.UID, field string, value any) error {
	if h.fields[entity] == nil {
		h.fields[entity] = map[string]any{}
	}
	h.fields[entity][field] = value
	return nil
}

func (h *fakeHost) Add(entity kernel.UID, field string, delta int64) (int64, error) {
	n, _ := h.fields[entity][field].(int64)
	return n + delta, h.Set(entity, field, n+delta)
}
func (h *fakeHost) TargetOf(kernel.UID, string) (kernel.UID, bool, error) { return 0, false, nil }
func (h *fakeHost) SourcesOf(kernel.UID, string) ([]kernel.UID, error)    { return nil, nil }
func (h *fakeHost) Alive(kernel.UID) bool                                 { return true }
func (h *fakeHost) Position(kernel.UID) (kernel.Cell, bool)               { return kernel.Cell{}, false }
func (h *fakeHost) Space() *space.Space                                   { return nil }
func (h *fakeHost) Nearest(kernel.Cell, string, int) (kernel.UID, bool, error) {
	return 0, false, nil
}
func (h *fakeHost) Delegate(kernel.UID, string) error { return nil }
func (h *fakeHost) Emit(event string, params map[string]any) error {
	h.emitted = append(h.emitted, fmt.Sprint(event, " ", params))
	return nil
}
func (h *fakeHost) Occupy([]kernel.UID, int64, bool) error { return nil }
func (h *fakeHost) Extend([]kernel.UID, int64) error       { return nil }
func (h *fakeHost) Release([]kernel.UID, int) error        { return nil }
func (h *fakeHost) CancelActions(kernel.UID) error         { return nil }
func (h *fakeHost) Now() int64                             { return 7 }
func (h *fakeHost) Stream(name string) *kernel.Stream      { return h.streams.Get(name) }
func (h *fakeHost) Extra(string, []any) (any, error)       { return nil, nil }
func (h *fakeHost) Checking() bool                         { return h.checking }
func compile(tb testing.TB, sources ...string) *rules.Program {
	tb.Helper()
	program, err := rules.Compile(modules(sources...), nil, nil)
	if err != nil {
		tb.Fatal(err)
	}
	return program
}

// modules names the sources content/test/m0.star, m1.star and so on.
func modules(sources ...string) []registry.Module {
	out := make([]registry.Module, len(sources))
	for i, source := range sources {
		out[i] = registry.Module{Path: fmt.Sprintf("content/test/m%d.star", i), Source: source}
	}
	return out
}

func TestARuleThatNeverEndsIsStoppedAtTheStepCap(t *testing.T) {
	program := compile(t, "def forever():\n    for _ in range(1 << 40):\n        pass\n")
	_, err := program.Call(newHost(), "m0.forever", nil, nil)
	if !errors.Is(err, rules.ErrTooManySteps) {
		t.Fatalf("err = %v, want ErrTooManySteps", err)
	}
	if !strings.Contains(err.Error(), "content/test/m0.star:2") {
		t.Errorf("err = %v, want it to name content/test/m0.star:2", err)
	}
}

func TestStateInTheLanguageFailsAtLoad(t *testing.T) {
	tests := []struct {
		name, source, want string
	}{
		{
			"a rule assigns to a global",
			"limit = 1\ndef f():\n    limit = 2\n",
			"m0.star:3:5: f assigns to the global limit",
		},
		{"a module reassigns a global", "limit = 1\nlimit = 2\n", "m0.star:2:1: cannot reassign global limit"},
		{
			"a rule loops into a global",
			"total = 1\ndef f(xs):\n    for total in xs:\n        pass\n",
			"m0.star:3:9: f assigns to the global total",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := rules.Compile(modules(tt.source), nil, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestAFrozenGlobalCannotChangeWhileARuleRuns(t *testing.T) {
	program := compile(t, "seen = []\ndef f():\n    seen.append(1)\n")
	_, err := program.Call(newHost(), "m0.f", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "m0.star:3") || !strings.Contains(err.Error(), "frozen") {
		t.Errorf("err = %v, want a frozen list at m0.star:3", err)
	}
}

func TestCallsAreCheckedAtLoad(t *testing.T) {
	tests := []struct {
		name, source, want string
	}{
		{"too few arguments", "def f(e):\n    add(e, \"x\")\n", "m0.star:2:8: add is missing delta"},
		{"too many arguments", "def f(e):\n    alive(e, e)\n", "m0.star:2:10: alive takes at most 1 arguments"},
		{"an unknown keyword", "def f(e):\n    alive(who = e)\n", "m0.star:2:15: alive has no parameter who"},
		{
			"a number for a name",
			"def f(e):\n    get(e, 3)\n",
			"m0.star:2:8: get's field: want a name, got the literal 3",
		},
		{
			"a string for an int",
			"def f(e):\n    add(e, \"x\", \"1\")\n",
			"add's delta: want a int, got the literal \"1\"",
		},
		{"an unknown name", "def f(e):\n    teleport(e)\n", "m0.star:2:5: undefined: teleport"},
		{"a load from outside the root", "load(\"lib.star\", \"x\")\n", "name a module from the repository root"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := rules.Compile(modules(tt.source), nil, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestRulesLoadEachOtherAndRunVerbs(t *testing.T) {
	program := compile(t,
		"def hit(e, amount):\n    return add(e, \"level\", -amount)\n",
		"load(\"//content/test/m0.star\", \"hit\")\n"+
			"def twice(e, amount):\n    hit(e, amount)\n    left = hit(e, amount)\n    emit(\"hit\", target = e, left = left)\n    return left\n",
	)
	host := newHost()
	if err := host.Set(4, "level", int64(10)); err != nil {
		t.Fatal(err)
	}
	got, err := program.Call(host, "m1.twice", []any{kernel.UID(4)}, map[string]any{"amount": 3})
	if err != nil {
		t.Fatal(err)
	}
	if got != int64(4) {
		t.Errorf("twice returned %v, want 4", got)
	}
	if want := "hit map[left:4 target:4]"; len(host.emitted) != 1 || host.emitted[0] != want {
		t.Errorf("emitted %q, want [%q]", host.emitted, want)
	}
	if !program.Has("m0.hit") || program.Has("m1.hit") {
		t.Errorf("rules = %v, want m0.hit and not the loaded m1.hit", program.Rules())
	}
}

func TestACheckMayNotChangeTheWorldOrDraw(t *testing.T) {
	program := compile(t,
		"def change(e):\n    set(e, \"level\", 1)\n",
		"def draw():\n    return random(\"rules\")\n",
	)
	host := newHost()
	host.checking = true
	calls := []struct {
		rule string
		args []any
	}{{"m0.change", []any{kernel.UID(1)}}, {"m1.draw", nil}}
	for _, call := range calls {
		_, err := program.Call(host, call.rule, call.args, nil)
		if err == nil || !strings.Contains(err.Error(), "a check must not change the world") {
			t.Errorf("%s: err = %v, want a refusal", call.rule, err)
		}
	}
}

func TestAnIDNothingHasFailsAtLoad(t *testing.T) {
	known := func(id string) bool { return id == "text.test.refused" }
	source := "def f(e):\n    emit(\"test.event\", who = e)\n    return \"text.test.refusd\"\n\n" +
		"def g():\n    return \"text.test.refused\"\n"
	_, err := rules.Compile(modules(source), nil, known)
	if err == nil ||
		!strings.Contains(
			err.Error(),
			`content/test/m0.star:3:12: nothing in the content has the ID "text.test.refusd"`,
		) {
		t.Errorf("err = %v, want the misspelled text ID refused at m0.star:3:12", err)
	}
	if err != nil && strings.Count(err.Error(), "nothing in the content") != 1 {
		t.Errorf("err = %v, want only the misspelled ID refused, not the event or the known ID", err)
	}
}

func TestModulesWithOneNameAreRefused(t *testing.T) {
	_, err := rules.Compile([]registry.Module{
		{Path: "content/a/rest.star", Source: ""}, {Path: "content/b/rest.star", Source: ""},
	}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "share the module name") {
		t.Errorf("err = %v, want two modules named rest refused", err)
	}
}

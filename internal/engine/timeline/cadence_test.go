package timeline_test

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// trace is the world the systems tests run over: what ran, in order.
type trace struct{ steps []string }

type system = timeline.System[*trace]

func noop(*trace) error { return nil }

func newSystems() *timeline.Systems[*trace] {
	return timeline.NewSystems(func(tr *trace) error {
		tr.steps = append(tr.steps, "settle")
		return nil
	})
}

func TestSystemsOrderIsStable(t *testing.T) {
	want := []string{"a.a", "b.b", "c.c", "d.d"}
	for run := range 20 {
		systems := []system{
			{Name: "d.d", After: []string{"b.b", "c.c"}, Run: noop},
			{Name: "c.c", After: []string{"a.a"}, Run: noop},
			{Name: "b.b", After: []string{"a.a"}, Run: noop},
			{Name: "a.a", Run: noop},
		}
		if run%2 == 1 {
			slices.Reverse(systems)
		}
		registry := newSystems()
		for _, sys := range systems {
			if err := registry.Register(sys); err != nil {
				t.Fatal(err)
			}
		}
		if err := registry.Freeze(); err != nil {
			t.Fatal(err)
		}
		if got := registry.Order(timeline.EachStep); !slices.Equal(got, want) {
			t.Fatalf("run %d: order = %v, want %v", run, got, want)
		}
	}
}

func TestSystemsFreezeErrors(t *testing.T) {
	tests := []struct {
		name    string
		systems []system
		wantIn  []string
	}{
		{
			name: "cycle",
			systems: []system{
				{Name: "x.one", After: []string{"x.two"}, Run: noop},
				{Name: "x.two", After: []string{"x.one"}, Run: noop},
			},
			wantIn: []string{"x.one", "x.two"},
		},
		{
			name:    "unknown after",
			systems: []system{{Name: "x.one", After: []string{"x.ghost"}, Run: noop}},
			wantIn:  []string{"x.one", "x.ghost"},
		},
		{
			name: "cross cadence",
			systems: []system{
				{Name: "x.one", Cadence: timeline.EachDay, Run: noop},
				{Name: "x.two", Cadence: timeline.EachStep, After: []string{"x.one"}, Run: noop},
			},
			wantIn: []string{"x.one", "x.two"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			registry := newSystems()
			for _, sys := range tt.systems {
				if err := registry.Register(sys); err != nil {
					t.Fatal(err)
				}
			}
			err := registry.Freeze()
			if err == nil {
				t.Fatal("Freeze() = nil, want error")
			}
			for _, name := range tt.wantIn {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error %q does not name %q", err, name)
				}
			}
		})
	}
}

func TestSystemsLifecycleErrors(t *testing.T) {
	registry := newSystems()
	if err := registry.Run(&trace{}, timeline.EachStep); err == nil {
		t.Error("Run before Freeze should fail")
	}
	if err := registry.Register(system{Name: "a.a", Run: noop}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(system{Name: "a.a", Run: noop}); err == nil {
		t.Error("a duplicate name should fail")
	}
	if err := registry.Freeze(); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(system{Name: "b.b", Run: noop}); err == nil {
		t.Error("Register after Freeze should fail")
	}
}

func TestSystemsRunSettlesAfterEachAndStopsOnError(t *testing.T) {
	registry := newSystems()
	boom := errors.New("boom")
	step := func(name string, err error) func(*trace) error {
		return func(tr *trace) error {
			tr.steps = append(tr.steps, name)
			return err
		}
	}
	for _, sys := range []system{
		{Name: "a.first", Run: step("a", nil)},
		{Name: "b.fail", After: []string{"a.first"}, Run: step("b", boom)},
		{Name: "c.never", After: []string{"b.fail"}, Run: step("c", nil)},
	} {
		if err := registry.Register(sys); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Freeze(); err != nil {
		t.Fatal(err)
	}
	tr := &trace{}
	if err := registry.Run(tr, timeline.EachStep); !errors.Is(err, boom) {
		t.Fatalf("Run() = %v, want the wrapped failure", err)
	}
	if got := strings.Join(tr.steps, ","); got != "a,settle,b" {
		t.Errorf("trace = %s, want a,settle,b", got)
	}
}

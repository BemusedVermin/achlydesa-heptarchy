package gameworld

import (
	"fmt"
	"sync"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

func noop(*World) error { return nil }

type pingEvent struct{ N int }

func (pingEvent) EventKind() string { return "test.ping" }

func TestConcurrentUseIsSafe(t *testing.T) {
	w := NewWorld(1)
	var wg sync.WaitGroup
	const workers = 8

	uids := make(chan uint64, workers*100)
	for range workers {
		wg.Go(func() {
			for range 100 {
				uids <- uint64(w.NewUID())
			}
		})
	}
	for worker := range workers {
		wg.Go(func() {
			kernel.Subscribe(w.Bus, fmt.Sprint("sub", worker), func(*World, pingEvent) {})
			w.Bus.Publish(pingEvent{N: worker})
			if _, err := w.Bus.Drain(w); err != nil {
				t.Error(err)
			}
			_ = w.Systems.Register(System{Name: fmt.Sprintf("p.s%d", worker), Run: noop})
			_ = w.Systems.Order(timeline.EachStep)
			_ = w.Commands.Kinds()
			_, _ = w.Views.Build(w)
		})
	}
	wg.Wait()
	close(uids)

	seen := map[uint64]bool{}
	for uid := range uids {
		if seen[uid] {
			t.Fatalf("UID %d handed out twice", uid)
		}
		seen[uid] = true
	}
	if len(seen) != workers*100 {
		t.Fatalf("got %d UIDs, want %d", len(seen), workers*100)
	}
	if _, err := w.Bus.Drain(w); err != nil {
		t.Fatal(err)
	}
	if err := w.Systems.Freeze(); err != nil {
		t.Fatal(err)
	}
	var runs sync.WaitGroup
	for range workers {
		runs.Go(func() {
			if err := w.Systems.Run(w, timeline.EachStep); err != nil {
				t.Error(err)
			}
		})
	}
	runs.Wait()
}

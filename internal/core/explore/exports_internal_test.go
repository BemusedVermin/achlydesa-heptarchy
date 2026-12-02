package explore

import (
	"slices"
	"testing"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content/contenttest"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/timeline"
)

// exportWorld is a world with the timeline, the rules and the export extras and nothing else.
func exportWorld(tb testing.TB) *gameworld.World {
	tb.Helper()
	w := gameworld.NewWorld(1)
	w.Content = contenttest.Sample(tb)
	if err := timeline.Install(w); err != nil {
		tb.Fatal(err)
	}
	if err := actions.InstallEffects(w); err != nil {
		tb.Fatal(err)
	}
	if err := installExports(w); err != nil {
		tb.Fatal(err)
	}
	if err := w.Systems.Freeze(); err != nil {
		tb.Fatal(err)
	}
	return w
}

// exportDays advances the world a day at a time, days times, and returns the day of each export.
func exportDays(tb testing.TB, w *gameworld.World, days int) []int {
	tb.Helper()
	var got []int
	w.Bus.SubscribeAll("test.exports", func(_ *gameworld.World, ev api.Event) {
		if began, ok := ev.(api.ExportBegan); ok {
			got = append(got, began.Day)
		}
	})
	var dayTicks int64
	for _, phase := range w.Content.Calendar().Phases {
		dayTicks += phase.Ticks
	}
	for range days {
		if err := w.Advance(dayTicks); err != nil {
			tb.Fatal(err)
		}
	}
	return got
}

func TestExportDaysAreIrregularAndRepeatable(t *testing.T) {
	first := exportWorld(t)
	got := exportDays(t, first, 200)
	if again := exportDays(t, exportWorld(t), 200); !slices.Equal(got, again) {
		t.Fatalf("export days differ between runs: %v vs %v", got, again)
	}
	schedule := first.Content.Calendar().Exports
	if len(got) < 4 || got[0] != schedule.FirstDay {
		t.Fatalf("export days = %v, want the first on day %d and several more", got, schedule.FirstDay)
	}
	for i := 1; i < len(got); i++ {
		if gap := got[i] - got[i-1]; gap < schedule.MinGap || gap > schedule.MaxGap {
			t.Errorf("gap %d in %v is outside [%d, %d]", gap, got, schedule.MinGap, schedule.MaxGap)
		}
	}
	if first.Epoch != len(got) {
		t.Errorf("Epoch = %d, want %d", first.Epoch, len(got))
	}
}

func TestExportScheduleResumesFromSavedState(t *testing.T) {
	want := exportDays(t, exportWorld(t), 200)
	before := exportWorld(t)
	early := exportDays(t, before, 50)
	streams, err := before.RNG.State()
	if err != nil {
		t.Fatal(err)
	}
	resumed := exportWorld(t)
	if err := resumed.RNG.Restore(streams); err != nil {
		t.Fatal(err)
	}
	if err := timeline.Import(resumed, timeline.Export(before)); err != nil {
		t.Fatal(err)
	}
	resumed.Epoch, resumed.NextExportDay = before.Epoch, before.NextExportDay
	late := exportDays(t, resumed, 150)
	if got := append(early, late...); !slices.Equal(got, want) {
		t.Fatalf("export days after resuming = %v, want %v", got, want)
	}
}

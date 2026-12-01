package explore

import (
	"fmt"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// exportSystem names the day system that begins exports.
const exportSystem = "explore.exports"

// exportIfDue begins an export when the day starting has reached the scheduled export day, and
// draws the day of the next one from the "clock.exports" stream.
//
// TODO(C2-12.F1): make the schedule a content trigger on the day cadence.
func exportIfDue(w *gameworld.World) error {
	schedule := w.Content.Calendar().Exports
	day := w.Time.Calendar().Day(w.Time.Now())
	if w.NextExportDay == 0 {
		w.NextExportDay = schedule.FirstDay
	}
	if day < w.NextExportDay {
		return nil
	}
	w.Epoch++
	gap := schedule.MinGap + w.RNG.Get("clock.exports").IntN(schedule.MaxGap-schedule.MinGap+1)
	w.NextExportDay = day + gap
	w.Bus.Publish(api.ExportBegan{Day: day, Count: w.Epoch})
	return nil
}

func regenerate(w *gameworld.World, _ api.ExportBegan) {
	if err := w.Regenerate(); err != nil {
		w.Bus.Fail(fmt.Errorf("explore: export: %w", err))
	}
}

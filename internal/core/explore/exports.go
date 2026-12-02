package explore

import (
	"errors"
	"fmt"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/actions"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// installExports registers the extras the export rule reads and writes the schedule through.
func installExports(w *gameworld.World) error {
	extras := []struct {
		name string
		fn   actions.ExtraFunc
	}{
		{"day", func(ctx *actions.EffectContext, _ []any) (any, error) {
			return int64(currentDay(ctx.World)), nil
		}},
		{"export_schedule", func(ctx *actions.EffectContext, _ []any) (any, error) {
			schedule := ctx.World.Content.Calendar().Exports
			return []any{int64(schedule.FirstDay), int64(schedule.MinGap), int64(schedule.MaxGap)}, nil
		}},
		{"next_export_day", func(ctx *actions.EffectContext, _ []any) (any, error) {
			return int64(ctx.World.NextExportDay), nil
		}},
		{"set_next_export_day", func(ctx *actions.EffectContext, args []any) (any, error) {
			if len(args) != 1 {
				return nil, errors.New("set_next_export_day: want the day")
			}
			day, ok := args[0].(int64)
			if !ok {
				return nil, fmt.Errorf("set_next_export_day: day must be an int, got %T", args[0])
			}
			ctx.World.NextExportDay = int(day)
			return nil, nil
		}},
		{"begin_export", func(ctx *actions.EffectContext, _ []any) (any, error) {
			w := ctx.World
			w.Epoch++
			w.Bus.Publish(api.ExportBegan{Day: currentDay(w), Count: w.Epoch})
			return nil, nil
		}},
	}
	for _, extra := range extras {
		if err := actions.RegisterExtra(w, extra.name, extra.fn); err != nil {
			return err
		}
	}
	return nil
}

func currentDay(w *gameworld.World) int { return w.Time.Calendar().Day(w.Time.Now()) }

func regenerate(w *gameworld.World, _ api.ExportBegan) {
	if err := w.Regenerate(); err != nil {
		w.Bus.Fail(fmt.Errorf("explore: export: %w", err))
	}
}

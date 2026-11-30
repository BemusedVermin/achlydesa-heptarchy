package game

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
)

// installLabels registers the view builder of the panel headings.
func installLabels(w *gameworld.World) error {
	return w.Views.Register(
		gameworld.ViewBuilder{Name: "game.labels", Build: func(w *gameworld.World, v *api.View) error {
			v.Labels = api.LabelsView{
				Actions:   w.Content.Render(api.Text{ID: "text.game.actions"}),
				Look:      w.Content.Render(api.Text{ID: "text.game.look"}),
				LookEmpty: w.Content.Render(api.Text{ID: "text.game.look_empty"}),
			}
			return nil
		}},
	)
}

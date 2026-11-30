package timeline

import (
	"maps"
	"slices"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/gameworld"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/timeline"
)

// Saved is the timeline's state for a save: the world's timeline and the landings kept beside its
// pending actions. It is plain data.
type Saved struct {
	timeline.Saved
	Landings []SavedLanding `json:"landings,omitempty"`
}

// SavedLanding is the landing of one pending action.
type SavedLanding struct {
	Pending PendingID `json:"pending"`
	Landing
}

// Export returns the timeline's state for a save.
func Export(w *gameworld.World) Saved {
	st := stateOf(w)
	saved := Saved{Saved: w.Time.Export(func(uid api.UID) bool { return exists(w, uid) })}
	for _, id := range slices.Sorted(maps.Keys(st.landings)) {
		saved.Landings = append(saved.Landings, SavedLanding{Pending: id, Landing: st.landings[id]})
	}
	return saved
}

// Import replaces the timeline's state with saved. The entities must already be restored and the
// UID index rebuilt.
func Import(w *gameworld.World, saved Saved) error {
	st := stateOf(w)
	if err := w.Time.Import(saved.Saved); err != nil {
		return err
	}
	st.landings = map[PendingID]Landing{}
	for _, l := range saved.Landings {
		st.landings[l.Pending] = l.Landing
	}
	return nil
}

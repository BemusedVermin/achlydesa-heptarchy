package space

import (
	"errors"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// MoveProfile bounds how far a body can climb or fall in one step. Content declares profiles, and a
// space's [Catalog] resolves them by ID.
type MoveProfile = registry.MoveProfile

// StepKind says how a step changed depth.
type StepKind uint8

// The kinds of step.
const (
	StepLevel StepKind = iota
	StepUp
	StepDown
	StepDrop
)

// Step is a legal move from one cell.
type Step struct {
	To   Link
	Kind StepKind
	// Cells fallen, for StepDrop
	Fall int
}

// ErrBadDir is returned by [Space.Step] for a direction that is not one of the six.
var ErrBadDir = errors.New("space: invalid direction")

// Step finds where a body at from ends up moving one hex in dir under the move profile, if anywhere.
// When there is no step, the refusal says why. Bodies are one cell tall.
func (m *Space) Step(from kernel.Cell, dir kernel.Dir, move registry.MoveID) (Step, Refusal, error) {
	if !dir.Valid() {
		return Step{}, Refusal{}, ErrBadDir
	}
	profile, err := m.move(move)
	if err != nil {
		return Step{}, Refusal{}, err
	}
	return m.explainedStep(from, dir, profile)
}

// explainedStep is step, saying why when there is none. A wall costs one more cell of climbing
// than step looks at, to tell a ledge just too high from a wall.
func (m *Space) explainedStep(from kernel.Cell, dir kernel.Dir, rules MoveProfile) (Step, Refusal, error) {
	link := m.topo.Neighbor(from, dir)
	n := link.Cell
	t, err := m.TerrainAt(n)
	if err != nil {
		return Step{}, Refusal{}, err
	}
	if t.Solid {
		up, k, err := m.climb(from, n, rules.MaxStepUp+1)
		switch {
		case err != nil:
			return Step{}, Refusal{}, err
		case up == nil:
			return Step{}, Refusal{Kind: RefusedSolid}, nil
		case k > rules.MaxStepUp:
			return Step{}, Refusal{Kind: RefusedTooHigh, Height: k}, nil
		}
		return Step{To: *up, Kind: StepUp}, Refusal{}, nil
	}
	step, ok, err := m.open(link, rules)
	if err != nil || ok {
		return step, Refusal{}, err
	}
	return Step{}, Refusal{Kind: RefusedTooFar}, nil
}

func (m *Space) step(from kernel.Cell, dir kernel.Dir, rules MoveProfile) (Step, bool, error) {
	link := m.topo.Neighbor(from, dir)
	t, err := m.TerrainAt(link.Cell)
	if err != nil {
		return Step{}, false, err
	}
	if t.Solid {
		return m.stepUp(from, link.Cell, rules)
	}
	return m.open(link, rules)
}

// open steps into the open cell at link: onto it, or down from it.
func (m *Space) open(link Link, rules MoveProfile) (Step, bool, error) {
	standable, err := m.Standable(link.Cell)
	if err != nil {
		return Step{}, false, err
	}
	if standable {
		return Step{To: link, Kind: StepLevel}, true, nil
	}
	return m.stepDown(link.Cell, rules)
}

// stepUp climbs onto a standable cell above the solid cell n, needing headroom above from.
func (m *Space) stepUp(from, n kernel.Cell, rules MoveProfile) (Step, bool, error) {
	link, _, err := m.climb(from, n, rules.MaxStepUp)
	if err != nil || link == nil {
		return Step{}, false, err
	}
	return Step{To: *link, Kind: StepUp}, true, nil
}

// climb finds the lowest standable cell above the solid cell n, at most limit cells up, needing
// headroom above from. It returns nil when there is none, and how many cells up it found otherwise.
func (m *Space) climb(from, n kernel.Cell, limit int) (*Link, int, error) {
	above, head := n, from
	for k := 1; k <= limit; k++ {
		aboveLink, headLink := m.topo.Above(above), m.topo.Above(head)
		above, head = aboveLink.Cell, headLink.Cell
		blocked, err := m.solid(headLink)
		if err != nil || blocked {
			// No headroom, and climbing higher needs even more
			return nil, 0, err
		}
		standable, err := m.Standable(above)
		if err != nil {
			return nil, 0, err
		}
		if standable {
			return &aboveLink, k, nil
		}
	}
	return nil, 0, nil
}

// stepDown finds the first standable cell below the open cell n, at most MaxDrop cells down.
func (m *Space) stepDown(n kernel.Cell, rules MoveProfile) (Step, bool, error) {
	cur := n
	for fall := 1; fall <= rules.MaxDrop; fall++ {
		link := m.topo.Below(cur)
		cur = link.Cell
		standable, err := m.Standable(cur)
		if err != nil {
			return Step{}, false, err
		}
		if !standable {
			continue
		}
		if fall <= rules.MaxStepDown {
			return Step{To: link, Kind: StepDown}, true, nil
		}
		return Step{To: link, Kind: StepDrop, Fall: fall}, true, nil
	}
	return Step{}, false, nil
}

// RefusalKind says why [Space.Step] offers no step.
type RefusalKind uint8

// The kinds of refusal.
const (
	// NotRefused is the refusal of a step that was offered.
	NotRefused RefusalKind = iota
	// RefusedSolid is a wall, or a ledge with no floor just above the climb limit.
	RefusedSolid
	// RefusedTooHigh is a ledge one cell above what can be climbed.
	RefusedTooHigh
	// RefusedTooFar is open ground with no floor within MaxDrop.
	RefusedTooFar
)

// Refusal is why a step is not offered.
type Refusal struct {
	Kind RefusalKind
	// Height is how many cells up the ledge is, for RefusedTooHigh.
	Height int
}

// Refused reports whether the step was refused.
func (r Refusal) Refused() bool { return r.Kind != NotRefused }

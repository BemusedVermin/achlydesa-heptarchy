package kernel

import "strings"

// Event is something that happened. Implementations are plain structs.
type Event interface{ EventKind() string }

// Declared is an event whose kind and parameters are declared rather than a Go type: one the engine
// emits for its own state, or a rule emits by the name content declares. A game decodes it into its
// own types by kind.
type Declared struct {
	Kind   string
	Params map[string]any
}

// EventKind implements [Event].
func (d Declared) EventKind() string { return d.Kind }

// Roles an entity can play in a [Subjected] event.
const (
	SubjectSource = "source"
	SubjectTarget = "target"
	SubjectPart   = "part"
)

// Subjected events name the entities they are about, by role ("source", "target", "part"), so
// triggers can find who they apply to. A role an event has no entity for is left out.
type Subjected interface{ Subjects() map[string]UID }

// Params events carry named values for the formulas of the triggers they fire: the choices of the
// action that caused them, such as "type": "type.burn", or numbers such as the cells fallen.
type Params interface{ Params() map[string]string }

// UID is the stable identity of an individual; 0 means none.
type UID uint64

// ContentID is a namespaced content ID such as "material.clay".
type ContentID string

// Hex is an axial hex coordinate, independent of the hex library.
type Hex struct {
	Q int `json:"q"`
	R int `json:"r"`
}

// Text refers to player-facing text: a content text ID plus named arguments.
type Text struct {
	ID   ContentID         `json:"id"`
	Args map[string]string `json:"args,omitempty"`
}

// Dir is one of the six horizontal directions, pointy-top, counter-clockwise from east.
type Dir uint8

// The six horizontal directions.
const (
	DirE Dir = iota
	DirNE
	DirNW
	DirW
	DirSW
	DirSE
)

// DirCount is the number of horizontal directions.
const DirCount = 6

// Valid reports whether d is one of the six directions.
func (d Dir) Valid() bool { return d < DirCount }

// Cell is one hex-prism cell of the world.
type Cell struct {
	Hex Hex `json:"hex"`
	// 0 is the salk's surface; larger is deeper; one cell per step
	Depth int `json:"depth"`
}

// Fact is one thing a knower holds to be true about a subject.
type Fact struct {
	// Who or what the fact is about; 0 for a fact about a cell
	Subject UID `json:"subject"`
	// Cell is the cell a fact about a place is about, such as how decayed its ground is. Facts about
	// different cells are different facts.
	Cell  *Cell     `json:"cell,omitempty"`
	Claim ContentID `json:"claim"`
	// E.g. "material.clay"
	Value  string    `json:"value"`
	Origin ContentID `json:"origin"`
	// 0..1
	Confidence float64 `json:"confidence"`
	Tick       int64   `json:"tick"`
}

// KnowledgeTextID is the text ID that reports a fact of the given claim: "text.knowledge." plus the
// claim without its "claim." prefix.
func KnowledgeTextID(claim ContentID) ContentID {
	return ContentID("text.knowledge." + strings.TrimPrefix(string(claim), "claim."))
}

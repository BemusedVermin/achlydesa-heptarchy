package comp

import (
	"github.com/mlange-42/ark/ecs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/core/api"
)

// Pos is where an entity is.
type Pos struct {
	At api.Cell `json:"at"`
}

// Identity is what makes an entity an individual.
type Identity struct {
	UID      api.UID       `json:"uid"`
	Template api.ContentID `json:"template"`
}

// Appearance is how an entity is drawn.
type Appearance struct {
	// One grapheme, for the terminal
	Glyph  string `json:"glyph"`
	Color  string `json:"color,omitempty"`
	Sprite string `json:"sprite,omitempty"`
}

// Party is what a whole party shares. It sits on the party entity, which has no position.
type Party struct {
	// Fighters at a time, copied from content at spawn
	Slots int `json:"slots"`
	// The member who leads; always first in Order
	Leader api.UID `json:"leader"`
	// Order is the party order: the leader first, then the rest. Each follower follows the member
	// just before it. Spawning fills it from the party template.
	Order []api.UID `json:"order"`
	// Alert is set by the combat package while a hostile is in sight, and cleared after a calm spell.
	Alert bool `json:"alert"`
	// Control is api.ControlFollow or api.ControlIndividual.
	Control string `json:"control"`
	// ControlBy is who set Control last: api.ControlByPlayer or api.ControlByAlert.
	ControlBy string `json:"control_by"`
	// AlertSeen is the last Alert value the party_control system acted on.
	AlertSeen bool `json:"alert_seen"`
}

// Calm is when the controlled party last had a hostile in sight. It sits on the party entity.
type Calm struct {
	Since int64 `json:"since"`
}

// Trail is the cell a party member left on its most recent step, which the member behind it steps
// into.
type Trail struct {
	Last api.Cell `json:"last"`
}

// MemberOf is the Ark relation from a party member to its party entity.
type MemberOf struct {
	ecs.RelationMarker `json:"-"`
}

// Busy marks a channel (a body or one of its parts) busy until a tick. No component means free.
type Busy struct {
	Until int64 `json:"until"`
	// Locked is true when a lock effect, not the channel's own action, is holding it busy.
	Locked bool `json:"locked,omitempty"`
}

// Actor puts a body on the timeline.
type Actor struct {
	// "player", "follow", "idle", ...
	Controller string `json:"controller"`
	// No decision before this tick
	WaitUntil int64 `json:"wait_until"`
}

// Parked takes a body with an Actor off the timeline until it is removed. Use timeline.Park and
// timeline.Unpark rather than changing it.
type Parked struct{}

// Delegate is the controller deciding for a body in place of its Actor's own until the timeline's
// Resume. Use timeline.DelegateTo and timeline.Resume rather than changing it.
type Delegate struct {
	Controller string `json:"controller"`
}

// Pending is an action in flight, on an entity of its own: one per action. Whatever the action
// needs beyond this lives in a kind-specific component on the same entity.
type Pending struct {
	// The resolver's name, e.g. "actions.land"
	Kind  string  `json:"kind"`
	Actor api.UID `json:"actor"`
	// The channel it uses (an arm), or the body
	Channel api.UID `json:"channel"`
	// The body it is aimed at, or 0
	Target  api.UID `json:"target"`
	Started int64   `json:"started"`
	Lands   int64   `json:"lands"`
	// Scheduling order, for ties
	Seq uint64 `json:"seq"`
}

// Landing is what an action from content needs to land, on the same entity as its Pending. It
// names every channel the action occupies, so a lock on any of them cancels it.
type Landing struct {
	Action api.ContentID `json:"action"`
	// The channels it occupies, in UID order
	Channels []api.UID `json:"channels"`
	// The part aimed at, or 0
	TargetPart api.UID           `json:"target_part"`
	HasDir     bool              `json:"has_dir"`
	Dir        api.Dir           `json:"dir"`
	Choices    map[string]string `json:"choices,omitempty"`
}

// RestPlace is the cell a party last rested at, on the party entity. A party that is wiped out wakes
// there. Use the explore package's SetRestPlace rather than writing it.
type RestPlace struct {
	At api.Cell `json:"at"`
}

// Controlled marks the party the player commands.
type Controlled struct{}

// Seen is what a party remembers of the world: one bitset per chunk any member has seen into. Use the
// explore package's helpers rather than reading it.
type Seen struct {
	// Chunks is sorted by Depth, then R, then Q, with no repeats.
	Chunks []SeenChunk `json:"chunks"`
}

// SeenChunk is the cells of one chunk a party has seen. Q, R and Depth are the chunk's key.
type SeenChunk struct {
	Q     int `json:"q"`
	R     int `json:"r"`
	Depth int `json:"depth"`
	// Bits has one bit per cell, bit i%64 of word i/64 for the cell at slot i of the chunk.
	Bits []uint64 `json:"bits"`
}

// Knowledge is a knower's facts, kept sorted by (Subject, Cell, Claim, Source). Use the knowledge
// package's Learn, Forget, About and Best rather than changing the slice.
type Knowledge struct {
	Facts []api.Fact `json:"facts"`
}

// Grant is something a part gives its body: the ability to act, to aim, or speed.
type Grant struct {
	// "action" | "targeting" | "speed"
	Kind string `json:"kind"`
	// Speed amount; ignored for the others
	Value int `json:"value,omitempty"`
}

// Body marks an entity as a body made of parts.
type Body struct {
	Plan api.ContentID `json:"plan"`
}

// Part is one part of a body, an entity of its own. It belongs to a body while it has PartOf.
type Part struct {
	Template     api.ContentID `json:"template"`
	Slot         string        `json:"slot"`
	Material     api.ContentID `json:"material"`
	Integrity    int           `json:"integrity"`
	MaxIntegrity int           `json:"max_integrity"`
	// Copied from content at spawn
	Grants []Grant `json:"grants"`
	Vital  bool    `json:"vital"`
}

// PartOf is the Ark relation from a part to the body it is attached to. Removing it severs the part.
type PartOf struct {
	ecs.RelationMarker `json:"-"`
}

// Protected gives a body plot armor: when it would die it is downed instead.
type Protected struct{}

// Dead marks a body that has died, at a tick.
type Dead struct {
	Tick int64 `json:"tick"`
}

// Downed marks a protected body that is out of the fight.
type Downed struct{}

// StatusEntry is one status a body is under, and the tick it ends.
type StatusEntry struct {
	Status api.ContentID `json:"status"`
	// The tick it expires; it is gone from then on
	Until int64 `json:"until"`
}

// Statuses is the statuses a body is under, sorted by status ID with none twice. Use the combat
// package's helpers rather than changing the slice.
type Statuses struct {
	Active []StatusEntry `json:"active"`
}

// Graft marks a fitted piece of Serilmen. A body's own severed part put back is a Reattached, not a graft.
type Graft struct {
	Piece api.ContentID `json:"piece"`
}

// Reattached marks a body's own severed part that was put back. Unlike a Graft, Relic and Rot ignore it.
type Reattached struct{}

// Allegiance is the side a body fights for.
type Allegiance struct {
	Faction api.ContentID `json:"faction"`
}

// Triggers lists the content triggers an entity carries from its template, by trigger ID (see
// content.TriggerID). The trigger runner reads it so it need not look at content for every event.
type Triggers struct {
	IDs []string `json:"ids"`
}

// Register registers every component type of this package with the world, in a fixed order. A world
// restored from a save needs each type registered before it can read the components, and a fixed
// order keeps component IDs the same in every world.
func Register(world *ecs.World) {
	ecs.ComponentID[Pos](world)
	ecs.ComponentID[Identity](world)
	ecs.ComponentID[Appearance](world)
	ecs.ComponentID[Party](world)
	ecs.ComponentID[Trail](world)
	ecs.ComponentID[MemberOf](world)
	ecs.ComponentID[Busy](world)
	ecs.ComponentID[Actor](world)
	ecs.ComponentID[Pending](world)
	ecs.ComponentID[Landing](world)
	ecs.ComponentID[Controlled](world)
	ecs.ComponentID[RestPlace](world)
	ecs.ComponentID[Seen](world)
	ecs.ComponentID[Knowledge](world)
	ecs.ComponentID[Body](world)
	ecs.ComponentID[Part](world)
	ecs.ComponentID[PartOf](world)
	ecs.ComponentID[Protected](world)
	ecs.ComponentID[Dead](world)
	ecs.ComponentID[Downed](world)
	ecs.ComponentID[Inventory](world)
	ecs.ComponentID[Statuses](world)
	ecs.ComponentID[Graft](world)
	ecs.ComponentID[Reattached](world)
	ecs.ComponentID[Allegiance](world)
	ecs.ComponentID[Triggers](world)
	ecs.ComponentID[Calm](world)
	ecs.ComponentID[Delegate](world)
	ecs.ComponentID[Source](world)
	ecs.ComponentID[Drives](world)
	ecs.ComponentID[Affordance](world)
	ecs.ComponentID[Mind](world)
	ecs.ComponentID[Languages](world)
	ecs.ComponentID[Claims](world)
	ecs.ComponentID[Parked](world)
	ecs.ComponentID[Far](world)
}

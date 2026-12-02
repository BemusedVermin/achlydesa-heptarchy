package registry

import (
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// Bundle is the whole of one content set (content/data or content/test) as decoded.
type Bundle struct {
	Materials map[string]Material `json:"materials"`
	Terrains  map[string]Terrain  `json:"terrains"`
	// Moves are the move profiles bodies step by ("move." IDs).
	Moves map[string]MoveProfile `json:"moves"`
	// Sights are the sight profiles bodies see by ("sight." IDs).
	Sights    map[string]SightProfile `json:"sights"`
	Text      map[string]string       `json:"text"`
	Calendar  Calendar                `json:"calendar"`
	Templates map[string]Template     `json:"templates"`
	Party     PartyConfig             `json:"party"`
	Combat    CombatConfig            `json:"combat"`
	Timeline  TimelineConfig          `json:"timeline"`
	Actions   map[string]ActionDef    `json:"actions"`
	World     WorldDef                `json:"world"`
	// Places are the hand-made pieces of the world ("place." IDs).
	Places map[string]PlaceDef `json:"places"`
	// Pieces are the building blocks towns are laid out from ("piece." IDs).
	Pieces map[string]PieceDef `json:"pieces,omitempty"`
	// Settlements are the towns laid out from pieces ("settlement." IDs).
	Settlements map[string]SettlementDef `json:"settlements,omitempty"`
	// Geographies are the kinds of generated ground ("geography." IDs).
	Geographies map[string]GeographyDef `json:"geographies,omitempty"`
	Start       Start                   `json:"start"`
	Claims      map[string]Claim        `json:"claims"`
	Origins     map[string]Origin       `json:"origins"`
	// Languages are the tongues agents tell each other in ("language." IDs).
	Languages map[string]Language `json:"languages,omitempty"`
	Knowledge KnowledgeConfig     `json:"knowledge"`
	Agents    AgentsConfig        `json:"agents"`
	// Parts are the body part templates ("part." IDs); Bodies are the body plans ("body." IDs).
	Parts  map[string]PartTemplate `json:"parts"`
	Bodies map[string]BodyPlan     `json:"bodies"`
	// Types are the types a form can carry ("type." IDs), Items the things types burn ("item." IDs) and
	// Factions the sides things fight for ("faction." IDs).
	Types    map[string]Type    `json:"types"`
	Items    map[string]Item    `json:"items"`
	Factions map[string]Faction `json:"factions"`
	// Statuses are the conditions a body can be under for a while ("status." IDs).
	Statuses map[string]Status `json:"statuses"`
	// Rules are named formulas any formula may use as rule.<name>; the compiler inlines them.
	Rules map[string]string `json:"rules,omitempty"`
	// Triggers react to an event on behalf of the world, with no entity to carry them.
	Triggers []WorldTrigger `json:"triggers,omitempty"`
	// Choices are the choices actions may ask for, served from a collection of records.
	Choices map[string]ChoiceDef `json:"choices,omitempty"`
	// Vocabulary closes the sets of tags, grant kinds and list values content may use.
	Vocabulary Vocabulary `json:"vocabulary,omitempty"`
	// Drives are the needs and desires bodies carry ("drive." IDs).
	Drives map[string]Drive `json:"drives,omitempty"`
	// Affordances are what a landmark can give ("affordance." IDs), such as water or the dead.
	Affordances map[string]Affordance `json:"affordances,omitempty"`
	// Operators are the steps planners plan with ("operator." IDs), Goals the states agents work
	// toward ("goal." IDs) and Recipes the written plans HTN follows ("recipe." IDs).
	Operators map[string]Operator `json:"operators,omitempty"`
	Goals     map[string]Goal     `json:"goals,omitempty"`
	Recipes   map[string]Recipe   `json:"recipes,omitempty"`
	// Schema declares the state entities hold; content/lib gives the library's part of it.
	Schema SchemaDef `json:"schema"`
	// Steps are effect steps whose behavior is a rule, and Pickers target pickers whose behavior is one.
	Steps   map[string]StepDef   `json:"steps,omitempty"`
	Pickers map[string]PickerDef `json:"pickers,omitempty"`
	// Events declares every kind of event content and the game name, with its parameters.
	Events map[string]EventDef `json:"events,omitempty"`
	// Modules are the rule modules the content reaches. The loader reads them beside the CUE, so
	// content never sets them.
	Modules []Module `json:"modules,omitempty"`
}

// Data is what a record carries for rules to read. Code never reads a tag, prop or list key;
// formulas do.
type Data struct {
	// Tags are free words: "innate", "piece", "clay", ...
	Tags []string `json:"tags,omitempty"`
	// Props are named numbers: "weight": 2.
	Props map[string]float64 `json:"props,omitempty"`
	// Lists are named lists, usually of IDs: a list of weaknesses, say.
	Lists map[string][]string `json:"lists,omitempty"`
}

// Vocabulary lets content declare which tags, grant kinds and list values are allowed.
type Vocabulary struct {
	// Tags maps a collection ("items", "types", ...) to the tags its records may carry.
	Tags map[string][]string `json:"tags,omitempty"`
	// Grants lists the grant kinds parts may give. Empty allows any.
	Grants []string `json:"grants,omitempty"`
	// Lists maps "<collection>.<key>" to the collection its values must name: "materials.<list>": "types".
	Lists map[string]Collection `json:"lists,omitempty"`
}

// ChoiceDef is a choice an action can ask for, served from a collection of records.
type ChoiceDef struct {
	// From names a collection: "types", "items", ...
	From Collection `json:"from"`
	// Offer is an Expr bool over OfferEnv; empty offers every record.
	Offer string `json:"offer,omitempty"`
}

// Mods are what a record changes about an action it's chosen for: a type loaded into a form, a
// piece held for a graft. Formulas are Expr over ActionEnv.
type Mods struct {
	// Requires is an Expr bool; false refuses the action, with Refusal as the reason.
	Requires string `json:"requires,omitempty"`
	// Refusal is a text ID; empty means text.actions.requires.
	Refusal kernel.ContentID `json:"refusal,omitempty"`
	// Windup is ticks added to the wind-up.
	Windup string `json:"windup,omitempty"`
	// Recovery is ticks added to the recovery.
	Recovery string      `json:"recovery,omitempty"`
	OnStart  []EffectRef `json:"on_start,omitempty"`
	OnLand   []EffectRef `json:"on_land,omitempty"`
}

// Status is a condition a body is under until a tick, such as Stand's braced stance. Code knows
// nothing of any one status: formulas read the ones a body has through the statuses variable.
type Status struct {
	Data
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Triggers run for bodies carrying the status.
	Triggers []Trigger `json:"triggers,omitempty"`
}

// Claim is a kind of fact a knower can hold, such as a material claim. Each claim needs the text
// "text.knowledge.<name>" (see kernel.KnowledgeTextID) that reports it in the log.
type Claim struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Value says what a fact's value of this claim holds; empty means a literal, shown as it is.
	Value ValueKind `json:"value,omitempty"`
}

// ValueKind says what a fact's value holds and how it is shown.
type ValueKind string

// Value kinds of a claim.
const (
	// ValueMaterial is a material ID, shown as the material's name.
	ValueMaterial ValueKind = "material"
	// ValueText is a text ID, shown rendered.
	ValueText ValueKind = "text"
)

// Affordance is something a landmark gives, which an agent plans toward when a goal needs it.
type Affordance struct {
	Data
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Item is an item tag. A source or container that gives this affordance is seen to give it only
	// while it holds an item with the tag, so an empty cistern stops giving water.
	Item string `json:"item,omitempty"`
	// Room makes the affordance seen only while the thing has room for one more item: a container
	// under its capacity, or a source under its max. A full store stops giving it.
	Room bool `json:"room,omitempty"`
}

// Origin is where a fact came from, such as a sweep.
type Origin struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
}

// Language is a tongue an agent can know. Telling needs one both know.
type Language struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
}

// LanguageSkill is how well an agent knows a language.
type LanguageSkill struct {
	// Language is a "language." ID.
	Language kernel.ContentID `json:"language"`
	// Level runs from 1 to the number of agents.language_shares.
	Level int `json:"level"`
}

// KnowledgeConfig is the numbers of every knower's memory.
type KnowledgeConfig struct {
	// Cap is how many facts a knower outside the controlled party keeps; past it the least
	// confident, then the oldest, is forgotten.
	Cap int `json:"cap"`
	// NeverForgets is the tag ("tag" name from the schema) of a knower that keeps every fact: the
	// cap does not apply to it, and what it learns is noticed.
	NeverForgets string `json:"never_forgets,omitempty"`
}

// AgentsConfig is the numbers and claims of agents' minds, and the numbers every agent shares.
type AgentsConfig struct {
	// Weight is an Expr over WeightEnv: an individual's weight on a drive, drawn once when it spawns
	// around its template's typical weight. Required when any template lists drives.
	Weight string `json:"weight,omitempty"`
	// Sight is the sight profile ("sight." ID) an agent sees by.
	Sight kernel.ContentID `json:"sight"`
	// AtClaim is the claim ("claim." ID) an agent records for where it saw a body, and DeadClaim the
	// one for seeing it dead. Empty means that sighting is not recorded.
	AtClaim   kernel.ContentID `json:"at_claim,omitempty"`
	DeadClaim kernel.ContentID `json:"dead_claim,omitempty"`
	// SeenOrigin is the origin ("origin." ID) of what an agent sees, and SeenConfidence how sure of
	// it the agent is, from 0 to 1.
	SeenOrigin     kernel.ContentID `json:"seen_origin,omitempty"`
	SeenConfidence float64          `json:"seen_confidence"`
	// GivesClaim is the claim an agent records for what a landmark it sees gives, its value the
	// affordance IDs joined by commas; where the landmark is goes under AtClaim. Empty records neither.
	GivesClaim kernel.ContentID `json:"gives_claim,omitempty"`
	// GroundClaim is the claim an agent records for how decayed the ground is at a cell, its value the
	// world geography's decay level there: for the cell it stands in, and for the nearest open cell it
	// sees at each other level. Empty records none.
	GroundClaim kernel.ContentID `json:"ground_claim,omitempty"`
	// NearRadius is how many cells away, at most, an agent believes a landmark is for it to be near.
	NearRadius int `json:"near_radius,omitempty"`
	// Met is an Expr bool over DriveEnv: whether an agent believes a drive it carries is met. Required
	// when an operator or goal names drive_met.
	Met string `json:"met,omitempty"`
	// KeepBonus is added to the score of the goal an agent already has, so it keeps it unless another
	// clearly beats it.
	KeepBonus float64 `json:"keep_bonus,omitempty"`
	// HostileTicks is how many ticks after seeing a body an agent still believes it is near, while the
	// agent stands within its sight radius of where it was seen. Zero means no hostile is ever believed near.
	HostileTicks int `json:"hostile_ticks,omitempty"`
	// ThinkTicks is how many ticks pass between an agent's choices of goal. It must be at least 1
	// when any goal exists.
	ThinkTicks int `json:"think_ticks,omitempty"`
	// FarTicks is how many ticks pass between the decisions of an agent far from every party member,
	// which world.near_chunks says. It must be at least 1 when any goal exists.
	FarTicks int `json:"far_ticks,omitempty"`
	// ChatGoal is the goal ("goal." ID) an agent has while it tells a near agent what it knows, and
	// ChatAction the action ("action." ID) it takes to do so. Empty means agents tell nothing.
	ChatGoal   kernel.ContentID `json:"chat_goal,omitempty"`
	ChatAction kernel.ContentID `json:"chat_action,omitempty"`
	// ToldOrigin is the origin of a fact an agent was told, and ToldConfidence the share of its
	// confidence the fact keeps when told, above 0 and at most 1.
	ToldOrigin     kernel.ContentID `json:"told_origin,omitempty"`
	ToldConfidence float64          `json:"told_confidence,omitempty"`
	// LanguageShares is, for each language level from 1, the share of its confidence a told fact
	// keeps when the lower of the two levels is that one. Each is above 0 and at most 1, and none is
	// below the one before. Empty means no languages: anyone can tell anyone.
	LanguageShares []float64 `json:"language_shares,omitempty"`
	// GoapNodes is how many states the goap planner expands before it gives up on a goal, GoapDepth
	// the most steps it plans, and GoapCache how many plans it remembers. All must be at least 1 when
	// a template or spawn uses the goap planner.
	GoapNodes int `json:"goap_nodes,omitempty"`
	GoapDepth int `json:"goap_depth,omitempty"`
	GoapCache int `json:"goap_cache,omitempty"`
	// TracePlans logs a line for every plan an agent adopts, naming its goal and steps.
	TracePlans bool `json:"trace_plans,omitempty"`
}

// Material is a substance things are made of.
type Material struct {
	Data
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Triggers run for parts made of the material.
	Triggers []Trigger `json:"triggers,omitempty"`
}

// Type is what a form carries into the part it lands on, such as Cut or Soak. Not every type does
// damage. Code knows nothing of any one type:
// what it needs and what it does are its data and mods.
type Type struct {
	Data
	Mods
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
}

// Item is something the inventory carries.
type Item struct {
	Data
	Mods
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Bound means tied to one person, e.g. a name or a keepsake.
	Bound bool `json:"bound"`
	// Part is the part template ("part." ID) an item becomes when grafted on; only such an item has one.
	Part *kernel.ContentID `json:"part,omitempty"`
	// Triggers run for holders of the item.
	Triggers []Trigger `json:"triggers,omitempty"`
	// OnConsume are the effects of consuming one, on the body that consumes it.
	OnConsume []EffectRef `json:"on_consume,omitempty"`
}

// Faction is a side. Hostility is not symmetric unless both sides list each other.
type Faction struct {
	Data
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// HostileTo holds faction IDs.
	HostileTo []kernel.ContentID `json:"hostile_to"`
}

// StackDef is some of an item a template starts with.
type StackDef struct {
	// Item names the item by its ID.
	Item kernel.ContentID `json:"item"`
	// Count is at least 1.
	Count int `json:"count"`
}

// SourceDef is what a source holds and how fast it refills.
type SourceDef struct {
	// Item names the item by its ID.
	Item kernel.ContentID `json:"item"`
	// Max is the most stock the source holds; at least 1.
	Max int `json:"max"`
	// Refill is an Expr with RefillEnv: the stock that comes back at each phase boundary, never
	// negative. The stock never goes above Max.
	Refill string `json:"refill"`
}

// Terrain is what one cell of the world is made of: solid (clay, rock) or open (air, later water).
type Terrain struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Solid blocks movement and can be stood on.
	Solid bool `json:"solid"`
	// Opaque blocks sight.
	Opaque bool `json:"opaque"`
	// FloorGlyph is drawn when you stand on it.
	FloorGlyph string `json:"floor_glyph,omitempty"`
	// WallGlyph is drawn when it bounds open space.
	WallGlyph string `json:"wall_glyph,omitempty"`
	Color     string `json:"color,omitempty"`
	// MoveCost is an Expr with MoveEnv: ticks to walk on top of it; required when solid.
	MoveCost string `json:"move_cost,omitempty"`
}

// Calendar says how ticks group into phases and days. A day is its phases in
// order, and lasts as many ticks as they add up to.
type Calendar struct {
	// Phases are in order; at least one.
	Phases []Phase `json:"phases"`
	// Exports says when the deep is exported and regenerated.
	Exports ExportSchedule `json:"exports"`
}

// ExportSchedule sets the irregular days on which the world exports.
type ExportSchedule struct {
	// FirstDay is the day of the first export, counting from 1.
	FirstDay int `json:"first_day"`
	// MinGap and MaxGap bound the days between one export and the next, both at least 1.
	MinGap int `json:"min_gap"`
	MaxGap int `json:"max_gap"`
}

// Phase is one part of the day, such as dawn.
type Phase struct {
	// ID is like "phase.dawn".
	ID kernel.ContentID `json:"id"`
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Ticks is how long the phase lasts; at least 1.
	Ticks int64 `json:"ticks"`
}

// Appearance is how an entity is drawn.
type Appearance struct {
	// One grapheme, for the terminal
	Glyph  string `json:"glyph"`
	Color  string `json:"color,omitempty"`
	Sprite string `json:"sprite,omitempty"`
}

// Grant is something a part gives its body: the ability to act, to aim, or speed.
type Grant struct {
	// "action" | "targeting" | "speed"
	Kind string `json:"kind"`
	// Speed amount; ignored for the others
	Value int `json:"value,omitempty"`
}

// Template is a bag of optional components. A nil field means "no such component".
type Template struct {
	Data
	Appearance *Appearance `json:"appearance,omitempty"`
	Party      *PartyDef   `json:"party,omitempty"`
	Actor      *ActorDef   `json:"actor,omitempty"`
	// Mind is how a body run by the mind controller plans.
	Mind *MindDef `json:"mind,omitempty"`
	// Actions lists the actions a body of this template knows, as "action." IDs.
	Actions []kernel.ContentID `json:"actions,omitempty"`
	// Name is the text ID of the entity's name, for display.
	Name *kernel.ContentID `json:"name,omitempty"`
	// Body is the body plan ("body." ID) the entity is built from.
	Body *kernel.ContentID `json:"body,omitempty"`
	// Protected gives the entity plot armor: it is downed rather than killed.
	Protected bool `json:"protected,omitempty"`
	// Inventory is the inventory the entity starts with.
	Inventory []StackDef `json:"inventory,omitempty"`
	// Container gives the entity an inventory from the moment it spawns, even an empty one, so it is
	// a container before anyone puts something in it.
	Container bool `json:"container,omitempty"`
	// Capacity is the most items, counted across stacks, that a container holds; 0 means no limit.
	// Only a container has one.
	Capacity int `json:"capacity,omitempty"`
	// Source makes the entity a source of one item, which it starts full of.
	Source *SourceDef `json:"source,omitempty"`
	// Triggers react to events for the entities spawned from this template.
	Triggers []Trigger `json:"triggers,omitempty"`
	// Faction is the side ("faction." ID) a body of this template fights for.
	Faction *kernel.ContentID `json:"faction,omitempty"`
	// Drives maps each drive ID a body of this template carries to its typical weight, which each
	// individual's own weight is drawn around.
	Drives map[string]float64 `json:"drives,omitempty"`
	// Affordances are what an entity of this template gives from the moment it spawns, as
	// "affordance." IDs, which makes it a landmark.
	Affordances []kernel.ContentID `json:"affordances,omitempty"`
	// Recruit makes a body of this template hirable by a party.
	Recruit *RecruitDef `json:"recruit,omitempty"`
}

// RecruitDef is what a hirable person wants and brings.
type RecruitDef struct {
	// Wants are the item tags the person is paid in, each with the count one payment asks of it.
	Wants []WantDef `json:"wants"`
	// Worth scales a payment into the bundle hiring asks, rounded up.
	Worth float64 `json:"worth"`
}

// WantDef is a count of the items that carry a tag.
type WantDef struct {
	// Tag is one of vocabulary.tags.items.
	Tag   string `json:"tag"`
	Count int    `json:"count"`
}

// TriggerRole is which subject of an event a trigger's entity must be.
type TriggerRole string

// Roles a trigger's entity may play in the event.
const (
	RoleSource TriggerRole = "source"
	RoleTarget TriggerRole = "target"
	RolePart   TriggerRole = "part"
	RoleAny    TriggerRole = "any"
)

// triggerRoles lists the roles a trigger may name, for bundles built in Go, which skip the schema.
func triggerRoles() []TriggerRole { return []TriggerRole{RoleSource, RoleTarget, RolePart, RoleAny} }

// Trigger says "when this event happens to me, if this holds, do these effects". It lives on a
// template, material, status or item; the entities that carry that thing run it.
type Trigger struct {
	// On is an event kind, e.g. "combat.part_severed".
	On string `json:"on"`
	// If is an Expr bool over EffectEnv; empty means always.
	If string `json:"if"`
	// Do lists effects to apply, with the event's subjects as source, target and part.
	Do   []EffectRef `json:"do"`
	Role TriggerRole `json:"role"`
}

// WorldTrigger says "when this event happens, if this holds, do these effects", for the world
// rather than for an entity. The effects see the event's params as choices and no subjects.
type WorldTrigger struct {
	// On is an event kind, e.g. "clock.day_started".
	On string `json:"on"`
	// If is an Expr bool over EffectEnv; empty means always.
	If string      `json:"if,omitempty"`
	Do []EffectRef `json:"do"`
}

// PartyDef makes a template a party: the member templates it brings with it.
type PartyDef struct {
	// Members are member templates, in party order; the first leads.
	Members []kernel.ContentID `json:"members"`
}

// PlanGlyphs are the plan view's glyphs for open cells higher and lower than the party.
type PlanGlyphs struct {
	Up   string `json:"up"`
	Down string `json:"down"`
}

// PlanRise gives the cut-offs, in cells above the party, at which a cell draws at normal weight
// and at bold weight; a smaller rise draws dim.
type PlanRise struct {
	Normal int `json:"normal"`
	Bold   int `json:"bold"`
}

// MoveProfile bounds how far a body can climb or fall in one step, in cells.
type MoveProfile struct {
	MaxStepUp   int `json:"max_step_up"`
	MaxStepDown int `json:"max_step_down"`
	// MaxDrop is the farthest fall that still lands; a fall deeper than MaxStepDown is a drop.
	MaxDrop int `json:"max_drop"`
}

// SightProfile is how far a body sees: Radius hexes across, and Depth depths up and down. Opaque
// terrain blocks it.
type SightProfile struct {
	Radius int `json:"radius"`
	Depth  int `json:"depth"`
}

// PartyConfig holds the numbers every party shares.
type PartyConfig struct {
	// Slots is how many fighters fight at a time.
	Slots int `json:"slots"`
	// Sight is the sight profile ("sight." ID) the party sees by.
	Sight kernel.ContentID `json:"sight"`
	// PlanRange is how many steps of walking from the focus the plan view draws reachable floor.
	PlanRange int `json:"plan_range"`
	// PlanGlyphs are the glyphs the plan view draws for open cells above and below the party.
	PlanGlyphs PlanGlyphs `json:"plan_glyphs"`
	// PlanRise sets how bold a cell above the party draws.
	PlanRise PlanRise `json:"plan_rise"`
	// Move is the move profile the party's members step by.
	Move kernel.ContentID `json:"move"`
	// ClimbCost is an Expr with SpeedEnv: ticks added to each step up, on top of the timeline's
	// step_ticks. Climbing costs more than descending on purpose. Empty means no extra cost.
	ClimbCost string `json:"climb_cost,omitempty"`
	// IndividualOnAlert says whether an alert switches the party to individual control, and back
	// when it ends.
	IndividualOnAlert bool `json:"individual_on_alert"`
	// WakeTicks is how long a wiped-out party is out before it wakes at its last rest place.
	WakeTicks int64 `json:"wake_ticks"`
	// FollowAction is the action ("action." ID) a follower steps with; it targets a direction.
	FollowAction kernel.ContentID `json:"follow_action"`
}

// CombatConfig is the numbers of alert and death.
type CombatConfig struct {
	// CalmTicks is how long no hostile may be in sight before an alert ends.
	CalmTicks int64 `json:"calm_ticks"`
	// StillTicks is how long a creature with no mind of its own keeps still before it looks again.
	StillTicks int64 `json:"still_ticks"`
	// Sight is the sight profile ("sight." ID) a member looks for hostiles by, and the bodies view
	// shows what it sees.
	Sight kernel.ContentID `json:"sight"`
	// SelectorSight is the sight profile the body selectors (allies, enemies, witnesses, ...) see by.
	SelectorSight kernel.ContentID `json:"selector_sight"`
	// CorpseGlyph and CorpseColor are how a dead body is drawn.
	CorpseGlyph string `json:"corpse_glyph"`
	CorpseColor string `json:"corpse_color"`
	// AIScore is an Expr over ScoreEnv that rates an intent for a hunting creature: the highest wins.
	AIScore string `json:"ai_score"`
	// Aims is an Expr bool over GrantEnv: whether a body can pick its target. One that cannot swings
	// at random among what it could hit.
	Aims string `json:"aims"`
	// AttackTag is the action tag that marks the actions a hunting creature attacks with.
	AttackTag string `json:"attack_tag"`
	// StepAction is the action ("action." ID) a hunting creature closes in with; it targets a direction.
	StepAction kernel.ContentID `json:"step_action"`
	// MaterialClaim is the claim ("claim." ID) that says what a part is made of, so the bodies view
	// can show "?" until the party has learned it. Empty means no material is ever known.
	MaterialClaim kernel.ContentID `json:"material_claim"`
}

// LayerDef is one depth of a place. Rows use odd-r offset layout, one character per cell; a space
// leaves the world's fill.
type LayerDef struct {
	Depth int      `json:"depth"`
	Rows  []string `json:"rows"`
}

// WorldDef is the size of the one world and what fills the cells no place covers.
type WorldDef struct {
	// Cols and Rows are hexes across, in odd-r offset, from column 0 and row 0.
	Cols int `json:"cols"`
	Rows int `json:"rows"`
	// MinDepth and MaxDepth are inclusive.
	MinDepth int `json:"min_depth"`
	MaxDepth int `json:"max_depth"`
	// Fill is the terrain of every cell no place covers: solid clay until generation carves the deep.
	Fill kernel.ContentID `json:"fill"`
	// Edge is the terrain beyond the bounds. It must be solid and opaque.
	Edge kernel.ContentID `json:"edge"`
	// Open is the terrain of a marked cell.
	Open kernel.ContentID `json:"open"`
	// Geography builds the cells no place covers ("geography." ID). Empty leaves them all Fill.
	Geography kernel.ContentID `json:"geography,omitempty"`
	// KeepAround names the declared relation whose holders the world is kept around: a placed entity
	// with a target for it keeps its near chunks loaded, and an export keeps its pocket as it was.
	KeepAround string `json:"keep_around,omitempty"`
	// ChunkBudget is the most chunks kept in memory; chunks far from everything KeepAround keeps are
	// dropped past it. 0 keeps every chunk.
	ChunkBudget int `json:"chunk_budget,omitempty"`
	// NearChunks is the radius in chunks around each entity KeepAround keeps whose chunks are never
	// dropped.
	NearChunks int `json:"near_chunks,omitempty"`
	// PocketChunks is the radius in chunks around each entity KeepAround keeps that stays as it was when
	// an export regenerates the deep.
	PocketChunks int `json:"pocket_chunks,omitempty"`
	// PocketExits is the most ways out of the pocket that the regenerated deep is joined to. A world with
	// a geography needs at least 1.
	PocketExits int `json:"pocket_exits,omitempty"`
	// PocketReach is how far, in chunks, a body left standing in the regenerated deep may be moved to
	// open ground. A world with a geography needs at least 1.
	PocketReach int `json:"pocket_reach,omitempty"`
	// LayAttempts is how many layouts of a settlement are drawn, the stream moving on each one,
	// before laying it fails. A world with settlements needs at least 1.
	LayAttempts int `json:"lay_attempts,omitempty"`
	// LandmarkTries is how many positions a geography's landmark draws before placing it fails. A world
	// whose geography has landmarks needs at least 1.
	LandmarkTries int `json:"landmark_tries,omitempty"`
}

// GeographyDef lists the stages that build chunks of one kind of ground, in order.
type GeographyDef struct {
	Stages []StageDef `json:"stages"`
	// Spawns is what lives on the generated ground: each entry can start a body of its template on any
	// open cell with solid ground below, within its depth band.
	Spawns []GeographySpawn `json:"spawns,omitempty"`
	// Decay changes the solid ground the stages leave, by depth and export count. Empty leaves it as it is.
	Decay *DecayDef `json:"decay,omitempty"`
	// Landmarks are pieces set into the deep near a settlement, laid from the world seed alone so that an
	// export never moves them. Each is fixed ground, and its doors are openings onto the generated deep.
	Landmarks []GeographyLandmark `json:"landmarks,omitempty"`
}

// GeographyLandmark is one piece the geography sets into the deep, such as a lake outside a town.
type GeographyLandmark struct {
	// Piece is the "piece." ID to stamp.
	Piece kernel.ContentID `json:"piece"`
	// Near is the "settlement." ID the piece lies near.
	Near kernel.ContentID `json:"near"`
	// MinDistance and MaxDistance bound how far the piece's column 0, row 0 lies from the settlement's
	// centre, in hexes, both inclusive. MinDistance must exceed the settlement's radius plus one.
	MinDistance int `json:"min_distance"`
	MaxDistance int `json:"max_distance"`
	// MinDepth and MaxDepth bound the world depth the piece is stamped at, both inclusive.
	MinDepth int `json:"min_depth"`
	MaxDepth int `json:"max_depth"`
}

// DecayDef says how decayed the generated ground is at a depth, and what decayed ground is made of.
type DecayDef struct {
	// Level is a formula over DecayEnv giving a whole number: 0 leaves the ground as it is, and level n
	// turns it into Terrains[n-1], or the last terrain once n passes the list.
	Level string `json:"level"`
	// Terrains are solid terrain IDs, from the least decayed to the most.
	Terrains []kernel.ContentID `json:"terrains"`
}

// GeographySpawn is one kind of creature a geography starts with.
type GeographySpawn struct {
	// Template is the "template." ID of the body to spawn.
	Template kernel.ContentID `json:"template"`
	// Weight is the template's share among the entries that apply to a cell.
	Weight float64 `json:"weight"`
	// MinDepth and MaxDepth bound the depths the entry applies at, both inclusive.
	MinDepth int `json:"min_depth"`
	MaxDepth int `json:"max_depth"`
	// Density is in [0, 1]: how likely a cell the entry applies to is to start a body, before the entry's
	// weight shares that chance with the other entries that apply there.
	Density float64 `json:"density"`
	// Mind, when set, gives some of the entry's individuals a planner of their own. The template must
	// have a mind.
	Mind *SpawnMind `json:"mind,omitempty"`
}

// SpawnMind picks which individuals of a spawn entry plan differently from their template.
type SpawnMind struct {
	// Planner names a registered planner.
	Planner string `json:"planner"`
	// Chance is in [0, 1]: how likely each individual is to get the planner.
	Chance float64 `json:"chance"`
}

// StageDef names a registered gen stage and its numbers. Whether the stage takes those params is the
// stage's to check, against the stage registry.
type StageDef struct {
	// Stage is the registered stage's name, such as "caves".
	Stage  string             `json:"stage"`
	Params map[string]float64 `json:"params,omitempty"`
}

// PlaceDef is a piece of hand-made world, such as a town or a set piece, set at a fixed position.
type PlaceDef struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// At is the world cell of the place's column 0, row 0 and depth 0; layer depths are relative to it.
	At     PlaceAt    `json:"at"`
	Layers []LayerDef `json:"layers"`
	// Legend maps one character to a terrain ID.
	Legend map[string]kernel.ContentID `json:"legend"`
	// Marks maps one character to a mark name, such as "@": "party_start". A mark name is unique
	// within its place, and a marked cell holds the world's Open terrain.
	Marks map[string]string `json:"marks"`
	// Spawns maps a mark character to a template ("template." ID): a body of it is spawned at each
	// such character at the start, and the character may appear any number of times (at least once).
	// Each character must also be one of Marks, so the layers may use it.
	Spawns map[string]kernel.ContentID `json:"spawns,omitempty"`
	// Openings lists mark characters that stand where the place opens onto the generated deep:
	// generation carves a tunnel from each such cell. The character may appear any number of times (at least once)
	// and must be one of Marks and not one of Spawns.
	Openings []string `json:"openings,omitempty"`
	// Affordances maps a mark character to what each cell holding it gives ("affordance." IDs), such
	// as a graveyard's dead: the cell is a landmark with no body. The character may appear any number of
	// times (at least once) and must be one of Marks and neither a spawn nor an opening.
	Affordances map[string][]kernel.ContentID `json:"affordances,omitempty"`
}

// PieceDef is a small building block a town is laid out from, such as a house or a well: drawn like a
// place, but with no position of its own. It is stamped into the world at an offset and a rotation.
type PieceDef struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Layers are drawn with column 0, row 0 and depth 0 at the cell the piece is stamped at.
	Layers []LayerDef `json:"layers"`
	// Legend maps one character to a terrain ID.
	Legend map[string]kernel.ContentID `json:"legend"`
	// Marks maps one character to a mark name, unique within the piece. A marked cell holds the world's
	// Open terrain.
	Marks map[string]string `json:"marks"`
	// Spawns maps a mark character to a template ("template." ID), as a place's do: a body, container or
	// source of it starts at each such character.
	Spawns map[string]kernel.ContentID `json:"spawns,omitempty"`
	// Affordances maps a mark character to what each cell holding it gives ("affordance." IDs), as a
	// place's do.
	Affordances map[string][]kernel.ContentID `json:"affordances,omitempty"`
	// Doors lists mark characters that stand where the piece joins a street or another piece. The
	// character may appear any number of times (at least once) and must be one of Marks and neither a
	// spawn nor a landmark.
	Doors []string `json:"doors"`
}

// SettlementDef is a town the world builds from pieces, deterministically from the world seed: a street
// grown from the centre, with pieces attached at their doors. Its layout is fixed ground; its condition is
// not.
type SettlementDef struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// At is the world cell of the settlement's centre, where the first street piece is stamped.
	At SettlementAt `json:"at"`
	// Radius is how far from the centre, in hexes, any piece may reach.
	Radius int `json:"radius"`
	// Street is the piece the settlement grows from, and the only one its ways out leave from. It must
	// also be one of Pieces.
	Street kernel.ContentID `json:"street"`
	// Pieces maps each piece the settlement may use ("piece." IDs) to how often.
	Pieces map[string]SettlementPiece `json:"pieces"`
	// Exits is how many ways out to the generated deep the settlement has, each a street door left open.
	Exits int `json:"exits"`
	// LandmarkMin maps an affordance ("affordance." ID) to the fewest landmark cells giving it that the
	// settlement must contain. Laying it out fails when the pieces cannot meet it.
	LandmarkMin map[string]int `json:"landmark_min,omitempty"`
}

// SettlementAt is a world cell in odd-r offset.
type SettlementAt struct {
	Col   int `json:"col"`
	Row   int `json:"row"`
	Depth int `json:"depth"`
}

// SettlementPiece says how often a settlement uses one piece.
type SettlementPiece struct {
	// Weight is the piece's share when the layout picks the next piece; at least 1.
	Weight int `json:"weight"`
	// Count is the most times the settlement uses the piece; at least 1.
	Count int `json:"count"`
}

// Layout is how a place or a piece is drawn, apart from where it stands. Openings belong to places and
// Doors to pieces; the other is empty.
type Layout struct {
	Layers      []LayerDef                    `json:"layers"`
	Legend      map[string]kernel.ContentID   `json:"legend"`
	Marks       map[string]string             `json:"marks"`
	Spawns      map[string]kernel.ContentID   `json:"spawns,omitempty"`
	Affordances map[string][]kernel.ContentID `json:"affordances,omitempty"`
	Openings    []string                      `json:"openings,omitempty"`
	Doors       []string                      `json:"doors,omitempty"`
}

// Layout returns the place's drawing. Its maps and slices are shared: don't change them.
func (d PlaceDef) Layout() Layout {
	return Layout{
		Layers: d.Layers, Legend: d.Legend, Marks: d.Marks, Spawns: d.Spawns,
		Affordances: d.Affordances, Openings: d.Openings,
	}
}

// Layout returns the piece's drawing. Its maps and slices are shared: don't change them.
func (d PieceDef) Layout() Layout {
	return Layout{
		Layers: d.Layers, Legend: d.Legend, Marks: d.Marks, Spawns: d.Spawns,
		Affordances: d.Affordances, Doors: d.Doors,
	}
}

// PlaceAt is a world cell in odd-r offset. Row must be even, so the place's odd rows stay odd in the world.
type PlaceAt struct {
	Col   int `json:"col"`
	Row   int `json:"row"`
	Depth int `json:"depth"`
}

// Start is the scenario a new game begins with: a party placed at a mark of a place.
type Start struct {
	Place kernel.ContentID `json:"place"`
	// The party's leader stands on this mark of the place; the others nearest it.
	Mark string `json:"mark"`
	// Party names the party template to spawn.
	Party kernel.ContentID `json:"party"`
}

// TimelineConfig holds the numbers of the shared timeline.
type TimelineConfig struct {
	// StepTicks is an Expr with SpeedEnv: base ticks a step keeps its channels busy.
	StepTicks string `json:"step_ticks"`
	// Speed is an Expr over GrantEnv: a body's speed, from the grants of its functioning parts.
	Speed string `json:"speed"`
	// DefaultSpeed is for entities whose speed nothing else provides.
	DefaultSpeed int `json:"default_speed"`
	// WindowTicks is how far ahead the timeline view looks.
	WindowTicks int64 `json:"window_ticks"`
	// Channels says what can be busy besides an agent itself.
	Channels ChannelsDef `json:"channels"`
}

// ChannelsDef declares an agent's channels: the agent, then each entity related to it by Relation,
// in UID order. Actions pick channels by these tags.
type ChannelsDef struct {
	// Relation names the link from a channel to the agent it belongs to, such as "part_of".
	Relation string `json:"relation"`
	// Agent is the tag of the agent's own channel.
	Agent string `json:"agent"`
	// Related is the tag every related channel carries, beside its own tags.
	Related string `json:"related"`
	// GrantPrefix prefixes each kind a related channel grants, so "grant:" tags an arm "grant:action".
	GrantPrefix string `json:"grant_prefix"`
}

// ActorDef puts a template's entities on the timeline.
type ActorDef struct {
	// Controller is "player", "follow", "idle", ...
	Controller string `json:"controller"`
}

// MindDef says how a template's bodies plan.
type MindDef struct {
	// Planner names a registered planner, such as GOAP's or HTN's.
	Planner string `json:"planner"`
	// Languages are the languages a body of this template knows, and how well.
	Languages []LanguageSkill `json:"languages,omitempty"`
}

// EffectRef is one primitive invocation. Params are Expr sources evaluated with EffectEnv, or, for
// parameters the primitive declares as selectors or text, literal strings.
type EffectRef struct {
	Do     string            `json:"do"`
	Params map[string]string `json:"params"`
}

// Collection names a collection of records: "types", "items", ...
type Collection string

// Collections that hold records.
const (
	CollectionMaterials   Collection = "materials"
	CollectionTerrains    Collection = "terrains"
	CollectionText        Collection = "text"
	CollectionTemplates   Collection = "templates"
	CollectionActions     Collection = "actions"
	CollectionPlaces      Collection = "places"
	CollectionPieces      Collection = "pieces"
	CollectionParts       Collection = "parts"
	CollectionClaims      Collection = "claims"
	CollectionOrigins     Collection = "origins"
	CollectionLanguages   Collection = "languages"
	CollectionBodies      Collection = "bodies"
	CollectionTypes       Collection = "types"
	CollectionItems       Collection = "items"
	CollectionFactions    Collection = "factions"
	CollectionStatuses    Collection = "statuses"
	CollectionDrives      Collection = "drives"
	CollectionAffordances Collection = "affordances"
)

// TargetKind is what an action targets.
type TargetKind string

// Target kinds of an action.
const (
	TargetNone      TargetKind = "none"
	TargetSelf      TargetKind = "self"
	TargetDirection TargetKind = "direction"
	TargetBody      TargetKind = "body"
	TargetPart      TargetKind = "part"
	TargetAlly      TargetKind = "ally"
	TargetCell      TargetKind = "cell"
)

// targetKinds lists the target kinds an action may name, for bundles built in Go, which skip the
// schema.
func targetKinds() []TargetKind {
	return []TargetKind{TargetNone, TargetSelf, TargetDirection, TargetBody, TargetPart, TargetAlly, TargetCell}
}

// ActionDef is something a body does over time: a step, a swing, a graft taking both hands. It says
// which channels it occupies, how long it winds up and recovers, what it targets, and which effects
// apply when it starts and when it lands. Formulas are Expr sources over ActionEnv.
type ActionDef struct {
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Key is a short option-ID segment, e.g. "step", "strike".
	Key string `json:"key"`
	// Uses are the channels it occupies; every requirement must be met by free channels.
	Uses   []Requirement `json:"uses"`
	Target TargetKind    `json:"target"`
	// Targets narrows which bodies a body, ally or part action may be aimed at.
	Targets TargetFilter `json:"targets,omitempty"`
	// Range is in hexes, for body/part/ally/cell targets.
	Range int `json:"range,omitempty"`
	// Sight means the target must be visible from the source.
	Sight bool `json:"sight,omitempty"`
	// Choices are extra choices the player makes, by provider name, e.g. "type".
	Choices []string `json:"choices,omitempty"`
	// Requires is an Expr bool over ActionEnv.
	Requires string `json:"requires,omitempty"`
	// Windup is an Expr for ticks before it lands; 0 lands at once.
	Windup string `json:"windup"`
	// Recovery is an Expr for ticks the used channels stay busy after landing.
	Recovery string      `json:"recovery"`
	OnStart  []EffectRef `json:"on_start,omitempty"`
	OnLand   []EffectRef `json:"on_land,omitempty"`
	// Connects is an Expr bool evaluated when the action lands. Empty means "the target is still in
	// range (and in sight, if required)".
	Connects string `json:"connects,omitempty"`
	// Tags are free tags for rules and content: "attack", "movement", ...
	Tags []string `json:"tags,omitempty"`
}

// TargetFilter narrows an action's body targets by the tags on their templates. The zero filter
// allows any living body.
type TargetFilter struct {
	// Tags must all be on the target's template.
	Tags []string `json:"tags,omitempty"`
	// Not must all be absent from the target's template.
	Not []string `json:"not,omitempty"`
	// Corpse allows a dead body as well as a living one.
	Corpse bool `json:"corpse,omitempty"`
	// Thing also allows a source or container, which has a cell and no body.
	Thing bool `json:"thing,omitempty"`
}

// PartTemplate is one kind of body part. Material and integrity are copied onto each part spawned.
type PartTemplate struct {
	Data
	// Name is a text ID.
	Name kernel.ContentID `json:"name"`
	// Slot is "head", "arm", "legs", ...: free text, for display and grafting.
	Slot string `json:"slot"`
	// Material names the part's default material.
	Material  kernel.ContentID `json:"material"`
	Integrity int              `json:"integrity"`
	Grants    []Grant          `json:"grants"`
	Vital     bool             `json:"vital,omitempty"`
	// CrawlsAs is the template ("template." ID) a body made from this part by spawn_from_part takes
	// as its identity: its name, appearance, the actions it knows and its lists. Without it the body
	// is named for the part template and knows no actions.
	CrawlsAs kernel.ContentID `json:"crawls_as,omitempty"`
}

// BodyPlan lists the parts a body is built from, in order.
type BodyPlan struct {
	Parts []PlanPart `json:"parts"`
}

// PlanPart is one entry of a body plan.
type PlanPart struct {
	// Part names the part template to use.
	Part kernel.ContentID `json:"part"`
	// Material overrides the part's own, e.g. a clay arm.
	Material kernel.ContentID `json:"material,omitempty"`
}

// Requirement is one set of channels an action occupies.
type Requirement struct {
	// Tag is a channel tag: "body", "arm", "legs", "grant:action", ...
	Tag string `json:"tag"`
	// Count is how many such channels; 0 means every one the body has (at least one).
	Count int `json:"count"`
}

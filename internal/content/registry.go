package content

import (
	"io/fs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// The content records and the registry, kept at this path for the game; see the registry package.
type (
	ActionDef         = registry.ActionDef
	ActionEnv         = registry.ActionEnv
	ActorDef          = registry.ActorDef
	Affordance        = registry.Affordance
	AgentsConfig      = registry.AgentsConfig
	Appearance        = registry.Appearance
	BeliefEnv         = registry.BeliefEnv
	BodyEnv           = registry.BodyEnv
	BodyPlan          = registry.BodyPlan
	Bundle            = registry.Bundle
	Calendar          = registry.Calendar
	ChoiceDef         = registry.ChoiceDef
	Claim             = registry.Claim
	Collection        = registry.Collection
	CombatConfig      = registry.CombatConfig
	Condition         = registry.Condition
	Data              = registry.Data
	DecayDef          = registry.DecayDef
	DecayEnv          = registry.DecayEnv
	Does              = registry.Does
	Drive             = registry.Drive
	DriveEnv          = registry.DriveEnv
	DriveKind         = registry.DriveKind
	EffectEnv         = registry.EffectEnv
	EffectRef         = registry.EffectRef
	EffectSite        = registry.EffectSite
	EventDef          = registry.EventDef
	EventParamKind    = registry.EventParamKind
	ExportSchedule    = registry.ExportSchedule
	FactKind          = registry.FactKind
	FieldDef          = registry.FieldDef
	FieldKind         = registry.FieldKind
	Faction           = registry.Faction
	GeographyDef      = registry.GeographyDef
	GeographyLandmark = registry.GeographyLandmark
	GeographySpawn    = registry.GeographySpawn
	Goal              = registry.Goal
	GoalEnv           = registry.GoalEnv
	Grant             = registry.Grant
	GrantEnv          = registry.GrantEnv
	Item              = registry.Item
	KnowledgeConfig   = registry.KnowledgeConfig
	Language          = registry.Language
	LanguageSkill     = registry.LanguageSkill
	LayerDef          = registry.LayerDef
	Layout            = registry.Layout
	Material          = registry.Material
	MindDef           = registry.MindDef
	Mods              = registry.Mods
	Module            = registry.Module
	MoveEnv           = registry.MoveEnv
	MoveProfile       = registry.MoveProfile
	OfferEnv          = registry.OfferEnv
	Operator          = registry.Operator
	Origin            = registry.Origin
	PartTemplate      = registry.PartTemplate
	PartyConfig       = registry.PartyConfig
	PartyDef          = registry.PartyDef
	Phase             = registry.Phase
	PickerDef         = registry.PickerDef
	PieceDef          = registry.PieceDef
	PlaceAt           = registry.PlaceAt
	PlaceDef          = registry.PlaceDef
	PlanGlyphs        = registry.PlanGlyphs
	PlanPart          = registry.PlanPart
	PlanRise          = registry.PlanRise
	Recipe            = registry.Recipe
	RecipeStep        = registry.RecipeStep
	Record            = registry.Record
	RecruitDef        = registry.RecruitDef
	RefillEnv         = registry.RefillEnv
	Registry          = registry.Registry
	Requirement       = registry.Requirement
	SchemaDef         = registry.SchemaDef
	ScoreEnv          = registry.ScoreEnv
	SettlementAt      = registry.SettlementAt
	SettlementDef     = registry.SettlementDef
	SettlementPiece   = registry.SettlementPiece
	SightProfile      = registry.SightProfile
	SourceDef         = registry.SourceDef
	SpawnMind         = registry.SpawnMind
	SpeedEnv          = registry.SpeedEnv
	StackDef          = registry.StackDef
	StageDef          = registry.StageDef
	Start             = registry.Start
	StepDef           = registry.StepDef
	StepKind          = registry.StepKind
	Status            = registry.Status
	TargetFilter      = registry.TargetFilter
	TargetKind        = registry.TargetKind
	Template          = registry.Template
	Terrain           = registry.Terrain
	Threshold         = registry.Threshold
	TimelineConfig    = registry.TimelineConfig
	ChannelsDef       = registry.ChannelsDef
	Trigger           = registry.Trigger
	TriggerRole       = registry.TriggerRole
	TriggerSite       = registry.TriggerSite
	Type              = registry.Type
	ValueKind         = registry.ValueKind
	Vocabulary        = registry.Vocabulary
	WantDef           = registry.WantDef
	WeightEnv         = registry.WeightEnv
	WorldDef          = registry.WorldDef
)

// The constants of the registry package, kept at this path for the game.
const (
	CollectionActions     = registry.CollectionActions
	CollectionAffordances = registry.CollectionAffordances
	CollectionBodies      = registry.CollectionBodies
	CollectionClaims      = registry.CollectionClaims
	CollectionDrives      = registry.CollectionDrives
	CollectionFactions    = registry.CollectionFactions
	CollectionItems       = registry.CollectionItems
	CollectionLanguages   = registry.CollectionLanguages
	CollectionMaterials   = registry.CollectionMaterials
	CollectionOrigins     = registry.CollectionOrigins
	CollectionParts       = registry.CollectionParts
	CollectionPieces      = registry.CollectionPieces
	CollectionPlaces      = registry.CollectionPlaces
	CollectionStatuses    = registry.CollectionStatuses
	CollectionTemplates   = registry.CollectionTemplates
	CollectionTerrains    = registry.CollectionTerrains
	CollectionText        = registry.CollectionText
	CollectionTypes       = registry.CollectionTypes
	DriveDesire           = registry.DriveDesire
	DriveNeed             = registry.DriveNeed
	FactDriveMet          = registry.FactDriveMet
	FactHas               = registry.FactHas
	FactKnown             = registry.FactKnown
	FactNear              = registry.FactNear
	OwnerItem             = registry.OwnerItem
	OwnerMaterial         = registry.OwnerMaterial
	OwnerStatus           = registry.OwnerStatus
	OwnerTemplate         = registry.OwnerTemplate
	RoleAny               = registry.RoleAny
	RolePart              = registry.RolePart
	RoleSource            = registry.RoleSource
	RoleTarget            = registry.RoleTarget
	TargetAlly            = registry.TargetAlly
	TargetBody            = registry.TargetBody
	TargetCell            = registry.TargetCell
	TargetDirection       = registry.TargetDirection
	TargetNone            = registry.TargetNone
	TargetPart            = registry.TargetPart
	TargetSelf            = registry.TargetSelf
	ValueMaterial         = registry.ValueMaterial
	ValueText             = registry.ValueText
)

// Load is [registry.Load].
func Load(dir string) (*Registry, error) { return registry.Load(dir) }

// LoadFS is [registry.LoadFS].
func LoadFS(fsys fs.FS, dir string) (*Registry, error) { return registry.LoadFS(fsys, dir) }

// LoadBundle is [registry.LoadBundle].
func LoadBundle(dir string) (Bundle, error) { return registry.LoadBundle(dir) }

// New is [registry.New].
func New(bundle Bundle) (*Registry, error) { return registry.New(bundle) }

// Watch is [registry.Watch].
func Watch(dir string, onChange func(*Registry, error)) (stop func(), err error) {
	return registry.Watch(dir, onChange)
}

// EmptyRecord is [registry.EmptyRecord].
func EmptyRecord() Record { return registry.EmptyRecord() }

// GeographyPath is [registry.GeographyPath].
func GeographyPath(id kernel.ContentID, stage int) string { return registry.GeographyPath(id, stage) }

// RecruitBundle is [registry.RecruitBundle].
func RecruitBundle(def RecruitDef) []WantDef { return registry.RecruitBundle(def) }

// TriggerID is [registry.TriggerID].
func TriggerID(owner kernel.ContentID, index int) string { return registry.TriggerID(owner, index) }

package api

// Kinds of the events the engine's store emits.
const (
	SpawnedKind    = "store.spawned"
	DespawnedKind  = "store.despawned"
	TagExpiredKind = "store.tag_expired"
	ChangedKind    = "store.changed"
)

// Spawned reports that the store made an entity from a template.
type Spawned struct {
	Entity   UID       `json:"entity"`
	Template ContentID `json:"template"`
}

// EventKind implements [Event].
func (Spawned) EventKind() string { return SpawnedKind }

// Subjects implements [Subjected]: the entity is the target.
func (e Spawned) Subjects() map[string]UID { return map[string]UID{SubjectTarget: e.Entity} }

// Params implements [kernel.Params], so a trigger's formula reads the template as chosen.template.
func (e Spawned) Params() map[string]string { return map[string]string{"template": string(e.Template)} }

// Despawned reports that the store removed an entity.
type Despawned struct {
	Entity UID `json:"entity"`
}

// EventKind implements [Event].
func (Despawned) EventKind() string { return DespawnedKind }

// Subjects implements [Subjected]. The entity is gone by the time a trigger could fire for it.
func (e Despawned) Subjects() map[string]UID { return map[string]UID{SubjectTarget: e.Entity} }

// TagExpired reports that a timed tag ran out on an entity.
type TagExpired struct {
	Entity UID    `json:"entity"`
	Tag    string `json:"tag"`
}

// EventKind implements [Event].
func (TagExpired) EventKind() string { return TagExpiredKind }

// Subjects implements [Subjected]: the entity is the target.
func (e TagExpired) Subjects() map[string]UID { return map[string]UID{SubjectTarget: e.Entity} }

// Changed reports that a write changed a field the schema watches.
type Changed struct {
	Entity UID    `json:"entity"`
	Field  string `json:"field"`
}

// EventKind implements [Event].
func (Changed) EventKind() string { return ChangedKind }

// Subjects implements [Subjected]: the entity is the target.
func (e Changed) Subjects() map[string]UID { return map[string]UID{SubjectTarget: e.Entity} }

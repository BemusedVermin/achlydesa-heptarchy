package registry

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"text/template"

	"cuelang.org/go/cue"
	"cuelang.org/go/cue/cuecontext"
	"cuelang.org/go/cue/load"
	"github.com/expr-lang/expr"
	"github.com/expr-lang/expr/vm"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/kernel"
)

// idPattern is the shape of every content ID: dot-separated lower-case words.
var idPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*(\.[a-z][a-z0-9_]*)+$`)

// Load reads the CUE package in dir (normally content/data), validates it and builds the registry.
// Every problem found is reported, each naming its path.
func Load(dir string) (*Registry, error) {
	bundle, err := loadBundle(dir)
	if err != nil {
		return nil, err
	}
	return newRegistry(bundle)
}

// LoadFS is Load for the CUE package at dir inside fsys. A package that imports the generated
// schemas needs the module's cue.mod and those packages in fsys too.
func LoadFS(fsys fs.FS, dir string) (*Registry, error) {
	bundle, err := loadBundleFS(fsys, dir)
	if err != nil {
		return nil, err
	}
	return newRegistry(bundle)
}

// loadBundle serves a folder through the same loader as an embedded one. The file system is rooted
// at the nearest enclosing CUE module, so imports of the schemas resolve.
func loadBundle(dir string) (Bundle, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return Bundle{}, fmt.Errorf("content: resolve %q: %w", dir, err)
	}
	root := moduleRoot(abs)
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return Bundle{}, fmt.Errorf("content: resolve %q: %w", dir, err)
	}
	return loadBundleFS(os.DirFS(root), filepath.ToSlash(rel))
}

// moduleRoot returns the nearest folder at or above dir that holds a cue.mod, or dir itself.
func moduleRoot(dir string) string {
	for current := dir; ; {
		if info, err := os.Stat(filepath.Join(current, "cue.mod")); err == nil && info.IsDir() {
			return current
		}
		parent := filepath.Dir(current)
		if parent == current {
			return dir
		}
		current = parent
	}
}

func loadBundleFS(fsys fs.FS, dir string) (Bundle, error) {
	dir = path.Clean(dir)
	files, err := cueFiles(fsys, dir)
	if err != nil {
		return Bundle{}, err
	}
	config := &load.Config{FS: fsys, Dir: path.Join("/", dir), ModuleRoot: "/"}
	instances := load.Instances(files, config)
	if len(instances) != 1 {
		return Bundle{}, fmt.Errorf("content: expected one CUE package in %q, found %d", dir, len(instances))
	}
	if instances[0].Err != nil {
		return Bundle{}, fmt.Errorf("content: load %q: %w", dir, instances[0].Err)
	}
	value := cuecontext.New().BuildInstance(instances[0])
	if err := value.Validate(cue.Concrete(true)); err != nil {
		return Bundle{}, fmt.Errorf("content: validate %q: %w", dir, err)
	}
	var bundle Bundle
	if err := value.Decode(&bundle); err != nil {
		return Bundle{}, fmt.Errorf("content: decode %q: %w", dir, err)
	}
	if bundle.Modules, err = loadModules(fsys, dir, importedDirs(instances[0])); err != nil {
		return Bundle{}, err
	}
	return bundle, nil
}

// cueFiles lists every .cue file under dir, as paths relative to it in a stable order, so that
// subfolders such as places/ are part of the same data package.
func cueFiles(fsys fs.FS, dir string) ([]string, error) {
	var files []string
	err := fs.WalkDir(fsys, dir, func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || path.Ext(name) != ".cue" {
			return err
		}
		files = append(files, "./"+strings.TrimPrefix(strings.TrimPrefix(name, dir), "/"))
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("content: list %q: %w", dir, err)
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("content: no CUE files in %q", dir)
	}
	return files, nil
}

// newRegistry validates a decoded bundle, compiles its formulas and templates, and hashes it.
func newRegistry(bundle Bundle) (*Registry, error) {
	registry := &Registry{
		bundle:      bundle,
		moveCosts:   map[kernel.ContentID]*vm.Program{},
		decays:      map[kernel.ContentID]*vm.Program{},
		refills:     map[kernel.ContentID]*vm.Program{},
		templates:   map[kernel.ContentID]*template.Template{},
		actions:     map[kernel.ContentID]compiledAction{},
		offers:      map[string]*vm.Program{},
		mods:        map[kernel.ContentID]compiledMods{},
		drives:      map[kernel.ContentID]compiledDrive{},
		rulesUsed:   map[string]bool{},
		collections: collections(),
	}
	var problems []error
	problems = append(problems, registry.checkIDs()...)
	registry.buildRecords()
	registry.buildIDs()
	problems = append(problems, registry.compileSchema()...)
	problems = append(problems, registry.checkRules()...)
	problems = append(problems, registry.checkVocabulary()...)
	problems = append(problems, registry.compileText()...)
	problems = append(problems, registry.checkTextNames()...)
	problems = append(problems, registry.checkKnowledge()...)
	problems = append(problems, registry.checkCalendar()...)
	problems = append(problems, registry.checkTemplates()...)
	problems = append(problems, registry.checkBodies()...)
	problems = append(problems, registry.checkSources()...)
	problems = append(problems, registry.checkActions()...)
	problems = append(problems, registry.checkTypes()...)
	problems = append(problems, registry.checkChoices()...)
	problems = append(problems, registry.checkTemplateActions()...)
	problems = append(problems, registry.checkTriggers()...)
	problems = append(problems, registry.checkDrives()...)
	problems = append(problems, registry.checkAffordances()...)
	problems = append(problems, registry.checkMinds()...)
	problems = append(problems, registry.checkParty()...)
	problems = append(problems, registry.checkRecruits()...)
	problems = append(problems, registry.checkWorld()...)
	problems = append(problems, registry.checkPieces()...)
	problems = append(problems, registry.checkSettlements()...)
	problems = append(problems, registry.checkGeographies()...)
	problems = append(problems, registry.checkStart()...)
	problems = append(problems, registry.checkCombat()...)
	problems = append(problems, registry.checkTerrains()...)
	problems = append(problems, registry.checkMoves()...)
	problems = append(problems, registry.checkSights()...)
	problems = append(problems, registry.compileTimeline()...)
	problems = append(problems, registry.checkSteps()...)
	problems = append(problems, registry.checkEvents()...)
	if err := errors.Join(problems...); err != nil {
		return nil, fmt.Errorf("content: invalid: %w", err)
	}
	registry.warnUnusedRules()
	registry.rulesUsed = nil
	encoded, err := json.Marshal(bundle)
	if err != nil {
		return nil, fmt.Errorf("content: hash: %w", err)
	}
	sum := sha256.Sum256(encoded)
	registry.hash = hex.EncodeToString(sum[:])
	return registry, nil
}

// sortedKeys returns a map's keys in order so problems are reported deterministically.
func sortedKeys[V any](m map[string]V) []string { return slices.Sorted(maps.Keys(m)) }

// checkID reports a key that is not a well-formed ID of the given kind ("material", "terrain", "text").
func checkID(collection, key, kind string) error {
	if !idPattern.MatchString(key) {
		return fmt.Errorf("%s[%q]: id does not match %s", collection, key, idPattern)
	}
	if !strings.HasPrefix(key, kind+".") {
		return fmt.Errorf("%s[%q]: id must start with %q", collection, key, kind+".")
	}
	return nil
}

// checkKnowledge checks that claims and origins name existing text, and that every claim has the
// text that reports it in the log, then the numbers and claims of memory and sight.
func (r *Registry) checkKnowledge() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Claims) {
		p.text(fmt.Sprintf("claims[%q].name", key), r.bundle.Claims[key].Name)
		p.text(fmt.Sprintf("claims[%q] log text", key), kernel.KnowledgeTextID(kernel.ContentID(key)))
	}
	for _, key := range sortedKeys(r.bundle.Origins) {
		p.text(fmt.Sprintf("origins[%q].name", key), r.bundle.Origins[key].Name)
	}
	for _, key := range sortedKeys(r.bundle.Languages) {
		p.text(fmt.Sprintf("languages[%q].name", key), r.bundle.Languages[key].Name)
	}
	if r.bundle.Knowledge.Cap < 1 {
		p.addf("knowledge.cap: must be at least 1, got %d", r.bundle.Knowledge.Cap)
	}
	if tag := r.bundle.Knowledge.NeverForgets; tag != "" {
		if _, declared := r.Schema().TagID(tag); !declared {
			p.addf("knowledge.never_forgets: no schema tag %q", tag)
		}
	}
	agents := r.bundle.Agents
	ref(p, r.bundle.Sights, "agents.sight", "sight", agents.Sight)
	if agents.SeenConfidence < 0 || agents.SeenConfidence > 1 {
		p.addf("agents.seen_confidence: must be from 0 to 1, got %v", agents.SeenConfidence)
	}
	if agents.AtClaim != "" {
		ref(p, r.bundle.Claims, "agents.at_claim", "claim", agents.AtClaim)
	}
	if agents.DeadClaim != "" {
		ref(p, r.bundle.Claims, "agents.dead_claim", "claim", agents.DeadClaim)
	}
	if agents.GivesClaim != "" {
		ref(p, r.bundle.Claims, "agents.gives_claim", "claim", agents.GivesClaim)
		if agents.AtClaim == "" {
			p.addf("agents.gives_claim: needs at_claim, to record where the landmark is")
		}
	}
	if agents.GroundClaim != "" {
		ref(p, r.bundle.Claims, "agents.ground_claim", "claim", agents.GroundClaim)
	}
	if agents.AtClaim != "" || agents.DeadClaim != "" || agents.GroundClaim != "" {
		ref(p, r.bundle.Origins, "agents.seen_origin", "origin", agents.SeenOrigin)
	}
	if agents.ChatGoal != "" || agents.ChatAction != "" {
		ref(p, r.bundle.Goals, "agents.chat_goal", "goal", agents.ChatGoal)
		ref(p, r.bundle.Actions, "agents.chat_action", "action", agents.ChatAction)
		ref(p, r.bundle.Origins, "agents.told_origin", "origin", agents.ToldOrigin)
		if agents.ToldConfidence <= 0 || agents.ToldConfidence > 1 {
			p.addf("agents.told_confidence: must be above 0 and at most 1, got %v", agents.ToldConfidence)
		}
	}
	for level, share := range agents.LanguageShares {
		if share <= 0 || share > 1 || (level > 0 && share < agents.LanguageShares[level-1]) {
			p.addf("agents.language_shares[%d]: must be above 0, at most 1 and not below the level before, got %v",
				level, share)
		}
	}
	if len(agents.LanguageShares) > 0 && len(r.bundle.Languages) == 0 {
		p.addf("agents.language_shares: needs at least one language")
	}
	return p.errs
}

// checkCrawlsAs checks the template a crawling part acts as. It must exist, and declare none of the
// fields spawn_from_part would ignore: the part is its whole body, the effect's parameters give its
// faction and controller, and only its identity and appearance come from the template.
func (r *Registry) checkCrawlsAs(path string, id kernel.ContentID) []error {
	p := r.problems()
	def, ok := ref(p, r.bundle.Templates, path+".crawls_as", "template", id)
	if !ok {
		return p.errs
	}
	ignored := map[string]bool{
		"body":        def.Body != nil,
		"party":       def.Party != nil,
		"actor":       def.Actor != nil,
		"faction":     def.Faction != nil,
		"protected":   def.Protected,
		"inventory":   len(def.Inventory) > 0,
		"container":   def.Container,
		"triggers":    len(def.Triggers) > 0,
		"drives":      len(def.Drives) > 0,
		"affordances": len(def.Affordances) > 0,
		"source":      def.Source != nil,
	}
	for _, field := range sortedKeys(ignored) {
		if ignored[field] {
			p.addf("%s.crawls_as: template %q sets %s, which a crawling part ignores", path, id, field)
		}
	}
	return p.errs
}

// checkBodies checks every part template and body plan: references, integrity and grant kinds.
func (r *Registry) checkBodies() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Parts) {
		part := r.bundle.Parts[key]
		path := fmt.Sprintf("parts[%q]", key)
		p.text(path+".name", part.Name)
		if part.Slot == "" {
			p.addf("%s.slot: required", path)
		}
		ref(p, r.bundle.Materials, path+".material", "material", part.Material)
		if part.Integrity < 1 {
			p.addf("%s.integrity: must be at least 1, got %d", path, part.Integrity)
		}
		for i, grant := range part.Grants {
			if grant.Kind == "" {
				p.addf("%s.grants[%d].kind: required", path, i)
			}
		}
		if part.CrawlsAs != "" {
			p.add(r.checkCrawlsAs(path, part.CrawlsAs)...)
		}
	}
	for _, key := range sortedKeys(r.bundle.Bodies) {
		plan := r.bundle.Bodies[key]
		path := fmt.Sprintf("bodies[%q].parts", key)
		if len(plan.Parts) == 0 {
			p.addf("%s: a body needs at least one part", path)
		}
		for i, entry := range plan.Parts {
			ref(p, r.bundle.Parts, fmt.Sprintf("%s[%d].part", path, i), "part", entry.Part)
			if entry.Material != "" {
				ref(p, r.bundle.Materials, fmt.Sprintf("%s[%d].material", path, i), "material", entry.Material)
			}
		}
	}
	for _, key := range sortedKeys(r.bundle.Templates) {
		def := r.bundle.Templates[key]
		path := fmt.Sprintf("templates[%q]", key)
		if def.Body != nil {
			ref(p, r.bundle.Bodies, path+".body", "body plan", *def.Body)
		}
		if def.Name != nil {
			p.text(path+".name", *def.Name)
		}
	}
	return p.errs
}

func (r *Registry) compileText() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Text) {
		parsed, err := template.New(key).Option("missingkey=zero").Parse(r.bundle.Text[key])
		if err != nil {
			p.addf("text[%q]: bad template: %w", key, err)
			continue
		}
		r.templates[kernel.ContentID(key)] = parsed
	}
	return p.errs
}

func (r *Registry) checkCalendar() []error {
	p := r.problems()
	cal := r.bundle.Calendar
	if len(cal.Phases) == 0 {
		p.addf("calendar.phases: need at least one phase")
	}
	seen := map[kernel.ContentID]bool{}
	for i, phase := range cal.Phases {
		path := fmt.Sprintf("calendar.phases[%d]", i)
		if err := checkID(path, string(phase.ID), "phase"); err != nil {
			p.add(err)
		}
		if seen[phase.ID] {
			p.addf("%s: duplicate phase %q", path, phase.ID)
		}
		seen[phase.ID] = true
		if phase.Ticks < 1 {
			p.addf("%s.ticks: must be at least 1, got %d", path, phase.Ticks)
		}
		p.text(path+".name", phase.Name)
	}
	exports := cal.Exports
	if exports.FirstDay < 1 {
		p.addf("calendar.exports.first_day: must be at least 1, got %d", exports.FirstDay)
	}
	if exports.MinGap < 1 {
		p.addf("calendar.exports.min_gap: must be at least 1, got %d", exports.MinGap)
	}
	if exports.MaxGap < exports.MinGap {
		p.addf("calendar.exports.max_gap: must be at least min_gap (%d), got %d", exports.MinGap, exports.MaxGap)
	}
	return p.errs
}

func (r *Registry) checkMoves() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Moves) {
		move := r.bundle.Moves[key]
		if move.MaxStepUp < 0 || move.MaxStepDown < 0 || move.MaxDrop < 0 {
			p.addf("moves.%s: limits must not be negative, got %+v", key, move)
		}
	}
	return p.errs
}

func (r *Registry) checkSights() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Sights) {
		if sight := r.bundle.Sights[key]; sight.Radius < 0 || sight.Depth < 0 {
			p.addf("sights.%s: radius and depth must not be negative, got %+v", key, sight)
		}
	}
	return p.errs
}

func (r *Registry) checkTerrains() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Terrains) {
		terrain := r.bundle.Terrains[key]
		p.text(fmt.Sprintf("terrains[%q].name", key), terrain.Name)
		path := fmt.Sprintf("terrains[%q].move_cost", key)
		if terrain.MoveCost == "" {
			if terrain.Solid {
				p.addf("%s: required when the terrain is solid", path)
			}
			continue
		}
		program, err := r.Compile(terrain.MoveCost, MoveEnv{}, expr.AsInt64())
		if err != nil {
			p.addf("%s: %w", path, err)
			continue
		}
		r.moveCosts[kernel.ContentID(key)] = program
	}
	return p.errs
}

// compileTimeline compiles step_ticks and checks the timeline numbers.
func (r *Registry) compileTimeline() []error {
	cfg := r.bundle.Timeline
	p := r.problems()
	if cfg.DefaultSpeed < 0 {
		p.addf("timeline.default_speed: must not be negative, got %d", cfg.DefaultSpeed)
	}
	if cfg.WindowTicks < 1 {
		p.addf("timeline.window_ticks: must be at least 1, got %d", cfg.WindowTicks)
	}
	channels := cfg.Channels
	for _, field := range []struct{ name, value string }{
		{"relation", channels.Relation}, {"agent", channels.Agent},
		{"related", channels.Related}, {"grant_prefix", channels.GrantPrefix},
	} {
		if field.value == "" {
			p.addf("timeline.channels.%s: required", field.name)
		}
	}
	if _, ok := r.Schema().RelationID(channels.Relation); channels.Relation != "" && !ok {
		p.addf("timeline.channels.relation: %q is no relation the schema declares", channels.Relation)
	}
	program, err := r.Compile(cfg.StepTicks, SpeedEnv{}, expr.AsInt64())
	if err != nil {
		p.addf("timeline.step_ticks: %w", err)
	} else {
		r.stepTicks = program
	}
	if speed, err := r.Compile(cfg.Speed, GrantEnv{}, expr.AsInt64()); err != nil {
		p.addf("timeline.speed: %w", err)
	} else {
		r.speed = speed
	}
	return p.errs
}

func (r *Registry) checkTemplates() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Templates) {
		if actor := r.bundle.Templates[key].Actor; actor != nil && actor.Controller == "" {
			p.addf("templates[%q].actor.controller: required", key)
		}
		if mind := r.bundle.Templates[key].Mind; mind != nil && mind.Planner == "" {
			p.addf("templates[%q].mind.planner: required", key)
		}
		if mind := r.bundle.Templates[key].Mind; mind != nil {
			levels := len(r.bundle.Agents.LanguageShares)
			if levels == 0 && len(mind.Languages) > 0 {
				p.addf("templates[%q].mind.languages: languages are off, agents.language_shares is empty", key)
			}
			if levels > 0 && len(mind.Languages) == 0 &&
				slices.Contains(r.bundle.Templates[key].Actions, r.bundle.Agents.ChatAction) {
				p.addf("templates[%q].mind: knows the chat action but no language", key)
			}
			seen := map[kernel.ContentID]bool{}
			for _, skill := range mind.Languages {
				ref(p, r.bundle.Languages, fmt.Sprintf("templates[%q].mind.languages", key), "language", skill.Language)
				if seen[skill.Language] {
					p.addf("templates[%q].mind.languages: %s listed twice", key, skill.Language)
				}
				seen[skill.Language] = true
				if levels > 0 && (skill.Level < 1 || skill.Level > levels) {
					p.addf("templates[%q].mind.languages: level of %s must be from 1 to %d, got %d",
						key, skill.Language, levels, skill.Level)
				}
			}
		}
		def := r.bundle.Templates[key].Party
		if def == nil {
			continue
		}
		path := fmt.Sprintf("templates[%q].party.members", key)
		if len(def.Members) == 0 {
			p.addf("%s: a party needs at least one member", path)
		}
		for i, member := range def.Members {
			target, ok := ref(p, r.bundle.Templates, fmt.Sprintf("%s[%d]", path, i), "template", member)
			switch {
			case !ok:
			case target.Party != nil:
				p.addf("%s[%d]: member %q is itself a party", path, i, member)
			}
		}
	}
	return p.errs
}

// checkSources checks each source's item and maximum, and compiles its refill formula.
func (r *Registry) checkSources() []error {
	p := r.problems()
	for _, key := range sortedKeys(r.bundle.Templates) {
		template := r.bundle.Templates[key]
		switch {
		case template.Capacity < 0:
			p.addf("templates[%q].capacity: must not be negative, got %d", key, template.Capacity)
		case template.Capacity > 0 && !template.Container:
			p.addf("templates[%q].capacity: only a container has one", key)
		}
		def := template.Source
		if def == nil {
			continue
		}
		path := fmt.Sprintf("templates[%q].source", key)
		ref(p, r.bundle.Items, path+".item", "item", def.Item)
		if def.Max < 1 {
			p.addf("%s.max: must be at least 1, got %d", path, def.Max)
		}
		program, err := r.Compile(def.Refill, RefillEnv{}, expr.AsInt64())
		if err != nil {
			p.addf("%s.refill: %w", path, err)
			continue
		}
		r.refills[kernel.ContentID(key)] = program
	}
	return p.errs
}

func (r *Registry) checkParty() []error {
	p := r.problems()
	cfg := r.bundle.Party
	if cfg.Slots < 1 {
		p.addf("party.slots: must be at least 1, got %d", cfg.Slots)
	}
	if sight, ok := ref(p, r.bundle.Sights, "party.sight", "sight", cfg.Sight); ok && sight.Radius < 1 {
		p.addf("party.sight: %q must have a radius of at least 1, got %d", cfg.Sight, sight.Radius)
	}
	if cfg.PlanRange < 0 {
		p.addf("party.plan_range: must not be negative, got %d", cfg.PlanRange)
	}
	ref(p, r.bundle.Moves, "party.move", "move", cfg.Move)
	if follow, ok := ref(p, r.bundle.Actions, "party.follow_action", "action", cfg.FollowAction); ok &&
		follow.Target != TargetDirection {
		p.addf("party.follow_action: %q must target a direction", cfg.FollowAction)
	}
	if cfg.ClimbCost != "" {
		program, err := r.Compile(cfg.ClimbCost, SpeedEnv{}, expr.AsInt64())
		if err != nil {
			p.addf("party.climb_cost: %w", err)
			return p.errs
		}
		r.climbCost = program
	}
	return p.errs
}

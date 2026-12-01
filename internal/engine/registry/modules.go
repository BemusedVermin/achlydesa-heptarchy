package registry

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"cuelang.org/go/cue/build"
	"go.starlark.net/syntax"
)

// Module is one rule module's source, named by its path from the repository root, such as
// "content/lib/body.star".
type Module struct {
	Path   string `json:"path"`
	Source string `json:"source"`
}

// StepKind says how a declared step reads one of its parameters before passing it to its rule.
type StepKind string

// The kinds of step parameter.
const (
	// StepChannels is a channel selector, passed as a list of entities in UID order.
	StepChannels StepKind = "channels"
	// StepEntities is a selector of whole actors, passed as a list of entities in UID order.
	StepEntities StepKind = "entities"
	// StepText is a literal string, passed as it is.
	StepText StepKind = "text"
	// StepInt is an integer formula, worked out once.
	StepInt StepKind = "int"
	// StepIntEach is an integer formula worked out for each entity the step's channels parameter
	// selects, passed as a function of that entity. A step with one has exactly one channels
	// parameter.
	StepIntEach StepKind = "int_each"
	// StepID is a literal content ID, passed as it is. The loader refuses one no record has.
	StepID StepKind = "id"
)

// IsID reports whether s has the shape of a content ID: dot-separated lower-case words.
func IsID(s string) bool { return idPattern.MatchString(s) }

// HasID reports whether content declares a record, text, move or sight profile with the ID.
func (r *Registry) HasID(id string) bool { return r.ids[id] }

func (r *Registry) buildIDs() {
	r.ids = map[string]bool{}
	for _, c := range r.collections {
		for _, key := range c.keys(&r.bundle) {
			r.ids[key] = true
		}
	}
	for _, key := range slices.Concat(sortedKeys(r.bundle.Moves), sortedKeys(r.bundle.Sights)) {
		r.ids[key] = true
	}
}

// StepDef declares an effect step whose behavior is a rule. Content names it in a `do:` like any
// other effect, and its rule is called with every parameter by name.
type StepDef struct {
	// Rule names the rule, as "<module>.<function>".
	Rule string `json:"rule"`
	// Check, when set, names a rule with the same parameters that returns a text ID when the step
	// can't apply now, so its action is offered disabled, or None.
	Check string `json:"check,omitempty"`
	// Impossible, when set, is Check for when the action isn't worth offering at all.
	Impossible string              `json:"impossible,omitempty"`
	Params     map[string]StepKind `json:"params"`
}

// PickerDef declares a target picker whose behavior is a rule. The rule is called with the agent
// and the params by name, and returns None when there is nothing to aim at, or a dict that may
// hold "dir".
type PickerDef struct {
	Pick string `json:"pick"`
	// Finished, when set, names a rule called like Pick that says whether a step repeated until
	// it is done has finished.
	Finished string            `json:"finished,omitempty"`
	Params   map[string]string `json:"params,omitempty"`
}

// Step returns the declared step with the given name.
func (r *Registry) Step(name string) (StepDef, bool) {
	step, ok := r.bundle.Steps[name]
	return step, ok
}

// StepNames lists every declared step's name in order.
func (r *Registry) StepNames() []string { return sortedKeys(r.bundle.Steps) }

// Picker returns the declared picker with the given name.
func (r *Registry) Picker(name string) (PickerDef, bool) {
	picker, ok := r.bundle.Pickers[name]
	return picker, ok
}

// PickerNames lists every declared picker's name in order.
func (r *Registry) PickerNames() []string { return sortedKeys(r.bundle.Pickers) }

// Modules returns the content's rule modules in path order.
func (r *Registry) Modules() []Module { return r.bundle.Modules }

func (r *Registry) checkSteps() []error {
	p := r.problems()
	for _, name := range sortedKeys(r.bundle.Steps) {
		step := r.bundle.Steps[name]
		at := fmt.Sprintf("steps[%q]", name)
		if step.Rule == "" {
			p.addf("%s.rule: required", at)
		}
		channels, each := 0, 0
		for _, param := range sortedKeys(step.Params) {
			switch step.Params[param] {
			case StepChannels:
				channels++
			case StepIntEach:
				each++
			case StepEntities, StepText, StepInt, StepID:
			default:
				p.addf("%s.params.%s: unknown kind %q", at, param, step.Params[param])
			}
		}
		if each > 0 && channels != 1 {
			p.addf(
				"%s.params: an %s parameter needs exactly one %s parameter, found %d",
				at,
				StepIntEach,
				StepChannels,
				channels,
			)
		}
	}
	for _, name := range sortedKeys(r.bundle.Pickers) {
		picker := r.bundle.Pickers[name]
		if picker.Pick == "" {
			p.addf("pickers[%q].pick: required", name)
		}
		for _, param := range sortedKeys(picker.Params) {
			if value := picker.Params[param]; IsID(value) && !r.HasID(value) {
				p.addf("pickers[%q].params.%s: no record has the ID %q", name, param, value)
			}
		}
	}
	for _, site := range r.EffectSites() {
		for i, ref := range site.Refs {
			step, ok := r.bundle.Steps[ref.Do]
			if !ok {
				continue
			}
			for _, param := range sortedKeys(step.Params) {
				if value, given := ref.Params[param]; step.Params[param] == StepID && given && !r.HasID(value) {
					p.addf("%s[%d] (%s).%s: no record has the ID %q", site.Path, i, ref.Do, param, value)
				}
			}
		}
	}
	return p.errs
}

const starSuffix = ".star"

// importedDirs lists the folders of every CUE package the instance imports, directly or not, as
// paths in the file system it was loaded from.
func importedDirs(instance *build.Instance) []string {
	seen := map[string]bool{}
	var visit func(*build.Instance)
	visit = func(i *build.Instance) {
		for _, imported := range i.Imports {
			dir := strings.TrimPrefix(filepath.ToSlash(imported.Dir), "/")
			if !seen[dir] {
				seen[dir] = true
				visit(imported)
			}
		}
	}
	visit(instance)
	return slices.Sorted(maps.Keys(seen))
}

// loadModules reads every rule module under dir and beside the packages it imports, then every
// module they load, by the path the load names from fsys's root.
func loadModules(fsys fs.FS, dir string, imported []string) ([]Module, error) {
	var pending []string
	err := fs.WalkDir(fsys, dir, func(name string, entry fs.DirEntry, err error) error {
		if err == nil && !entry.IsDir() && path.Ext(name) == starSuffix {
			pending = append(pending, name)
		}
		return err
	})
	if err != nil {
		return nil, fmt.Errorf("content: list rule modules in %q: %w", dir, err)
	}
	for _, folder := range imported {
		entries, err := fs.ReadDir(fsys, folder)
		if err != nil {
			continue
		}
		for _, entry := range entries {
			if !entry.IsDir() && path.Ext(entry.Name()) == starSuffix {
				pending = append(pending, path.Join(folder, entry.Name()))
			}
		}
	}
	read := map[string]string{}
	for len(pending) > 0 {
		name := pending[0]
		pending = pending[1:]
		if _, done := read[name]; done {
			continue
		}
		source, err := fs.ReadFile(fsys, name)
		if err != nil {
			return nil, fmt.Errorf("content: read rule module: %w", err)
		}
		read[name] = string(source)
		file, err := (&syntax.FileOptions{}).Parse(name, source, 0)
		if err != nil {
			return nil, fmt.Errorf("content: %w", err)
		}
		for _, stmt := range file.Stmts {
			if load, ok := stmt.(*syntax.LoadStmt); ok {
				if module, ok := strings.CutPrefix(load.ModuleName(), "//"); ok {
					pending = append(pending, path.Clean(module))
				}
			}
		}
	}
	modules := make([]Module, 0, len(read))
	for _, name := range slices.Sorted(maps.Keys(read)) {
		modules = append(modules, Module{Path: name, Source: read[name]})
	}
	return modules, nil
}

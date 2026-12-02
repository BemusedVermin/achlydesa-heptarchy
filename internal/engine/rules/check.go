package rules

import (
	"errors"
	"fmt"
	"slices"

	"go.starlark.net/resolve"
	"go.starlark.net/syntax"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/engine/registry"
)

// spec is what the load-time check knows of a builtin.
type spec struct {
	params   []Param
	keywords bool
}

// check reports, with the file and line of each, a call of a builtin with the wrong number of
// arguments or a literal of the wrong kind, a function that assigns to a global name, and a string
// shaped like a content ID that known says nothing has. An event's name is not a content ID. Types
// that only show when a rule runs are left to the run.
func check(file *syntax.File, specs map[string]spec, known func(id string) bool) error {
	globals := map[string]bool{}
	for _, stmt := range file.Stmts {
		switch s := stmt.(type) {
		case *syntax.DefStmt:
			globals[s.Name.Name] = true
		case *syntax.AssignStmt:
			for _, id := range assigned(s.LHS) {
				globals[id.Name] = true
			}
		case *syntax.LoadStmt:
			for _, id := range s.To {
				globals[id.Name] = true
			}
		}
	}
	var problems []error
	for _, stmt := range file.Stmts {
		if def, ok := stmt.(*syntax.DefStmt); ok {
			problems = append(problems, checkAssignments(def, globals)...)
		}
	}
	events := map[*syntax.Literal]bool{}
	syntax.Walk(file, func(node syntax.Node) bool {
		if call, ok := node.(*syntax.CallExpr); ok {
			problems = append(problems, checkCall(call, specs, events)...)
		}
		return true
	})
	if known != nil {
		syntax.Walk(file, func(node syntax.Node) bool {
			literal, ok := node.(*syntax.Literal)
			if !ok || literal.Token != syntax.STRING || events[literal] {
				return true
			}
			if id, _ := literal.Value.(string); registry.IsID(id) && !known(id) {
				problems = append(
					problems,
					fmt.Errorf("%s: nothing in the content has the ID %q", literal.TokenPos, id),
				)
			}
			return true
		})
	}
	return errors.Join(problems...)
}

func assigned(lhs syntax.Expr) []*syntax.Ident {
	switch e := lhs.(type) {
	case *syntax.Ident:
		return []*syntax.Ident{e}
	case *syntax.TupleExpr:
		var out []*syntax.Ident
		for _, item := range e.List {
			out = append(out, assigned(item)...)
		}
		return out
	case *syntax.ListExpr:
		var out []*syntax.Ident
		for _, item := range e.List {
			out = append(out, assigned(item)...)
		}
		return out
	case *syntax.ParenExpr:
		return assigned(e.X)
	}
	return nil
}

// checkAssignments refuses a function that assigns to a global's name: Starlark would make it a
// local, which reads as if the rule kept state.
func checkAssignments(def *syntax.DefStmt, globals map[string]bool) []error {
	var problems []error
	syntax.Walk(def, func(node syntax.Node) bool {
		var targets []*syntax.Ident
		switch n := node.(type) {
		case *syntax.AssignStmt:
			targets = assigned(n.LHS)
		case *syntax.ForStmt:
			targets = assigned(n.Vars)
		}
		for _, id := range targets {
			if globals[id.Name] {
				problems = append(problems, fmt.Errorf("%s: %s assigns to the global %s: rules hold no state",
					id.NamePos, def.Name.Name, id.Name))
			}
		}
		return true
	})
	return problems
}

func checkCall(call *syntax.CallExpr, specs map[string]spec, events map[*syntax.Literal]bool) []error {
	id, ok := call.Fn.(*syntax.Ident)
	if !ok {
		return nil
	}
	binding, ok := id.Binding.(*resolve.Binding)
	if !ok || binding.Scope != resolve.Predeclared {
		return nil
	}
	s, ok := specs[id.Name]
	if !ok {
		return nil
	}
	bound := make([]syntax.Expr, len(s.params))
	positional := 0
	var problems []error
	for _, arg := range call.Args {
		switch a := arg.(type) {
		case *syntax.UnaryExpr:
			if a.Op == syntax.STAR || a.Op == syntax.STARSTAR {
				return nil
			}
		case *syntax.BinaryExpr:
			if a.Op == syntax.EQ {
				key := a.X.(*syntax.Ident).Name
				index := paramIndex(s.params, key)
				switch {
				case index < 0 && !s.keywords:
					problems = append(problems, fmt.Errorf("%s: %s has no parameter %s", a.OpPos, id.Name, key))
				case index >= 0:
					bound[index] = a.Y
				}
				continue
			}
		}
		if positional >= len(s.params) {
			problems = append(
				problems,
				fmt.Errorf("%s: %s takes at most %d arguments", call.Lparen, id.Name, len(s.params)),
			)
			return problems
		}
		bound[positional] = arg
		positional++
	}
	for i, p := range s.params {
		switch {
		case bound[i] == nil && !p.Optional:
			problems = append(problems, fmt.Errorf("%s: %s is missing %s", call.Lparen, id.Name, p.Name))
		case bound[i] != nil:
			if literal, ok := bound[i].(*syntax.Literal); ok && (p.Kind == ArgEvent || p.Kind == ArgStream) {
				events[literal] = true
			}
			if err := literalKind(bound[i], p); err != nil {
				problems = append(problems, fmt.Errorf("%s: %s's %s: %w", call.Lparen, id.Name, p.Name, err))
			}
		}
	}
	return problems
}

func paramIndex(params []Param, name string) int {
	for i, p := range params {
		if p.Name == name {
			return i
		}
	}
	return -1
}

// literalKind refuses a literal that can't be a value of the parameter's kind.
func literalKind(arg syntax.Expr, p Param) error {
	literal, ok := arg.(*syntax.Literal)
	if !ok {
		return nil
	}
	allowed := map[ArgKind][]syntax.Token{
		ArgName:   {syntax.STRING},
		ArgEvent:  {syntax.STRING},
		ArgStream: {syntax.STRING},
		ArgInt:    {syntax.INT},
		ArgDir:    {syntax.INT},
		ArgNumber: {syntax.INT, syntax.FLOAT},
		ArgAny:    {syntax.STRING, syntax.INT, syntax.FLOAT, syntax.BYTES},
	}[p.Kind]
	if slices.Contains(allowed, literal.Token) {
		return nil
	}
	return fmt.Errorf("want a %s, got the literal %s", p.Kind, literal.Raw)
}

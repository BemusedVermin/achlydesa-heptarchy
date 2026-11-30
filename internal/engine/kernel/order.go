package kernel

import (
	"fmt"
	"slices"
	"strings"
)

// Named is one named thing that must come after the things its After names.
type Named struct {
	Name  string
	After []string
}

// SortByAfter orders items so each comes after everything in its After list, breaking ties by name
// (Kahn's algorithm with a sorted ready set). kind, such as "system", only words the errors, which
// name the items involved.
func SortByAfter(kind string, items []Named) ([]string, error) {
	byName := make(map[string]Named, len(items))
	for _, item := range items {
		byName[item.Name] = item
	}
	pending := make(map[string]int, len(items))
	dependents := make(map[string][]string, len(items))
	for _, item := range items {
		for _, dep := range item.After {
			if _, ok := byName[dep]; !ok {
				return nil, fmt.Errorf("%s %q runs after unknown %s %q", kind, item.Name, kind, dep)
			}
			pending[item.Name]++
			dependents[dep] = append(dependents[dep], item.Name)
		}
	}
	var ready []string
	for _, item := range items {
		if pending[item.Name] == 0 {
			ready = append(ready, item.Name)
		}
	}
	order := make([]string, 0, len(items))
	for len(ready) > 0 {
		slices.Sort(ready)
		next := ready[0]
		ready = ready[1:]
		order = append(order, next)
		for _, dependent := range dependents[next] {
			pending[dependent]--
			if pending[dependent] == 0 {
				ready = append(ready, dependent)
			}
		}
	}
	if len(order) < len(items) {
		var stuck []string
		for _, item := range items {
			if pending[item.Name] > 0 {
				stuck = append(stuck, item.Name)
			}
		}
		slices.Sort(stuck)
		return nil, fmt.Errorf("cycle among %ss: %s", kind, strings.Join(stuck, ", "))
	}
	return order, nil
}

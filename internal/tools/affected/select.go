package main

import (
	"maps"
	"path"
	"slices"
	"strings"
)

// pkg is what the selection needs to know about one Go package.
type pkg struct {
	ImportPath string
	// Dir is the package's directory, relative to the repository root, with forward slashes.
	Dir string
	// Imports holds the import paths of everything its code and tests import.
	Imports []string
	// CodeImports holds what its code alone imports, and TestImports what its tests alone import.
	CodeImports, TestImports []string
	// ReadsContent says whether its tests load the production content from disk.
	ReadsContent bool
	// ReadsTestContent says whether its tests load the test content from disk themselves.
	ReadsTestContent bool
}

// testContentHelper is the import path suffix of the package that loads the test content for tests.
const testContentHelper = "/internal/content/contenttest"

// globalFiles are files whose change can affect every package.
var globalFiles = []string{"go.mod", "go.sum", "go.work", "go.work.sum", "Taskfile.yml", ".golangci.yml"}

// selectPackages returns the import paths to test, sorted, for the changed files (slash-separated,
// relative to the repository root).
func selectPackages(changed []string, pkgs []pkg) []string {
	if slices.ContainsFunc(changed, isGlobal) {
		return importPaths(pkgs)
	}
	byDir := make(map[string]pkg, len(pkgs))
	for _, candidate := range pkgs {
		byDir[candidate.Dir] = candidate
	}
	selected := map[string]bool{}
	var seeds []string
	players := testContentPlayers(pkgs)
	for _, file := range changed {
		if strings.HasPrefix(file, "content/") {
			production := !strings.HasPrefix(file, "content/test/")
			test := !strings.HasPrefix(file, "content/data/")
			for _, candidate := range pkgs {
				if production && candidate.ReadsContent || test && players[candidate.ImportPath] {
					selected[candidate.ImportPath] = true
				}
			}
			continue
		}
		// A file in testdata or another subfolder belongs to the nearest package above it.
		for dir := path.Dir(file); dir != "."; dir = path.Dir(dir) {
			if owner, ok := byDir[dir]; ok {
				seeds = append(seeds, owner.ImportPath)
				break
			}
		}
	}
	for _, importPath := range dependents(seeds, pkgs) {
		selected[importPath] = true
	}
	return slices.Sorted(maps.Keys(selected))
}

// testContentPlayers returns the packages whose tests play the test content: those that read it from
// disk, and those whose tests import the content test helper through any chain of code imports.
func testContentPlayers(pkgs []pkg) map[string]bool {
	byPath := make(map[string]pkg, len(pkgs))
	var helpers []string
	for _, candidate := range pkgs {
		byPath[candidate.ImportPath] = candidate
		if strings.HasSuffix(candidate.ImportPath, testContentHelper) {
			helpers = append(helpers, candidate.ImportPath)
		}
	}
	codeImportedBy := map[string][]string{}
	for _, candidate := range pkgs {
		for _, imported := range candidate.CodeImports {
			codeImportedBy[imported] = append(codeImportedBy[imported], candidate.ImportPath)
		}
	}
	reaches := map[string]bool{}
	for queue := helpers; len(queue) > 0; queue = queue[1:] {
		if !reaches[queue[0]] {
			reaches[queue[0]] = true
			queue = append(queue, codeImportedBy[queue[0]]...)
		}
	}
	players := map[string]bool{}
	for _, candidate := range pkgs {
		players[candidate.ImportPath] = candidate.ReadsTestContent ||
			slices.ContainsFunc(candidate.TestImports, func(imported string) bool { return reaches[imported] })
	}
	return players
}

// isGlobal reports whether a change to file can affect every package.
func isGlobal(file string) bool {
	return slices.Contains(globalFiles, file) || strings.HasPrefix(file, ".github/")
}

// dependents returns the seeds and every package that imports one of them, directly or not.
func dependents(seeds []string, pkgs []pkg) []string {
	importedBy := map[string][]string{}
	for _, candidate := range pkgs {
		for _, imported := range candidate.Imports {
			importedBy[imported] = append(importedBy[imported], candidate.ImportPath)
		}
	}
	seen := map[string]bool{}
	queue := slices.Clone(seeds)
	for len(queue) > 0 {
		next := queue[0]
		queue = queue[1:]
		if seen[next] {
			continue
		}
		seen[next] = true
		queue = append(queue, importedBy[next]...)
	}
	return slices.Sorted(maps.Keys(seen))
}

// importPaths returns the import path of every package, sorted.
func importPaths(pkgs []pkg) []string {
	result := make([]string, len(pkgs))
	for index, candidate := range pkgs {
		result[index] = candidate.ImportPath
	}
	slices.Sort(result)
	return result
}

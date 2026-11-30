package engine_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

const module = "github.com/BemusedVermin/achlydesa-heptarchy/"

var forbidden = []string{"internal/core", "internal/content", "internal/frontend", "internal/harness"}

// TestTheEngineImportsNothingOfTheGame walks every Go file under internal/engine and fails on an
// import of the game's own packages, so the engine stays reusable by another game.
func TestTheEngineImportsNothingOfTheGame(t *testing.T) {
	files := token.NewFileSet()
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || filepath.Ext(path) != ".go" {
			return err
		}
		file, err := parser.ParseFile(files, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			for _, prefix := range forbidden {
				if imported == module+prefix || strings.HasPrefix(imported, module+prefix+"/") {
					t.Errorf("%s imports %s", filepath.ToSlash(path), imported)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

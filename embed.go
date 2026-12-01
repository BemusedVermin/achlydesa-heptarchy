// Package heptarchy carries the production content inside the binaries that ship it.
package heptarchy

import (
	"embed"
	"io/fs"

	"github.com/BemusedVermin/achlydesa-heptarchy/internal/content"
)

// ContentDir is where the production content sits in [Content].
const ContentDir = "content/data"

// files holds the production content with the CUE module and generated schemas it imports.
//
//go:embed cue.mod/module.cue content/data content/lib
//go:embed internal/content/*_go_gen.cue internal/core/api/*_go_gen.cue internal/core/comp/*_go_gen.cue
//go:embed internal/engine/kernel/*_go_gen.cue internal/engine/registry/*_go_gen.cue
var files embed.FS

// Content returns the embedded file system, with the production content at [ContentDir].
func Content() fs.FS { return files }

// LoadContent loads the embedded production content, or the folder dir when it isn't empty.
func LoadContent(dir string) (*content.Registry, error) {
	if dir != "" {
		return content.Load(dir)
	}
	return content.LoadFS(files, ContentDir)
}

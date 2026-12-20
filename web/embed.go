//go:build embedui

package web

import (
	"embed"
	"io/fs"
)

// all: keeps SvelteKit's _app directory, which a plain pattern would skip for its leading underscore.
//
//go:embed all:build
var build embed.FS

// Files returns the built web app, and true because this binary carries it.
func Files() (fs.FS, bool) {
	files, err := fs.Sub(build, "build")
	if err != nil {
		panic(err) // the embed pattern guarantees the directory
	}
	return files, true
}

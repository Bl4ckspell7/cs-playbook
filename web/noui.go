//go:build !embedui

package web

import "io/fs"

// Files returns false: this binary was built without the web app.
func Files() (fs.FS, bool) {
	return nil, false
}

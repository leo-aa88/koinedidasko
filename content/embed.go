// Package contentfs embeds the compiled, immutable curriculum bundle into
// the server binary. Production reads content from here only: no database
// rows, no network, no corpus files.
package contentfs

import (
	"embed"
	"io/fs"
)

//go:embed all:bundle
var files embed.FS

// Bundle returns the bundle directory as a file system.
func Bundle() fs.FS {
	sub, err := fs.Sub(files, "bundle")
	if err != nil {
		return files
	}
	return sub
}

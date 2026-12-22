// Package web embeds the built SPA so one binary serves both API and UI.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:public
var embedded embed.FS

// FS returns the built SPA rooted at index.html.
func FS() fs.FS {
	root, err := fs.Sub(embedded, "public")
	if err != nil {
		panic(err)
	}
	return root
}

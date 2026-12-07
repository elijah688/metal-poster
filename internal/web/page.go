package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed static
var static embed.FS

// pageHandler serves the built-in page: index.html, style.css and app.js.
func pageHandler() http.Handler {
	sub, err := fs.Sub(static, "static")
	if err != nil {
		panic(err) // The embedded tree is fixed at build time.
	}
	return http.FileServerFS(sub)
}

package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var distFS embed.FS

func DistHandler() http.Handler {
	sub, err := fs.Sub(distFS, "dist")
	if err != nil {
		panic(err)
	}
	return http.FileServer(http.FS(sub))
}

func IndexHTML() []byte {
	b, err := distFS.ReadFile("dist/index.html")
	if err != nil {
		return []byte("<html><body>SeedPilot</body></html>")
	}
	return b
}

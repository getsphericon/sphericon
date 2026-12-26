package server

import (
	"io/fs"
	"net/http"

	"github.com/getsphericon/sphericon/internal/server/spa"
)

// spaHandler serves the single-page app (spa.Handler): the frontend an Edition gives, or the one
// embedded in this package.
//
// It is mounted on the catch-all "/" pattern, so it only sees requests not
// matched by a more specific handler (/ui, /api, /collect, the 404ing /auth and /avatar,
// /t.js) — Go 1.22+ ServeMux picks the most specific pattern.
//
// With neither (default build, no embed_spa tag) it returns a
// hint instead; the frontend is served by Vite in dev.
func spaHandler(frontend fs.FS, settings spa.Settings) http.Handler {
	if frontend == nil {
		frontend = spaFS()
	}
	if frontend == nil {
		return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(http.StatusNotImplemented)
			_, _ = w.Write([]byte("frontend not embedded in this build (build with -tags embed_spa); in dev it is served by Vite\n"))
		})
	}
	return spa.Handler(frontend, settings)
}

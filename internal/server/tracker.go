package server

import (
	_ "embed"
	"net/http"
)

// trackerScript is the standalone browser SDK built from packages/analytics.
// `mise run build:tracker` copies it here for the binary to serve on the Form host.
//
//go:embed assets/t.js
var trackerScript []byte

//go:embed assets/display.js
var formDisplayScript []byte

//go:embed assets/solver.js
var formSolverScript []byte

func trackerHandler() http.Handler {
	return browserScriptHandler(trackerScript)
}

func formDisplayHandler() http.Handler {
	return browserScriptHandler(formDisplayScript)
}

func formSolverHandler() http.Handler {
	return browserScriptHandler(formSolverScript)
}

func browserScriptHandler(script []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(script)
	})
}

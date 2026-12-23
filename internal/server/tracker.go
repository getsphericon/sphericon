package server

import (
	_ "embed"
	"net/http"
)

// trackerScriptPath is where the Form host serves trackerScript.
const trackerScriptPath = "/t.js"

// trackerScript is the standalone browser SDK built from packages/analytics.
// `mise run build:tracker` copies it here for the binary to serve on the Form host.
//
//go:embed assets/t.js
var trackerScript []byte

//go:embed assets/display.js
var formDisplayScript []byte

//go:embed assets/solver.js
var formSolverScript []byte

func browserScriptHandler(script []byte) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_, _ = w.Write(script)
	})
}

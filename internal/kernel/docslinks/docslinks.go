// Package docslinks holds the Docs links the Go side shows (ADR 0259). links.json is the registry
// of the app's Docs links, the console's included (src/utils/docs.ts reads it too);
// the documentation site reads it at every release tag and keeps each path answering. A link is
// taken by its id only: the base is private, so no caller builds a path.
package docslinks

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
)

// base is the project's site, which every path of the registry is on.
const base = "https://getsphericon.com"

//go:embed links.json
var registry []byte

var paths = func() map[string]string {
	var m map[string]string
	if err := json.Unmarshal(registry, &m); err != nil {
		panic(fmt.Sprintf("docslinks: links.json: %v", err))
	}
	return m
}()

// The Docs links the Go side shows.
var (
	Configuration   = link("configuration")
	TelemetrySchema = link("telemetry-schema")
	Upgrading       = link("upgrading")
)

// link is the absolute URL of the registered id; an id the registry lacks is a programming error,
// caught by any test that loads the package.
func link(id string) string {
	path, ok := paths[id]
	if !ok {
		panic("docslinks: no link " + id + " in links.json")
	}
	return base + path
}

// ProviderGuide resolves an adapter's advertised documentation through the link registry.
func ProviderGuide(raw string) string {
	for id, path := range paths {
		if MatchesPath(raw, path) {
			return link(id)
		}
	}
	return ""
}

// MatchesPath checks a manifest URL against a registry path, allowing a trailing slash.
func MatchesPath(raw, path string) bool {
	return strings.TrimSuffix(raw, "/") == strings.TrimSuffix(base+path, "/")
}

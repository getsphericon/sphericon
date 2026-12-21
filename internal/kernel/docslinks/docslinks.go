// Package docslinks holds the Docs links the Go side shows (ADR 0259). links.json is the registry
// of every Docs link a release carries, the console's included (src/utils/docs.ts reads it too);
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

// RegisteredURL returns the canonical Docs link for an address supplied by a Provider manifest.
// Providers may supply a trailing slash. Links outside the registry are omitted (ADR 0259).
func RegisteredURL(raw string) string {
	for _, path := range paths {
		href := base + path
		if strings.TrimSuffix(raw, "/") == strings.TrimSuffix(href, "/") {
			return href
		}
	}
	return ""
}

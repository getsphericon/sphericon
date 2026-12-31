// Package docslinks holds the Docs links the Go side shows (ADR 0259). links.json is the registry
// of the app's Docs links, the frontend's included (src/utils/docs.ts reads it too);
// the documentation site reads it at every release tag and keeps each path answering. A link is
// taken by its id only: the base is private, so no caller builds a path. The one Docs link the
// registry does not list is a Provider's guide, which its manifest names (ADR 0422).
package docslinks

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"path"
	"strings"
)

// host is the project's site, which every Docs link is on, and base its address.
const (
	host = "getsphericon.com"
	base = "https://" + host
)

// guides is the part of the site with the pages about integrations.
const guides = "/docs/integrations/"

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
	page, ok := paths[id]
	if !ok {
		panic("docslinks: no link " + id + " in links.json")
	}
	return base + page
}

// ProviderGuide is the address of the guide a Provider's manifest names when it is a page about an
// integration on the project's site, and "" otherwise (ADR 0422). An operator's own adapter may
// write a manifest, so the parsed address is checked, never the start of its text, and the link is
// built from what was checked.
func ProviderGuide(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host != host || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return ""
	}
	page := path.Clean(u.Path)
	if !strings.HasPrefix(page, guides) {
		return ""
	}
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: page}).String()
}

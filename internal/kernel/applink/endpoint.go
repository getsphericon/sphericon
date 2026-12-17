package applink

import (
	"fmt"
	"net/url"
	"strings"
)

// Endpoint is a route the Instance links to, written as ServeMux reads a pattern (`/e/o/{token}`, a
// `{name}` segment a parameter): a route the server registers on a ServeMux, whose one value
// registers the handler (Pattern) and builds the link (Link), so the two cannot drift apart, and
// the generated links of the /site and /api operations (sitelinks, apilinks) and of the app's
// pages (pagelinks).
type Endpoint struct {
	pattern string
}

// NewEndpoint is the Endpoint of pattern, a path without a method; a parameter is a whole segment.
func NewEndpoint(pattern string) Endpoint { return Endpoint{pattern: pattern} }

// Pattern is the ServeMux pattern of the Endpoint. An empty method matches any method.
func (e Endpoint) Pattern(method string) string {
	if method == "" {
		return e.pattern
	}
	return method + " " + e.pattern
}

// Link is the Endpoint with its parameters filled in order. A count of params other than the
// pattern's parameters is a programming error, and it panics.
func (e Endpoint) Link(params ...string) Link {
	path := strings.Split(e.pattern, "/")
	for i, s := range path {
		if !strings.HasPrefix(s, "{") || !strings.HasSuffix(s, "}") {
			continue
		}
		if len(params) == 0 {
			panic(fmt.Sprintf("applink: %s: missing parameter %s", e.pattern, s))
		}
		path[i], params = url.PathEscape(params[0]), params[1:]
	}
	if len(params) > 0 {
		panic(fmt.Sprintf("applink: %s: %d parameters too many", e.pattern, len(params)))
	}
	return Link{path: strings.Join(path, "/")}
}

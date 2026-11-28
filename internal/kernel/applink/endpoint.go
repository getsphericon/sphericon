package applink

import (
	"fmt"
	"net/url"
	"slices"
	"strings"
)

// Endpoint is a route the Instance serves on a net/http ServeMux and links to. Its pattern is
// written as ServeMux reads it (`/e/o/{token}`, a `{name}` segment a parameter), so the one value
// registers the handler (Pattern) and builds the link (Link), and the two cannot drift apart.
type Endpoint struct {
	pattern string
}

// NewEndpoint is the Endpoint of pattern, a path without a method; a parameter is a whole segment.
func NewEndpoint(pattern string) Endpoint { return Endpoint{pattern: pattern} }

// Pattern is the ServeMux pattern of the Endpoint for method.
func (e Endpoint) Pattern(method string) string { return method + " " + e.pattern }

// Link is the Endpoint with its parameters filled in order. A count of params other than the
// pattern's parameters is a programming error, and it panics.
func (e Endpoint) Link(params ...string) Link {
	return fill(e.pattern, func(s string) bool { return strings.HasPrefix(s, "{") && strings.HasSuffix(s, "}") }, params)
}

// fill is the link of route with each parameter segment (as isParam tells) replaced by the next of
// params, escaped as one path segment.
func fill(route string, isParam func(segment string) bool, params []string) Link {
	path := strings.Split(route, "/")
	escaped := slices.Clone(path)
	for i, s := range path {
		if !isParam(s) {
			continue
		}
		if len(params) == 0 {
			panic(fmt.Sprintf("applink: %s: missing parameter %s", route, s))
		}
		path[i], escaped[i], params = params[0], url.PathEscape(params[0]), params[1:]
	}
	if len(params) > 0 {
		panic(fmt.Sprintf("applink: %s: %d parameters too many", route, len(params)))
	}
	return Link{path: strings.Join(path, "/"), escaped: strings.Join(escaped, "/")}
}

package httptelemetry

import (
	"net/http"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
)

// APIRoute wraps an ogen server mounted under prefix, so that the request's span and metrics carry
// the route it matched. It goes directly around the server: ogen sets the route on the request it is
// handed (r.Pattern), which a layer that copies the request keeps from the ones outside it. ogen's
// route is without the prefix, and http.route is the whole of it: /site and /api share paths.
func APIRoute(prefix string, srv http.Handler) http.Handler {
	return otelhttp.RouteMiddleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Without the pattern of the mount, which stays on the router's own request: what is set after
		// is ogen's, and a path ogen does not route is reported as the mount by that router.
		r.Pattern = ""
		defer func() {
			if r.Pattern != "" {
				r.Pattern = prefix + r.Pattern
			}
		}()
		srv.ServeHTTP(w, r)
	}))
}

// EntryRoute reports the route the router above matched before next runs, for a surface that answers
// a request by calling another in-process with its context (/mcp calls /api): the first route
// reported is the request's, and the inner one is left to the inner operation's own span.
func EntryRoute(next http.Handler) http.Handler {
	entry := otelhttp.RouteMiddleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		entry.ServeHTTP(w, r)
		next.ServeHTTP(w, r)
	})
}

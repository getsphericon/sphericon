package server

import (
	"net"
	"net/http"
	"net/url"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp/filters"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
)

// instrument measures every request a listener answers with OpenTelemetry's net/http
// instrumentation (ADR 0204): a server span and http.server.request.duration, from the global
// providers telemetry.Setup installs. It is the outermost layer, so a request refused before an API
// (a 413, a 504, a recovered panic) is measured with the status the client got, and so is a route no
// ogen server serves (tracking, OAuth, the SPA). Inside it the ogen servers keep their own span and
// ogen.server.* metrics per operation.
//
// The span's url.path is logging.RedactedPath's and its url.query holds no query (redactURL), as
// the access log keeps them.
//
// public says whether the listener faces the internet: there a caller's trace context starts no
// child of ours, only a link from a new trace, so a client neither joins our traces nor decides
// their sampling. The internal listener's callers are operators, whose trace it continues.
func instrument(app origin.Origin, public bool) func(http.Handler) http.Handler {
	opts := []otelhttp.Option{
		// server.address and server.port are the Instance's, never the request's Host: a tracking
		// domain is a Workspace's, which ADR 0018 keeps out of labels, and a client may send any Host,
		// each of which would be a series of its own.
		otelhttp.WithServerName(serverName(app)),
		// The route comes from the RouteMiddleware around each router (httptelemetry.APIRoute for an API's).
		otelhttp.WithRouteTracking(),
		// The probes are not measured, as they are not logged (accessLog).
		otelhttp.WithFilter(filters.None(filters.Path(paths.Healthz), filters.Path(paths.Readyz))),
	}
	if public {
		opts = append(opts, otelhttp.WithPublicEndpointFn(func(*http.Request) bool { return true }))
	}
	measure := otelhttp.NewMiddleware("http.server", opts...)
	return func(next http.Handler) http.Handler { return measure(redactURL(next)) }
}

// redactURL overwrites on the server span the path and the query otelhttp recorded as the client
// sent them, which may hold a credential; the span is exported when it ends, with what was set
// last. otelhttp has no option for it, and redactspan sees no attribute given at a span's start.
func redactURL(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		span := trace.SpanFromContext(r.Context())
		span.SetAttributes(semconv.URLPath(logging.RedactedPath(r.URL.Path)))
		if r.URL.RawQuery != "" {
			span.SetAttributes(semconv.URLQuery("{redacted}"))
		}
		next.ServeHTTP(w, r)
	})
}

// serverName is the Instance's host with its port, the scheme's when the origin names none:
// without a port of its own, otelhttp takes the port of the request's Host.
func serverName(app origin.Origin) string {
	port := "80"
	if app.Secure() {
		port = "443"
	}
	if u, err := url.Parse(app.String()); err == nil && u.Port() != "" {
		port = u.Port()
	}
	return net.JoinHostPort(app.Host(), port)
}

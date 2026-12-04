package server

import (
	"net"
	"net/http"
	"net/url"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp/filters"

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
// public says whether the listener faces the internet: there a caller's trace context starts no
// child of ours, only a link from a new trace, so a client neither joins our traces nor decides
// their sampling. The internal listener's callers are operators, whose trace it continues.
func instrument(app origin.Origin, public bool) func(http.Handler) http.Handler {
	opts := []otelhttp.Option{
		// server.address and server.port are the Instance's, never the request's Host: a tracking
		// domain is a Workspace's, which ADR 0018 keeps out of labels, and a client may send any Host,
		// each of which would be a series of its own.
		otelhttp.WithServerName(serverName(app)),
		// The probes are not measured, as they are not logged (accessLog).
		otelhttp.WithFilter(filters.None(filters.Path(paths.Healthz), filters.Path(paths.Readyz))),
	}
	if public {
		opts = append(opts, otelhttp.WithPublicEndpointFn(func(*http.Request) bool { return true }))
	}
	return otelhttp.NewMiddleware("http.server", opts...)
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

// Package httptelemetry builds every outbound HTTP client of the app (ADR 0224): traced, with client
// metrics, and without the full URL on a span, since a URL can carry a credential in its path or in
// any query parameter. otelhttp's own default only redacts recognized keys. It also names the inbound
// requests by the route that answered them (ADR 0204).
package httptelemetry

import (
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"

	"github.com/getsphericon/sphericon/internal/infra/redactspan"
)

// Option changes the client New builds.
type Option func(*config)

type config struct {
	withoutDestination bool
	transport          http.RoundTripper
	timeout            time.Duration
	checkRedirect      func(req *http.Request, via []*http.Request) error
}

// WithoutDestination also omits the host and port from the client's metrics, for a destination that
// can be set per Workspace (webhooks), or one that names the party behind a Workspace (Telegram,
// signed release downloads).
func WithoutDestination() Option {
	return func(c *config) { c.withoutDestination = true }
}

// WithTransport sets the transport the traced one wraps (the default transport when not set): a
// library's own, one that dials through a proxy or a guard, or a recorded one in a test.
func WithTransport(base http.RoundTripper) Option {
	return func(c *config) { c.transport = base }
}

// WithTimeout bounds each call (no bound when not set).
func WithTimeout(timeout time.Duration) Option {
	return func(c *config) { c.timeout = timeout }
}

// WithCheckRedirect sets the redirect policy of the client (the default policy when not set).
func WithCheckRedirect(check func(req *http.Request, via []*http.Request) error) Option {
	return func(c *config) { c.checkRedirect = check }
}

// New is the one HTTP client for an outbound call: traced, its spans without the full URL.
func New(opts ...Option) *http.Client {
	var cfg config
	for _, opt := range opts {
		opt(&cfg)
	}
	otelOpts := []otelhttp.Option{otelhttp.WithTracerProvider(redactspan.NewProvider(semconv.URLFullKey))}
	if cfg.withoutDestination {
		otelOpts = append(otelOpts, otelhttp.WithMeterProvider(privateURLMeterProvider{otel.GetMeterProvider()}))
	}
	return &http.Client{
		Transport:     otelhttp.NewTransport(cfg.transport, otelOpts...),
		Timeout:       cfg.timeout,
		CheckRedirect: cfg.checkRedirect,
	}
}

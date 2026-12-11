// Package httptelemetry builds every outbound HTTP client of the app (ADR 0224): traced, with client
// metrics, and without the full URL on a span, since a URL can carry a credential in its path or in
// any query parameter. otelhttp's own default only redacts recognized keys.
package httptelemetry

import (
	"net/http"
	"time"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/semconv/v1.45.0"

	"github.com/getsphericon/sphericon/internal/infra/redactspan"
)

// Option changes what a client reports.
type Option func(*config)

type config struct{ withoutDestination bool }

// WithoutDestination also omits the host and port from the client's metrics, for a destination that
// can be set per Workspace (webhooks), or one that names the party behind a Workspace (Telegram,
// signed release downloads).
func WithoutDestination() Option {
	return func(c *config) { c.withoutDestination = true }
}

// NewClient is the HTTP client for an outbound call: traced, its spans without the full URL, and
// timeout bounds each call (0 for none).
func NewClient(timeout time.Duration, opts ...Option) *http.Client {
	return &http.Client{Transport: NewTransport(nil, opts...), Timeout: timeout}
}

// Instrument traces the calls of client, whose own transport (nil: the default) it wraps, and
// returns it. Use it on a client a library builds or one that needs a transport of its own.
func Instrument(client *http.Client, opts ...Option) *http.Client {
	client.Transport = NewTransport(client.Transport, opts...)
	return client
}

// NewTransport is the traced transport that NewClient and Instrument put around base (nil: the
// default transport).
func NewTransport(base http.RoundTripper, opts ...Option) http.RoundTripper {
	var cfg config
	for _, opt := range opts {
		opt(&cfg)
	}
	otelOpts := []otelhttp.Option{otelhttp.WithTracerProvider(redactspan.NewProvider(semconv.URLFullKey))}
	if cfg.withoutDestination {
		otelOpts = append(otelOpts, otelhttp.WithMeterProvider(privateURLMeterProvider{otel.GetMeterProvider()}))
	}
	return otelhttp.NewTransport(base, otelOpts...)
}

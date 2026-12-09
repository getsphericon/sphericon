// Package httptelemetry instruments outbound HTTP calls that carry credentials in URLs.
package httptelemetry

import (
	"context"
	"net/http"
	"slices"

	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
)

// NewPrivateURLTransport instruments calls whose URL may carry credentials in the path or in
// arbitrary query parameters. otelhttp's default only redacts recognized keys, so omit the full
// URL and free-form error descriptions on these client spans. The underlying request and error
// still go to their ordinary destinations.
func NewPrivateURLTransport(base http.RoundTripper) http.RoundTripper {
	return otelhttp.NewTransport(base, otelhttp.WithTracerProvider(privateURLProvider{}))
}

// NewPrivateDestinationTransport also omits the host and port from metrics for
// a destination that can be set per Workspace.
func NewPrivateDestinationTransport(base http.RoundTripper) http.RoundTripper {
	return otelhttp.NewTransport(base,
		otelhttp.WithTracerProvider(privateURLProvider{}),
		otelhttp.WithMeterProvider(privateURLMeterProvider{otel.GetMeterProvider()}),
	)
}

type privateURLProvider struct {
	embedded.TracerProvider
}

func (privateURLProvider) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	return privateURLTracer{name: name, options: opts}
}

type privateURLTracer struct {
	embedded.Tracer

	name    string
	options []trace.TracerOption
}

//nolint:spancheck // otelhttp ends the returned span on transport errors and response body completion.
func (t privateURLTracer) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	// Match otelhttp's ordinary provider selection when it can use the active parent provider.
	provider := otel.GetTracerProvider()
	if parent := trace.SpanFromContext(ctx); parent.SpanContext().IsValid() {
		provider = parent.TracerProvider()
	}
	ctx, span := provider.Tracer(t.name, t.options...).Start(ctx, name, opts...)
	// The wrapper is for otelhttp only. Any inner instrumentation sees the SDK span in ctx.
	return ctx, privateURLSpan{Span: span}
}

type privateURLSpan struct {
	trace.Span
}

func (s privateURLSpan) SetAttributes(attributes ...attribute.KeyValue) {
	s.Span.SetAttributes(slices.DeleteFunc(slices.Clone(attributes), func(kv attribute.KeyValue) bool {
		return kv.Key == semconv.URLFullKey
	})...)
}

func (s privateURLSpan) SetStatus(code codes.Code, _ string) {
	s.Span.SetStatus(code, "")
}

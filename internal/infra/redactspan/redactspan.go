// Package redactspan is the one tracer provider that records spans without the values an
// instrumented call carries: a status description and an error's message (a PostgreSQL error or an
// HTTP transport error can hold a bound value or a credential from a URL), and any attribute the
// caller names. The database (internal/infra/db) and the outbound HTTP clients
// (internal/infra/httptelemetry) both trace through it.
package redactspan

import (
	"context"
	"fmt"
	"slices"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/embedded"
)

// NewProvider returns a provider whose spans keep the error type and the status code, drop the
// status description and the error message, and omit the attributes with the keys omit. It starts
// spans like otelhttp's own default: on the active parent's provider, else the global one.
func NewProvider(omit ...attribute.Key) trace.TracerProvider {
	return provider{omit: omit}
}

type provider struct {
	embedded.TracerProvider

	omit []attribute.Key
}

func (p provider) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	return tracer{name: name, options: opts, omit: p.omit}
}

type tracer struct {
	embedded.Tracer

	name    string
	options []trace.TracerOption
	omit    []attribute.Key
}

//nolint:spancheck // the instrumentation library ends the returned span.
func (t tracer) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	base := otel.GetTracerProvider()
	if parent := trace.SpanFromContext(ctx); parent.SpanContext().IsValid() {
		base = parent.TracerProvider()
	}
	ctx, span := base.Tracer(t.name, t.options...).Start(ctx, name, opts...)
	wrapped := redactedSpan{Span: span, omit: t.omit}
	// An instrumentation that takes the span from the returned context sees the redacting one.
	return trace.ContextWithSpan(ctx, wrapped), wrapped
}

type redactedSpan struct {
	trace.Span

	omit []attribute.Key
}

func (s redactedSpan) SetAttributes(attributes ...attribute.KeyValue) {
	s.Span.SetAttributes(slices.DeleteFunc(slices.Clone(attributes), func(kv attribute.KeyValue) bool {
		return slices.Contains(s.omit, kv.Key)
	})...)
}

func (s redactedSpan) RecordError(err error, _ ...trace.EventOption) {
	if err != nil {
		s.AddEvent(semconv.ExceptionEventName, trace.WithAttributes(semconv.ExceptionType(fmt.Sprintf("%T", err))))
	}
}

func (s redactedSpan) SetStatus(code codes.Code, _ string) {
	s.Span.SetStatus(code, "")
}

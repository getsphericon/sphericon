package db

import (
	"context"
	"fmt"

	"github.com/exaring/otelpgx"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/semconv/v1.45.0"
	"go.opentelemetry.io/otel/trace"
)

func newQueryTracer() *otelpgx.Tracer {
	// Keep statements and SQLSTATE. pgx encoding errors and PostgreSQL error messages
	// can contain bound values even when otelpgx's argument recording is disabled.
	return otelpgx.NewTracer(otelpgx.WithTracerProvider(queryTracerProvider{otel.GetTracerProvider()}))
}

type queryTracerProvider struct{ trace.TracerProvider }

func (p queryTracerProvider) Tracer(name string, opts ...trace.TracerOption) trace.Tracer {
	return queryTracer{p.TracerProvider.Tracer(name, opts...)}
}

type queryTracer struct{ trace.Tracer }

//nolint:spancheck // otelpgx ends the span in its pgx trace callbacks.
func (t queryTracer) Start(ctx context.Context, name string, opts ...trace.SpanStartOption) (context.Context, trace.Span) {
	ctx, span := t.Tracer.Start(ctx, name, opts...)
	wrapped := querySpan{span}
	// otelpgx retrieves the span from the returned context in its end callbacks.
	return trace.ContextWithSpan(ctx, wrapped), wrapped
}

type querySpan struct{ trace.Span }

func (s querySpan) RecordError(err error, _ ...trace.EventOption) {
	if err != nil {
		s.AddEvent(semconv.ExceptionEventName, trace.WithAttributes(semconv.ExceptionType(fmt.Sprintf("%T", err))))
	}
}

func (s querySpan) SetStatus(code codes.Code, _ string) {
	s.Span.SetStatus(code, "")
}

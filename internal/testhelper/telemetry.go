package testhelper

import (
	"context"
	"io"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

// IsolateOtel clears the OTel config file variable and restores the process-wide OTel globals when
// the test ends, so a test may call telemetry.Setup without leaking providers.
func IsolateOtel(t *testing.T) {
	t.Helper()
	// The first propagator a process sets becomes the delegate of OTel's default one for good, and
	// restoring that default later would keep delegating to it: a test that sets a propagator would
	// leak it into every test after it (a traceparent on a request a recording replays). The first
	// set is made here, to a propagator that does nothing, so what is restored is a real one.
	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator())
	prevTP := otel.GetTracerProvider()
	prevMP := otel.GetMeterProvider()
	prevProp := otel.GetTextMapPropagator()
	t.Cleanup(func() {
		otel.SetTracerProvider(prevTP)
		otel.SetMeterProvider(prevMP)
		otel.SetTextMapPropagator(prevProp)
	})
	t.Setenv("OTEL_CONFIG_FILE", "")
}

// RecordSpans isolates the OTel globals (IsolateOtel), installs a tracer provider that records
// every ended span, and the W3C trace context propagator, so an outgoing request carries a
// traceparent a test server can read back with RemoteSpan.
func RecordSpans(t *testing.T) *tracetest.SpanRecorder {
	t.Helper()
	IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder)))
	otel.SetTextMapPropagator(propagation.TraceContext{})
	return recorder
}

// TracedParent starts a span named name on the provider RecordSpans installed and ends it when
// the test ends; the returned context is the caller context of the call under test.
func TracedParent(t *testing.T, name string) (context.Context, trace.Span) {
	t.Helper()
	ctx, parent := otel.Tracer("test").Start(t.Context(), name)
	t.Cleanup(func() { parent.End() })
	return ctx, parent
}

// RemoteSpan is the span context a test server reads from the traceparent of the request it
// received: the client span the caller made for it, marked remote.
func RemoteSpan(r *http.Request) trace.SpanContext {
	return trace.SpanContextFromContext(propagation.TraceContext{}.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
}

// SpanByRemote is the ended span that a received traceparent (RemoteSpan) identifies.
func SpanByRemote(t *testing.T, recorder *tracetest.SpanRecorder, remote trace.SpanContext) sdktrace.ReadOnlySpan {
	t.Helper()
	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	return span
}

// RequireClientSpan is SpanByRemote that also requires the span to be a client span whose parent
// is the given span context.
func RequireClientSpan(t *testing.T, recorder *tracetest.SpanRecorder, remote, parent trace.SpanContext) sdktrace.ReadOnlySpan {
	t.Helper()
	span := SpanByRemote(t, recorder, remote)
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent, span.Parent())
	return span
}

// AttrKeys lists the attribute keys of a span.
func AttrKeys(span sdktrace.ReadOnlySpan) []attribute.Key {
	return lo.Map(span.Attributes(), func(a attribute.KeyValue, _ int) attribute.Key { return a.Key })
}

// OtelhttpMetric is the otelhttp-scope metric of that name that reader has collected so far.
func OtelhttpMetric(t *testing.T, reader sdkmetric.Reader, name string) metricdata.Metrics {
	t.Helper()
	var metrics metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(t.Context(), &metrics))
	scope, ok := lo.Find(metrics.ScopeMetrics, func(s metricdata.ScopeMetrics) bool { return s.Scope.Name == otelhttp.ScopeName })
	require.True(t, ok, "the HTTP client records metrics under the otelhttp scope")
	metric, ok := lo.Find(scope.Metrics, func(m metricdata.Metrics) bool { return m.Name == name })
	require.True(t, ok, "the otelhttp scope records %s", name)
	return metric
}

// InstallOtel isolates the OTel globals (IsolateOtel), runs setup (telemetry.Setup
// bound to a config; passed in so telemetry's own tests can use it without an import
// cycle) and shuts it down when the test ends.
func InstallOtel(t *testing.T, setup func(context.Context) (func(context.Context) error, error)) {
	t.Helper()
	IsolateOtel(t)
	stop, err := setup(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stop(context.WithoutCancel(t.Context()))) })
}

// HTTPGet performs a GET against a real listener and returns the status and body.
func HTTPGet(t *testing.T, url string) (status int, body string) {
	t.Helper()
	code, body, err := TryHTTPGet(t.Context(), url)
	require.NoError(t, err)
	return code, body
}

// TryHTTPGet is HTTPGet without test assertions, safe to call from a polling
// goroutine such as require.Eventually.
func TryHTTPGet(ctx context.Context, url string) (status int, body string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return 0, "", err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return 0, "", err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, "", err
	}
	return resp.StatusCode, string(raw), nil
}

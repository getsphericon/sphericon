package webhook_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/metric/metricdata"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAllowlistedWebhookTracesDeliveryWithoutRecordingItsURL(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	reader := sdkmetric.NewManualReader()
	mp := sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader))
	otel.SetMeterProvider(mp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	ctx, parent := tp.Tracer("test").Start(t.Context(), "deliver webhook")
	t.Cleanup(func() { parent.End() })

	type request struct{ header, query string }
	received := make(chan request, 1)
	srv, allow := receiver(t, func(w http.ResponseWriter, r *http.Request) {
		received <- request{header: r.Header.Get("Traceparent"), query: r.URL.RawQuery}
		w.WriteHeader(http.StatusAccepted)
	})
	client := webhook.NewClientAllowing(2*time.Second, allow)
	const queryOnWire = "token=webhook-secret&sig=another-secret"
	err := webhook.Post(ctx, client, webhook.Call{URL: srv.URL + "/hook?" + queryOnWire, Body: []byte("{}")})
	require.NoError(t, err)

	hit := testhelper.Receive(t, received, "the webhook receiver received the delivery")
	remote := trace.SpanContextFromContext(propagation.TraceContext{}.Extract(ctx, propagation.MapCarrier{"traceparent": hit.header}))
	clientSpan, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	assert.Equal(t, trace.SpanKindClient, clientSpan.SpanKind())
	assert.Equal(t, parent.SpanContext(), clientSpan.Parent())
	assert.Equal(t, queryOnWire, hit.query)
	hasURL := lo.ContainsBy(clientSpan.Attributes(), func(a attribute.KeyValue) bool { return a.Key == "url.full" })
	assert.False(t, hasURL)

	var metrics metricdata.ResourceMetrics
	require.NoError(t, reader.Collect(ctx, &metrics))
	httpMetrics, ok := lo.Find(metrics.ScopeMetrics, func(scope metricdata.ScopeMetrics) bool {
		return scope.Scope.Name == otelhttp.ScopeName
	})
	require.True(t, ok, "the HTTP client records metrics under the otelhttp scope")
	hasDuration := lo.ContainsBy(httpMetrics.Metrics, func(m metricdata.Metrics) bool {
		return m.Name == "http.client.request.duration"
	})
	assert.True(t, hasDuration)
}

func TestGuardedWebhookTracesRefusedDialWithoutRecordingItsURL(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, parent := tp.Tracer("test").Start(t.Context(), "deliver webhook")
	t.Cleanup(func() { parent.End() })

	srv, _ := receiver(t, http.NotFound)
	err := webhook.Post(ctx, webhook.NewClient(2*time.Second), webhook.Call{URL: srv.URL + "/hook?token=webhook-secret", Body: []byte("{}")})
	require.Error(t, err)

	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanKind() == trace.SpanKindClient && span.Parent().Equal(parent.SpanContext())
	})
	require.True(t, ok, "the guarded dial produced a client span")
	assert.Equal(t, codes.Error, span.Status().Code)
	assert.Empty(t, span.Status().Description)
	hasURL := lo.ContainsBy(span.Attributes(), func(a attribute.KeyValue) bool { return a.Key == "url.full" })
	assert.False(t, hasURL)
}

package privaterelayranges

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
)

func TestHTTPSourceTracesThePrivateRelayFetch(t *testing.T) {
	previous := otel.GetTextMapPropagator()
	t.Cleanup(func() { otel.SetTextMapPropagator(previous) })
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, parent := tp.Tracer("test").Start(t.Context(), "refresh Private Relay ranges")
	t.Cleanup(func() { parent.End() })

	var remote trace.SpanContext
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote = trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		_, _ = w.Write([]byte("172.224.224.0/31,GB,GB-LND,London,\n"))
	}))
	t.Cleanup(srv.Close)

	source := NewHTTPSource()
	source.url = srv.URL
	body, err := source.Fetch(ctx)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent.SpanContext(), span.Parent())
}

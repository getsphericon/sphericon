package privaterelayranges_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/domain/sending/privaterelayranges"
	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestHTTPSourceTracesThePrivateRelayFetch(t *testing.T) {
	testhelper.IsolateOtel(t)
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	ctx, parent := tp.Tracer("test").Start(t.Context(), "refresh Private Relay ranges")
	t.Cleanup(func() { parent.End() })

	received := make(chan trace.SpanContext, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		_, _ = w.Write([]byte("172.224.224.0/31,GB,GB-LND,London,\n"))
	}))
	t.Cleanup(srv.Close)

	source := privaterelayranges.NewHTTPSource(srv.URL, httptelemetry.New(httptelemetry.WithTimeout(time.Minute)))
	body, err := source.Fetch(ctx)
	require.NoError(t, err)
	require.NoError(t, body.Close())

	remote := testhelper.Receive(t, received, "the Private Relay source reached the server")
	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent.SpanContext(), span.Parent())
}

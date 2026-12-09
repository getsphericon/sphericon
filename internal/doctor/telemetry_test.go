package doctor_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/doctor"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestDefaultDoctorClientTracesItsHealthCheck(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "doctor")
	t.Cleanup(func() { parent.End() })

	var remote trace.SpanContext
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote = trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(srv.Close)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL+"/healthz?sig=private-signature", http.NoBody)
	require.NoError(t, err)
	resp, err := doctor.DefaultSeams().HTTP.Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent.SpanContext(), span.Parent())
	fullURL, ok := lo.Find(span.Attributes(), func(a attribute.KeyValue) bool { return a.Key == "url.full" })
	require.True(t, ok)
	assert.Equal(t, srv.URL+"/healthz?sig=REDACTED", fullURL.Value.AsString())
}

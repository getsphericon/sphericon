package twilio_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTwilioTracesARefusedSendWithItsCallerContext(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "send SMS")
	t.Cleanup(func() { parent.End() })

	received := make(chan trace.SpanContext, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":21211,"message":"Invalid 'To' Phone Number"}`))
	}))
	t.Cleanup(srv.Close)
	account, err := twilio.New(srv.URL, twilio.Config{
		AccountSID: "AC00000000000000000000000000000000",
		Secret:     "test",
		From:       "+15017250604",
	})
	require.NoError(t, err)
	_, err = account.Send(ctx, messaging.SMSMessage{To: "+15551234567", Body: "Hello"})
	require.Error(t, err)

	remote := testhelper.Receive(t, received, "Twilio received the send")
	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent.SpanContext(), span.Parent())
	assert.Equal(t, codes.Error, span.Status().Code)
}

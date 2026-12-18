package twilio_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	shared "github.com/getsphericon/integrations/providers/twilio"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/twilio"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestTwilioTracesARefusedSendWithItsCallerContext(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "send SMS")

	received := make(chan trace.SpanContext, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- testhelper.RemoteSpan(r)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"code":21211,"message":"Invalid 'To' Phone Number"}`))
	}))
	t.Cleanup(srv.Close)
	executor := providerexec.NewRegistry()
	require.NoError(t, executor.Register(shared.New(httptelemetry.New(), srv.URL)))
	sender := twilio.Config{
		AccountSID: "AC00000000000000000000000000000000",
		Secret:     "test",
		From:       "+15017250604",
	}.Sender(executor)
	_, err := sender.Send(ctx, messaging.SMSMessage{To: "+15551234567", Body: "Hello"})
	require.Error(t, err)

	remote := testhelper.Receive(t, received, "Twilio received the send")
	span := testhelper.SpanByRemote(t, recorder, remote)
	executorSpan := testhelper.SpanByRemote(t, recorder, span.Parent().WithRemote(true))
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent.SpanContext(), executorSpan.Parent())
	assert.Equal(t, codes.Error, span.Status().Code)
}

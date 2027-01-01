package webhook_test

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestAllowlistedWebhookTracesDeliveryWithoutRecordingItsURL(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	reader := sdkmetric.NewManualReader()
	otel.SetMeterProvider(sdkmetric.NewMeterProvider(sdkmetric.WithReader(reader)))
	ctx, parent := testhelper.TracedParent(t, "deliver webhook")

	type request struct {
		remote trace.SpanContext
		query  string
	}
	received := make(chan request, 1)
	srv, allow := receiver(t, func(w http.ResponseWriter, r *http.Request) {
		received <- request{remote: testhelper.RemoteSpan(r), query: r.URL.RawQuery}
		w.WriteHeader(http.StatusAccepted)
	})
	client := webhook.NewClientAllowing(2*time.Second, allow)
	query := url.Values{"token": {"webhook-secret"}, "sig": {"another-secret"}}
	err := webhook.Post(ctx, client, webhook.Call{URL: applink.At("/hook").With(query).On(origin.Origin(srv.URL)), Body: []byte("{}")})
	require.NoError(t, err)

	hit := testhelper.Receive(t, received, "the webhook receiver received the delivery")
	clientSpan := testhelper.RequireClientSpan(t, recorder, hit.remote, parent.SpanContext())
	assert.Equal(t, query.Encode(), hit.query)
	assert.NotContains(t, testhelper.AttrKeys(clientSpan), attribute.Key("url.full"))
	testhelper.OtelhttpMetric(t, reader, "http.client.request.duration")
}

func TestGuardedWebhookTracesRefusedDialWithoutRecordingItsURL(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "deliver webhook")

	srv, _ := receiver(t, http.NotFound)
	err := webhook.Post(ctx, webhook.NewClient(2*time.Second), webhook.Call{URL: applink.At("/hook").With(url.Values{"token": {"webhook-secret"}}).On(origin.Origin(srv.URL)), Body: []byte("{}")})
	require.ErrorContains(t, err, "not found in allowlist")

	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanKind() == trace.SpanKindClient && span.Parent().Equal(parent.SpanContext())
	})
	require.True(t, ok, "the guarded dial produced a client span")
	assert.Equal(t, codes.Error, span.Status().Code)
	assert.Empty(t, span.Status().Description)
	assert.NotContains(t, testhelper.AttrKeys(span), attribute.Key("url.full"))
}

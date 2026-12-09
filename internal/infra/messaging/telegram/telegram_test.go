package telegram_test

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

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/telegram"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const token = "123456789:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func unreachableBot(t *testing.T) *telegram.Bot {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // nothing listens at url any more: the connection fails
	b, err := telegram.New(url, token)
	require.NoError(t, err)
	return b
}

func TestConnectionFailureNeverExposesTheToken(t *testing.T) {
	b := unreachableBot(t)

	_, err := b.GetMe(t.Context())
	require.Error(t, err)
	require.NotContains(t, err.Error(), token)
	require.NotContains(t, err.Error(), "123456789:")

	_, err = b.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: "42", Text: "hi"})
	require.Error(t, err)
	require.NotContains(t, err.Error(), token, err.Error())

	require.NotContains(t, b.DeleteWebhook(t.Context()).Error(), token)
}

func TestGetMeTracesTheBotRequestWithoutItsToken(t *testing.T) {
	testhelper.IsolateOtel(t)
	recorder := tracetest.NewSpanRecorder()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	propagator := propagation.TraceContext{}
	otel.SetTextMapPropagator(propagator)
	ctx, parent := tp.Tracer("test").Start(t.Context(), "read bot identity")
	t.Cleanup(func() { parent.End() })

	type request struct {
		path   string
		remote trace.SpanContext
	}
	received := make(chan request, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		remote := trace.SpanContextFromContext(propagator.Extract(r.Context(), propagation.HeaderCarrier(r.Header)))
		received <- request{path: r.URL.Path, remote: remote}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":123456789,"is_bot":true,"first_name":"Test","username":"test_bot"}}`))
	}))
	t.Cleanup(srv.Close)
	bot, err := telegram.New(srv.URL, token)
	require.NoError(t, err)
	_, err = bot.GetMe(ctx)
	require.NoError(t, err)

	hit := testhelper.Receive(t, received, "Telegram received the bot lookup")
	assert.Equal(t, "/bot"+token+"/getMe", hit.path)
	span, ok := lo.Find(recorder.Ended(), func(span sdktrace.ReadOnlySpan) bool {
		return span.SpanContext().WithRemote(true).Equal(hit.remote)
	})
	require.True(t, ok, "the received traceparent identifies a completed client span")
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.Equal(t, parent.SpanContext(), span.Parent())
	hasURL := lo.ContainsBy(span.Attributes(), func(a attribute.KeyValue) bool { return a.Key == "url.full" })
	assert.False(t, hasURL)
}

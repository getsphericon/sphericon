package telegram_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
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
	b := telegram.New(url, "telegram", map[string]string{"token": token})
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

	require.NotContains(t, b.DeleteWebhook(t.Context(), "https://example.com/hooks/bot").Error(), token)
}

func TestGetMeTracesTheBotRequestWithoutItsToken(t *testing.T) {
	recorder := testhelper.RecordSpans(t)
	ctx, parent := testhelper.TracedParent(t, "read bot identity")

	type request struct {
		path   string
		remote trace.SpanContext
	}
	received := make(chan request, 1)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		received <- request{path: r.URL.Path, remote: testhelper.RemoteSpan(r)}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"result":{"id":123456789,"is_bot":true,"first_name":"Test","username":"test_bot"}}`))
	}))
	t.Cleanup(srv.Close)
	bot := telegram.New(srv.URL, "telegram", map[string]string{"token": token})
	_, err := bot.GetMe(ctx)
	require.NoError(t, err)

	hit := testhelper.Receive(t, received, "Telegram received the bot lookup")
	assert.Equal(t, "/bot"+token+"/getMe", hit.path)
	span := testhelper.RequireClientSpan(t, recorder, hit.remote, parent.SpanContext())
	assert.NotContains(t, testhelper.AttrKeys(span), attribute.Key("url.full"))
}

// A transport error after the request was written may mean Telegram took the message: it is
// ambiguous, and carries no token. An answer and a failure before the request was written are not
// (ADR 0245).
func TestSendMessageClassifiesTransportErrorsByWhetherTheRequestWasWritten(t *testing.T) {
	msg := messaging.TelegramMessage{ChatID: "42", Text: "hi"}

	t.Run("a connection closed after the request was read is ambiguous", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			_, copyErr := io.Copy(io.Discard, r.Body)
			assert.NoError(t, copyErr)
			conn, _, err := w.(http.Hijacker).Hijack()
			assert.NoError(t, err)
			assert.NoError(t, conn.Close())
		}))
		t.Cleanup(srv.Close)
		bot := telegram.New(srv.URL, "telegram", map[string]string{"token": token})
		_, err := bot.SendMessage(t.Context(), msg)
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
		assert.NotContains(t, err.Error(), token)
	})

	t.Run("an answer that never came is ambiguous", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
		t.Cleanup(srv.Close)
		t.Cleanup(func() { close(release) })
		bot := telegram.New(srv.URL, "telegram", map[string]string{"token": token})
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		t.Cleanup(cancel)
		_, err := bot.SendMessage(ctx, msg)
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
	})

	t.Run("a refused connection is not ambiguous", func(t *testing.T) {
		_, err := unreachableBot(t).SendMessage(t.Context(), msg)
		require.Error(t, err)
		assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
	})

	t.Run("a refusal from the Bot API is an answer, not ambiguous", func(t *testing.T) {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusBadRequest)
			_, writeErr := io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: chat not found"}`)
			assert.NoError(t, writeErr)
		}))
		t.Cleanup(srv.Close)
		bot := telegram.New(srv.URL, "telegram", map[string]string{"token": token})
		_, err := bot.SendMessage(t.Context(), msg)
		require.Error(t, err)
		assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
	})
}

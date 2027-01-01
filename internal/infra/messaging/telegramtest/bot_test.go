package telegramtest_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	provider "github.com/getsphericon/integrations/providers/telegram"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/getsphericon/sphericon/internal/infra/httptelemetry"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const token = "123456789:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA"

func fixtureBot(t *testing.T, apiURL, token string, transport http.RoundTripper) (messaging.TelegramBot, *integrationexecutor.Registry) {
	t.Helper()
	executor := integrationexecutor.NewRegistry()
	client := httptelemetry.New(httptelemetry.WithTransport(transport), httptelemetry.WithoutDestination())
	require.NoError(t, executor.Register(provider.New(client, apiURL)))
	return messaging.ExecutorTelegramBot{Executor: executor, Authorization: messaging.AccountAuthorization{Account: &v1.Account{ProviderId: provider.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"token": token})}}}, executor
}

func botAccount(token string) *v1.CheckConnectionRequest {
	return &v1.CheckConnectionRequest{
		Account: &v1.Account{ProviderId: provider.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"token": token})},
	}
}

func unreachableBot(t *testing.T) (messaging.TelegramBot, *integrationexecutor.Registry) {
	t.Helper()
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close() // nothing listens at url any more: the connection fails
	return fixtureBot(t, url, token, nil)
}

func TestConnectionFailureNeverExposesTheToken(t *testing.T) {
	bot, executor := unreachableBot(t)

	report, err := executor.CheckConnection(t.Context(), botAccount(token))
	require.NoError(t, err)
	require.Equal(t, v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, report.GetIssue().GetKind())
	require.NotContains(t, report.String(), token)

	_, err = bot.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: "42", Text: "hi"})
	require.ErrorIs(t, err, messaging.ErrNotAnswering)
	require.NotContains(t, err.Error(), token)

	release, err := executor.ConfigureHook(t.Context(), &v1.ConfigureHookRequest{
		Account: &v1.Account{ProviderId: provider.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"token": token})},
		Action:  v1.HookAction_HOOK_ACTION_RELEASE,
		Url:     "https://example.com/hooks/bot",
	})
	require.NoError(t, err)
	require.Equal(t, v1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE, release.GetIssue().GetKind())
	require.NotContains(t, release.String(), token)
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
	_, executor := fixtureBot(t, srv.URL, token, nil)
	report, err := executor.CheckConnection(ctx, botAccount(token))
	require.NoError(t, err)
	require.Equal(t, v1.CheckState_CHECK_STATE_AVAILABLE, report.GetAccess())

	hit := testhelper.Receive(t, received, "Telegram received the bot lookup")
	assert.Equal(t, applink.At("/", "bot"+token, "getMe").String(), hit.path)
	span := testhelper.SpanByRemote(t, recorder, hit.remote)
	executorSpan := testhelper.RequireClientSpan(t, recorder, span.Parent().WithRemote(true), parent.SpanContext())
	assert.Equal(t, trace.SpanKindClient, span.SpanKind())
	assert.NotContains(t, testhelper.AttrKeys(executorSpan), attribute.Key("url.full"))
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
		bot, _ := fixtureBot(t, srv.URL, token, nil)
		_, err := bot.SendMessage(t.Context(), msg)
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
		assert.NotContains(t, err.Error(), token)
	})

	t.Run("an answer that never came is ambiguous", func(t *testing.T) {
		release := make(chan struct{})
		srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
		t.Cleanup(srv.Close)
		t.Cleanup(func() { close(release) })
		bot, _ := fixtureBot(t, srv.URL, token, nil)
		ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
		t.Cleanup(cancel)
		_, err := bot.SendMessage(ctx, msg)
		require.ErrorIs(t, err, messaging.ErrAmbiguous)
	})

	t.Run("a refused connection is not ambiguous", func(t *testing.T) {
		bot, _ := unreachableBot(t)
		_, err := bot.SendMessage(t.Context(), msg)
		require.ErrorIs(t, err, messaging.ErrNotAnswering)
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
		bot, _ := fixtureBot(t, srv.URL, token, nil)
		_, err := bot.SendMessage(t.Context(), msg)
		require.ErrorContains(t, err, "chat_not_found")
		assert.NotErrorIs(t, err, messaging.ErrAmbiguous)
	})
}

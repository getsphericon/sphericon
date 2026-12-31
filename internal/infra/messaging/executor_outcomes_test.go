package messaging_test

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	integrationv1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/types/known/durationpb"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func TestExecutorSendsReportQuotaInBothModes(t *testing.T) {
	emailEndpoint := quotaFixtureHTTP(t, http.StatusTooManyRequests,
		"TooManyRequestsException", `{"message":"Daily message quota exceeded: private provider detail"}`)
	smsEndpoint := quotaFixtureHTTP(t, http.StatusPaymentRequired, "", `{"detail":"private provider detail"}`)
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(ses.New(emailEndpoint.Client())))
	require.NoError(t, registry.Register(vonage.New(smsEndpoint.Client(), smsEndpoint.URL)))

	for mode, executor := range map[string]providerexec.Executor{"embedded": registry, "remote": integrationstest.Remote(t, registry)} {
		t.Run(mode, func(t *testing.T) {
			email := messaging.ExecutorEmailSender{
				Executor: executor, Address: "sender@example.com",
				Authorization: messaging.AccountAuthorization{Account: &integrationv1.Account{ProviderId: ses.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"region": "eu-west-1", "accessKeyId": "fixture", "secretAccessKey": "fixture-secret", "endpoint": emailEndpoint.URL})}},
			}
			sms := messaging.ExecutorSMSSender{
				Executor: executor, Settings: map[string]string{"from": "+15017250604"},
				Authorization: messaging.AccountAuthorization{Account: &integrationv1.Account{ProviderId: vonage.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"apiKey": "fixture", "apiSecret": "fixture-secret"})}},
			}

			_, emailErr := email.Send(t.Context(), messaging.EmailMessage{Unsigned: true, To: "recipient@example.com", Text: "private message"})
			_, smsErr := sms.Send(t.Context(), messaging.SMSMessage{To: "+15551234567", Body: "private message"})
			require.ErrorIs(t, emailErr, messaging.ErrQuotaExceeded)
			require.ErrorIs(t, smsErr, messaging.ErrQuotaExceeded)
			require.ErrorContains(t, emailErr, "quota_exceeded")
			require.ErrorContains(t, smsErr, "quota_exceeded")
			assert.NotContains(t, emailErr.Error(), "private")
			assert.NotContains(t, smsErr.Error(), "private")
		})
	}
}

// scriptedExecutor answers every operation as the test says.
type scriptedExecutor struct {
	integrationexecutor.Registry

	sms       *integrationv1.SendSMSResponse
	smsErr    error
	telegram  *integrationv1.SendTelegramResponse
	templates *integrationv1.ListWhatsAppTemplatesResponse
}

func (e *scriptedExecutor) SendSMS(context.Context, *integrationv1.SendSMSRequest) (*integrationv1.SendSMSResponse, error) {
	return e.sms, e.smsErr
}

func (e *scriptedExecutor) SendTelegram(context.Context, *integrationv1.SendTelegramRequest) (*integrationv1.SendTelegramResponse, error) {
	return e.telegram, nil
}

func (e *scriptedExecutor) ListWhatsAppTemplates(context.Context, *integrationv1.ListWhatsAppTemplatesRequest) (*integrationv1.ListWhatsAppTemplatesResponse, error) {
	return e.templates, nil
}

// waitOf is the wait err carries, zero when the provider named none.
func waitOf(err error) time.Duration {
	if asked, ok := errors.AsType[*messaging.WaitError](err); ok {
		return asked.Wait
	}
	return 0
}

func TestARefusalForCapacityCarriesTheWaitTheProviderAskedFor(t *testing.T) {
	for name, c := range map[string]struct {
		diagnostic integrationv1.Diagnostic
		asked      *durationpb.Duration
		cause      error
		want       time.Duration
	}{
		"a throttle":            {integrationv1.Diagnostic_DIAGNOSTIC_THROTTLED, durationpb.New(5 * time.Minute), messaging.ErrBusy, 5 * time.Minute},
		"a spent quota":         {integrationv1.Diagnostic_DIAGNOSTIC_QUOTA_EXCEEDED, durationpb.New(3 * time.Hour), messaging.ErrQuotaExceeded, 3 * time.Hour},
		"a wait of a day":       {integrationv1.Diagnostic_DIAGNOSTIC_THROTTLED, durationpb.New(24 * time.Hour), messaging.ErrBusy, 6 * time.Hour},
		"no way to the service": {integrationv1.Diagnostic_DIAGNOSTIC_PROVIDER_TRANSPORT, nil, messaging.ErrNotAnswering, 0},
		"a throttle on its own": {integrationv1.Diagnostic_DIAGNOSTIC_THROTTLED, nil, messaging.ErrBusy, 0},
	} {
		t.Run(name, func(t *testing.T) {
			sender := messaging.ExecutorSMSSender{Executor: &scriptedExecutor{sms: &integrationv1.SendSMSResponse{
				Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: c.diagnostic, RetryAfter: c.asked},
			}}}
			_, err := sender.Send(t.Context(), messaging.SMSMessage{To: "+15551234567", Body: "message"})
			require.ErrorIs(t, err, c.cause)
			wait := waitOf(err)
			assert.Equal(t, c.want, wait)
		})
	}
}

// What stops a message before the Bot API is read as on any other Channel; the Bot API's own refusal
// keeps its code.
func TestATelegramMessageTheBotAPINeverAnsweredIsRefusedAsOnAnyChannel(t *testing.T) {
	refuse := func(code int32, diagnostic integrationv1.Diagnostic) error {
		bot := messaging.ExecutorTelegramBot{Executor: &scriptedExecutor{telegram: &integrationv1.SendTelegramResponse{
			Result: &integrationv1.SendResult{Outcome: integrationv1.SendOutcome_SEND_OUTCOME_REFUSED, Diagnostic: diagnostic, ErrorCode: code},
		}}}
		_, err := bot.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: "42", Text: "message"})
		return err
	}
	for diagnostic, want := range map[integrationv1.Diagnostic]error{
		integrationv1.Diagnostic_DIAGNOSTIC_NOT_CONNECTED:        messaging.ErrNotAnswering,
		integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_UNAVAILABLE: messaging.ErrNotAnswering,
		integrationv1.Diagnostic_DIAGNOSTIC_EXECUTOR_SATURATED:   messaging.ErrExecutorBusy,
		integrationv1.Diagnostic_DIAGNOSTIC_UNSUPPORTED_PROVIDER: messaging.ErrNoProvider,
	} {
		require.ErrorIs(t, refuse(0, diagnostic), want, diagnostic.String())
	}

	refused, ok := errors.AsType[*messaging.TelegramError](refuse(http.StatusForbidden, integrationv1.Diagnostic_DIAGNOSTIC_BOT_BLOCKED))
	require.True(t, ok)
	assert.True(t, refused.Blocked())
}

// Whose fault a refusal is comes from its failure kind: the adapter refuses a token or a chat id of a wrong form
// by itself, with no code of the Bot API.
func TestATelegramRefusalIsReadByWhomItConcerns(t *testing.T) {
	refuse := func(result *integrationv1.SendResult) error {
		result.Outcome = integrationv1.SendOutcome_SEND_OUTCOME_REFUSED
		bot := messaging.ExecutorTelegramBot{Executor: &scriptedExecutor{telegram: &integrationv1.SendTelegramResponse{Result: result}}}
		_, err := bot.SendMessage(t.Context(), messaging.TelegramMessage{ChatID: "42", Text: "message"})
		return err
	}
	for name, result := range map[string]*integrationv1.SendResult{
		"a revoked token":         {Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_UNAUTHORIZED, FailureKind: integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION, ErrorCode: http.StatusUnauthorized},
		"a token of a wrong form": {Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_INVALID_TOKEN, FailureKind: integrationv1.FailureKind_FAILURE_KIND_AUTHENTICATION},
	} {
		err := refuse(result)
		assert.True(t, messaging.AccountRefused(err), "%s: %v", name, err)
	}

	throttled := refuse(&integrationv1.SendResult{
		Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_THROTTLED, FailureKind: integrationv1.FailureKind_FAILURE_KIND_THROTTLED,
		ErrorCode: http.StatusTooManyRequests, RetryAfter: durationpb.New(2 * time.Minute),
	})
	require.ErrorIs(t, throttled, messaging.ErrBusy)
	wait := waitOf(throttled)
	assert.Equal(t, 2*time.Minute, wait)

	noChat := refuse(&integrationv1.SendResult{
		Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_INVALID_CHAT, FailureKind: integrationv1.FailureKind_FAILURE_KIND_DESTINATION,
	})
	refused, ok := errors.AsType[*messaging.TelegramError](noChat)
	require.True(t, ok)
	assert.Equal(t, messaging.TelegramError{
		Diagnostic: integrationv1.Diagnostic_DIAGNOSTIC_INVALID_CHAT, Kind: integrationv1.FailureKind_FAILURE_KIND_DESTINATION,
	}, *refused)
}

// A call that ended with an error is told apart by whether anything left: only a send that may have
// gone out is unknown.
func TestAnErrorOfTheCallSaysWhetherTheSendLeft(t *testing.T) {
	unreachable := errors.New("private executor address")
	for name, c := range map[string]struct {
		err        error
		cause      error
		handedOver bool
		want       time.Duration
	}{
		"calls are paused":       {err: &providerexecutor.PausedError{Wait: 4 * time.Minute}, cause: messaging.ErrNotAnswering, want: 4 * time.Minute},
		"no place":               {err: providerexecutor.ErrSaturated, cause: messaging.ErrExecutorBusy},
		"provider not offered":   {err: providerexecutor.ErrNotOffered, cause: messaging.ErrNoProvider},
		"the answer never comes": {err: unreachable, cause: messaging.ErrAmbiguous, handedOver: true},
	} {
		t.Run(name, func(t *testing.T) {
			sender := messaging.ExecutorSMSSender{Executor: &scriptedExecutor{smsErr: c.err}}

			_, err := sender.Send(t.Context(), messaging.SMSMessage{To: "+15551234567", Body: "message"})

			require.ErrorIs(t, err, c.cause)
			assert.Equal(t, c.handedOver, !errors.Is(err, messaging.ErrNotHandedOver))
			assert.NotContains(t, err.Error(), "private")
			wait := waitOf(err)
			assert.Equal(t, c.want, wait)
		})
	}
}

func TestTemplatesThatWereNotReadSayWhy(t *testing.T) {
	read := func(kind integrationv1.IssueKind) error {
		sender := messaging.ExecutorWhatsAppSender{Executor: &scriptedExecutor{templates: &integrationv1.ListWhatsAppTemplatesResponse{
			Issue: &integrationv1.Issue{Kind: kind, ErrorCode: 100},
		}}}
		_, err := sender.Templates(t.Context())
		return err
	}
	for kind, want := range map[integrationv1.IssueKind]error{
		integrationv1.IssueKind_ISSUE_KIND_THROTTLED:               messaging.ErrBusy,
		integrationv1.IssueKind_ISSUE_KIND_TEMPORARILY_UNAVAILABLE: messaging.ErrBusy,
		integrationv1.IssueKind_ISSUE_KIND_UNSUPPORTED:             messaging.ErrNoProvider,
	} {
		require.ErrorIs(t, read(kind), want, kind)
	}
	for kind, want := range map[integrationv1.IssueKind]messaging.WhatsAppRefusal{
		integrationv1.IssueKind_ISSUE_KIND_INVALID_CREDENTIALS: messaging.WhatsAppRefusedAccount,
		integrationv1.IssueKind_ISSUE_KIND_PERMISSION_DENIED:   messaging.WhatsAppRefusedAccount,
		integrationv1.IssueKind_ISSUE_KIND_SETUP_REQUIRED:      messaging.WhatsAppRefusedNumber,
		integrationv1.IssueKind_ISSUE_KIND_REQUEST_REFUSED:     messaging.WhatsAppRefusedNumber,
	} {
		refused, ok := errors.AsType[*messaging.WhatsAppError](read(kind))
		require.True(t, ok, kind)
		assert.Equal(t, messaging.WhatsAppError{Code: 100, Refusal: want}, *refused, kind)
	}
}

func quotaFixtureHTTP(t *testing.T, status int, code, body string) *httptest.Server {
	t.Helper()
	srv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Amzn-Errortype", code)
		w.WriteHeader(status)
		_, err := io.WriteString(w, body)
		assert.NoError(t, err)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestProbeOfAProviderWithoutAnAccountCheckSaysSo(t *testing.T) {
	provider := ses.New(nil)
	provider.Connection = nil
	registry := integrationexecutor.NewRegistry()
	require.NoError(t, registry.Register(provider))
	for mode, executor := range map[string]providerexec.Executor{"embedded": registry, "remote": integrationstest.Remote(t, registry)} {
		sender := messaging.ExecutorEmailSender{
			Executor: executor, Authorization: messaging.AccountAuthorization{Account: &integrationv1.Account{ProviderId: ses.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(nil)}},
		}
		require.ErrorIs(t, sender.Probe(t.Context()), messaging.ErrAccountProbeUnsupported, mode)
	}
}

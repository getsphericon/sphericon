package messaging_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/getsphericon/integrations/providers/ses"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
)

func TestExecutorSendsReportQuotaInBothModes(t *testing.T) {
	emailEndpoint := quotaFixtureHTTP(t, http.StatusTooManyRequests,
		"TooManyRequestsException", `{"message":"Daily message quota exceeded: private provider detail"}`)
	smsEndpoint := quotaFixtureHTTP(t, http.StatusPaymentRequired, "", `{"detail":"private provider detail"}`)
	registry := providerexec.NewRegistry()
	require.NoError(t, registry.Register(ses.New(emailEndpoint.Client())))
	require.NoError(t, registry.Register(vonage.New(smsEndpoint.Client(), smsEndpoint.URL)))

	for mode, executor := range map[string]providerexec.Executor{"embedded": registry, "remote": integrationstest.Remote(t, registry)} {
		t.Run(mode, func(t *testing.T) {
			email := messaging.ExecutorEmailSender{
				Executor: executor.(providerexec.EmailExecutor), Address: "sender@example.com",
				Authorization: messaging.AccountAuthorization{
					Provider: ses.ID, SettingsVersion: 1,
					Credentials: map[string]string{"region": "eu-west-1", "accessKeyId": "fixture", "secretAccessKey": "fixture-secret", "endpoint": emailEndpoint.URL},
				},
			}
			sms := messaging.ExecutorSMSSender{
				Executor: executor, Settings: map[string]string{"from": "+15017250604"},
				Authorization: messaging.AccountAuthorization{
					Provider: vonage.ID, SettingsVersion: 1,
					Credentials: map[string]string{"apiKey": "fixture", "apiSecret": "fixture-secret"},
				},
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

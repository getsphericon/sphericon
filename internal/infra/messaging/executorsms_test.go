package messaging_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	integrationexecutor "github.com/getsphericon/integrations/executor"
	v1 "github.com/getsphericon/integrations/gen/integration/v1"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/providerexecutor"
)

func TestProviderAccountRefusalsAreDefinite(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		want   error
	}{
		{name: "quota exhausted", status: http.StatusPaymentRequired, want: messaging.ErrQuotaExceeded},
		{name: "permission denied", status: http.StatusForbidden, want: messaging.ErrRefused},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.status)
			}))
			t.Cleanup(server.Close)
			registry := integrationexecutor.NewRegistry()
			require.NoError(t, registry.Register(vonage.New(server.Client(), server.URL)))
			router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now})
			require.NoError(t, err)
			sender := messaging.ExecutorSMSSender{
				Executor: router, Settings: map[string]string{"from": "Example"},
				Authorization: messaging.AccountAuthorization{Account: &v1.Account{ProviderId: vonage.ID, SettingsVersion: 1, Access: providerexec.ByCredentials(map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"})}},
			}
			_, err = sender.Send(t.Context(), messaging.SMSMessage{To: "+12025550123", Body: "Hello"})
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, messaging.ErrAmbiguous)
		})
	}
}

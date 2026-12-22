package smsroute_test

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	providerexec "github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/providers/vonage"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/messaging/smsroute"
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
			registry := providerexec.NewRegistry()
			require.NoError(t, registry.Register(vonage.New(server.Client(), server.URL)))
			router, err := providerexecutor.New(registry, nil, providerexecutor.Policy{Now: time.Now})
			require.NoError(t, err)
			built, err := smsroute.Descriptor().Build([]byte(`{"values":{"from":"Example"},"address":"Example"}`), messaging.Deps{
				ProviderExecutor: router,
				AccountAuthorization: messaging.AccountAuthorization{
					Provider: vonage.ID, SettingsVersion: 1,
					Credentials: map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"},
				},
			})
			require.NoError(t, err)
			sender, ok := built.(messaging.SMSSender)
			require.True(t, ok)
			_, err = sender.Send(t.Context(), messaging.SMSMessage{To: "+12025550123", Body: "Hello"})
			require.ErrorIs(t, err, tc.want)
			require.NotErrorIs(t, err, messaging.ErrAmbiguous)
		})
	}
}

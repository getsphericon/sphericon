package telemetry_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestWebhookMetricsOmitItsDestinationEvenInAConfiguredView(t *testing.T) {
	testhelper.IsolateOtel(t)
	configFile := filepath.Join(t.TempDir(), "otel.yaml")
	err := os.WriteFile(configFile, []byte(`file_format: "1.0"
meter_provider:
  views:
    - selector:
        instrument_name: http.client.request.duration
      stream:
        name: delivery_duration
`), 0o600)
	require.NoError(t, err)
	t.Setenv("OTEL_CONFIG_FILE", configFile)
	stop, err := setup(telemetry.BuildInfo{})(t.Context())
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, stop(context.WithoutCancel(t.Context()))) })

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusAccepted)
	}))
	t.Cleanup(srv.Close)
	allow, err := webhook.ParseAllowlist(srv.Listener.Addr().String())
	require.NoError(t, err)
	client := webhook.NewClientAllowing(2*time.Second, allow)
	err = webhook.Post(t.Context(), client, webhook.Call{URL: srv.URL, Body: []byte("{}")})
	require.NoError(t, err)

	status, body := scrape(t)
	assert.Equal(t, http.StatusOK, status)
	assert.Regexp(t, `delivery_duration_seconds_count\{[^}]*http_response_status_code="202"`, body)
	assert.NotContains(t, body, "server_address")
	assert.NotContains(t, body, "server_port")
}

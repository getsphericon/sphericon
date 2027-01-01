package app_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/infra/webhook"
)

// A Tracking domain of a dev stack is on loopback. The probe reaches it only when the allowlist names it and the
// server is a developer's own.
func TestTrackingProbeReachesLoopbackInADevelopmentBuildOnly(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) }))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	require.NoError(t, err)
	named, err := webhook.ParseAllowlist(u.Host)
	require.NoError(t, err)

	for name, tc := range map[string]struct {
		cfg     *config.Config
		reached bool
	}{
		"development, named":     {&config.Config{IsDev: true, OutboundAllow: named}, true},
		"development, not named": {&config.Config{IsDev: true}, false},
		"production, named":      {&config.Config{OutboundAllow: named}, false},
	} {
		t.Run(name, func(t *testing.T) {
			reached := reaches(t, app.TrackingProbeClient(tc.cfg), srv.URL)
			require.Equal(t, tc.reached, reached)
		})
	}
}

func reaches(t *testing.T, client webhook.Doer, target string) bool {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, target, http.NoBody)
	require.NoError(t, err)
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	require.NoError(t, res.Body.Close())
	return true
}

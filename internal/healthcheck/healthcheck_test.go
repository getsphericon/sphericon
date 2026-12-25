package healthcheck_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/healthcheck"
)

// serveHealthz starts a server on a loopback port answering /healthz with status and returns
// its address.
func serveHealthz(t *testing.T, status int) string {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) })
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv.Listener.Addr().String()
}

func TestProbePassesWhenHealthzAnswersOK(t *testing.T) {
	addr := serveHealthz(t, http.StatusOK)

	err := healthcheck.Probe(t.Context(), http.DefaultClient, addr)

	require.NoError(t, err)
}

func TestProbeFailsWhenHealthzAnswersAnotherStatus(t *testing.T) {
	addr := serveHealthz(t, http.StatusServiceUnavailable)

	err := healthcheck.Probe(t.Context(), http.DefaultClient, addr)

	require.ErrorContains(t, err, "503")
}

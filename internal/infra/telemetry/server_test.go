package telemetry_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/infra/telemetry"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestMetricsServerServesExpositionOnItsOwnListener(t *testing.T) {
	testhelper.InstallOtel(t, setup(buildinfo.Info{}))

	base := serveMetrics(t)
	code, body := testhelper.HTTPGet(t, applink.At(paths.Metrics).On(origin.Origin(base)))
	assert.Equal(t, http.StatusOK, code)
	assert.Contains(t, body, "go_goroutine_count")

	// Tenant-label policy: see TestMetricsExpositionCarriesNoTenantLabels.
	code, _ = testhelper.HTTPGet(t, applink.At(paths.Healthz).On(origin.Origin(base)))
	assert.Equal(t, http.StatusNotFound, code, "only /metrics is served")
}

func serveMetrics(t *testing.T) string {
	t.Helper()
	srv := telemetry.NewMetricsServer("127.0.0.1:0")
	require.NoError(t, srv.Listen(t.Context()))
	go func() { cleanup.Served("metrics listener", srv.Serve()) }()
	t.Cleanup(func() {
		cleanup.Report("shut down metrics listener", srv.Shutdown(context.WithoutCancel(t.Context())))
	})
	return "http://" + srv.Addr()
}

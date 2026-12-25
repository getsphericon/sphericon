package wiring_test

import (
	"context"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/licensekey"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A command reaches the Edition's module in the command app: unlicensed, it refuses as itself.
func TestACommandAppReachesTheServiceCredentials(t *testing.T) {
	t.Setenv("SPHERICON_DATABASE_URL", "postgres://sphericon@127.0.0.1:1/unreachable?connect_timeout=1")
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_LICENSE_KEY", "")
	a, err := app.NewCommandApp(config.EnvTest, app.WithEdition(wiring.Edition))
	require.NoError(t, err)
	t.Cleanup(func() { app.ReportShutdown(a.Shutdown(context.WithoutCancel(t.Context()))) })

	credentials, err := wiring.ServiceCredentials(a)
	require.NoError(t, err)
	_, err = credentials.ServiceCredentials(t.Context(), "")

	assert.ErrorIs(t, err, servicecredentials.ErrNotLicensed)
}

// The program a binary of the Edition runs: the server with every part of the Edition starts, serves
// the Edition's section of the Staff console and stops.
func TestTheServerStartsWithTheEditionAndStops(t *testing.T) {
	t.Setenv("SPHERICON_DATABASE_URL", testhelper.RealDBURL(t))
	t.Setenv("SPHERICON_METRICS_ADDR", "")
	t.Setenv("SPHERICON_MODE", "selfhosted")
	t.Setenv("SPHERICON_APP_URL", "http://localhost:3000") // This listener serves plain HTTP without Caddy.
	t.Setenv("SPHERICON_STAFF_JWT_SECRET", "staff-secret-for-the-edition-boot-test-000000")
	t.Setenv("SPHERICON_LICENSE_KEY", keyWith(t, licensekey.FeatureAudit, licensekey.FeatureStaff))
	ln, err := (&net.ListenConfig{}).Listen(t.Context(), "tcp", "127.0.0.1:0")
	require.NoError(t, err)
	a, err := app.New(config.EnvTest, app.WithListener(ln), app.WithEdition(wiring.Edition))
	require.NoError(t, err)
	require.NoError(t, a.Start(context.WithoutCancel(t.Context())))
	base := "http://" + ln.Addr().String()

	require.Eventually(t, func() bool {
		code, _, err := testhelper.TryHTTPGet(t.Context(), base+"/healthz")
		return err == nil && code == http.StatusOK
	}, 5*time.Second, 20*time.Millisecond, "the server answers once Start returned")
	section, _, err := testhelper.TryHTTPGet(t.Context(), base+"/ui-staff/workspaces")
	require.NoError(t, err)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), app.StopTimeout)
	defer cancel()
	closed := a.Close(ctx)

	assert.Equal(t, http.StatusUnauthorized, section, "the Edition's section is mounted, behind the staff session")
	assert.NoError(t, closed)
}

package wiring_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/domain/identity/servicecredentials"
	"github.com/getsphericon/sphericon/ee/wiring"
	"github.com/getsphericon/sphericon/internal/app"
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

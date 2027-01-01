package app_test

import (
	"testing"

	"github.com/samber/do/v2"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
)

// saas configures a saas Instance with everything its Mode requires but an Edition that grants the
// `staff` feature.
func saas(t *testing.T) {
	t.Helper()
	noDatabase(t)
	saasMode(t)
}

// saasMode is saas for an app that starts: it leaves the database to lifecycleApp.
func saasMode(t *testing.T) {
	t.Helper()
	t.Setenv("SPHERICON_MODE", "saas")
	t.Setenv("SPHERICON_STAFF_JWT_SECRET", "staff-secret-for-the-saas-mode-test-0000000000")
	t.Setenv("SPHERICON_INTERNAL_ADDR", unboundAddr)
	t.Setenv("SPHERICON_TRACKING_CNAME_TARGET", "edge.example.test")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_PROVIDER", "smtp")
	t.Setenv("SPHERICON_SYSTEM_EMAIL_CREDENTIALS", `{"host":"127.0.0.1","port":"1025"}`)
}

// staffEdition is an Edition that grants the `staff` feature and adds nothing.
func staffEdition(i do.Injector) {
	do.OverrideValue(i, app.EditionGrant{Licensed: true, Features: []instancestates.LicenseFeature{instancestates.LicenseStaff}})
}

func TestNewStartsASaaSInstanceWhoseEditionGrantsStaff(t *testing.T) {
	saas(t)

	a, err := app.New("test", app.WithEdition(staffEdition))

	require.NoError(t, err)
	app.ReportShutdown(a.Shutdown(t.Context()))
}

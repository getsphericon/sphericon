package instancestates_test

import (
	"encoding/json"
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/integration"
	telemetryapi "github.com/getsphericon/sphericon/gen/telemetry"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/providers"
	"github.com/getsphericon/sphericon/internal/telemetryschema"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

var testHost = instancestates.TelemetryHost{
	AppVersion:  "1.4.2",
	Edition:     telemetryapi.TelemetryEditionCore,
	DeployShape: telemetryapi.TelemetryDeployShapeContainer,
	OS:          "linux",
	Arch:        "arm64",
	Locale:      telemetryapi.TelemetryLocaleEn,
}

func buildReport(t *testing.T, env *testhelper.TestEnv, now time.Time) telemetryapi.TelemetryReport {
	t.Helper()
	mod := instancestates.New(env.Unscoped, instancestates.Environment{}, func() time.Time { return now }, nil, nil, nil, nil, testHost, nil, slog.Default())
	report, err := mod.TelemetryReport(t.Context())
	require.NoError(t, err)
	return report
}

func TestReportFromFixturesIsValidAndBucketed(t *testing.T) {
	env := testhelper.Setup(t)

	report := buildReport(t, env, time.Now())

	body, err := json.Marshal(report)
	require.NoError(t, err)
	require.NoError(t, telemetryschema.Validate(body))
	assert.Equal(t, "1.4.2", report.AppVersion)
	assert.Equal(t, telemetryapi.TelemetryDeployShapeContainer, report.DeployShape)
	assert.Equal(t, telemetryapi.TelemetryLocaleEn, report.Locale)
	assert.True(t, report.UsedBroadcasts30d)
	assert.True(t, report.AutomationsActive)
	assert.True(t, report.UsedTracker30d)
	assert.True(t, report.UsedExternalApi30d)
	assert.True(t, report.WebhooksConfigured)
	assert.ElementsMatch(t, []telemetryapi.TelemetryIntegrationKind{
		telemetryapi.TelemetryIntegrationKindSMTP, telemetryapi.TelemetryIntegrationKindSes,
	}, report.IntegrationKinds)
	assert.GreaterOrEqual(t, int(report.PostgresMajor), 12)
}

// A count is reported as the order of magnitude it falls in, never as itself: each boundary reads on
// the side it belongs to.
func TestACountIsReportedAsItsOrderOfMagnitude(t *testing.T) {
	for count, want := range map[int]telemetryapi.OrderOfMagnitude{
		0:         telemetryapi.OrderOfMagnitude0,
		1:         telemetryapi.OrderOfMagnitude19,
		9:         telemetryapi.OrderOfMagnitude19,
		10:        telemetryapi.OrderOfMagnitude1099,
		99:        telemetryapi.OrderOfMagnitude1099,
		100:       telemetryapi.OrderOfMagnitude100999,
		999:       telemetryapi.OrderOfMagnitude100999,
		1_000:     telemetryapi.OrderOfMagnitude10009999,
		9_999:     telemetryapi.OrderOfMagnitude10009999,
		10_000:    telemetryapi.OrderOfMagnitude1000099999,
		99_999:    telemetryapi.OrderOfMagnitude1000099999,
		100_000:   telemetryapi.OrderOfMagnitude100000999999,
		999_999:   telemetryapi.OrderOfMagnitude100000999999,
		1_000_000: telemetryapi.OrderOfMagnitude1000000,
	} {
		assert.Equal(t, want, instancestates.Bucket(count), "%d", count)
	}
}

func TestReportNamesNeitherAWorkspaceNorAPerson(t *testing.T) {
	env := testhelper.Setup(t)

	body, err := json.Marshal(buildReport(t, env, time.Now()))
	require.NoError(t, err)

	for _, secret := range []string{fixtures.OwnerJohnEmail, "http", "@"} {
		assert.NotContains(t, string(body), secret)
	}
}

func TestReportActivityFlagsFallAwayWhenNothingHappenedInThirtyDays(t *testing.T) {
	env := testhelper.Setup(t)

	report := buildReport(t, env, time.Now().AddDate(1, 0, 0))

	assert.Equal(t, telemetryapi.OrderOfMagnitude0, report.EmailsSent30d)
	assert.False(t, report.UsedBroadcasts30d)
	assert.False(t, report.UsedTracker30d)
	assert.False(t, report.UsedExternalApi30d)
}

func TestReportAgeCountsWholeDaysSinceTheInstanceFirstStarted(t *testing.T) {
	env := testhelper.Setup(t)
	row, err := instancestates.New(env.Unscoped, instancestates.Environment{}, time.Now, nil, nil, nil, nil, testHost, nil, slog.Default()).Ensure(t.Context())
	require.NoError(t, err)

	report := buildReport(t, env, row.CreatedAt.Add(42*24*time.Hour+3*time.Hour))

	assert.Equal(t, int32(42), report.InstanceAgeDays)
	assert.Equal(t, row.InstanceID, report.InstanceId)
}

func TestReportEditionAndDeployShapeAreWhatTheCallerSays(t *testing.T) {
	env := testhelper.Setup(t)
	host := testHost
	host.Edition = telemetryapi.TelemetryEditionEe
	host.DeployShape = telemetryapi.TelemetryDeployShapeKubernetes

	report, err := instancestates.New(env.Unscoped, instancestates.Environment{}, time.Now, nil, nil, nil, nil, host, nil, slog.Default()).TelemetryReport(t.Context())
	require.NoError(t, err)

	assert.Equal(t, telemetryapi.TelemetryEditionEe, report.Edition)
	assert.Equal(t, telemetryapi.TelemetryDeployShapeKubernetes, report.DeployShape)
}

// The providers in use are those of kept Integrations (ADR 0099): once every SES Integration of
// the Instance is deleted, SES is no longer listed.
func TestReportProvidersComeFromKeptIntegrationsOnly(t *testing.T) {
	env := testhelper.Setup(t)
	ses, err := env.Unscoped.Integration.Query().
		Where(integration.ProviderEQ(providers.SES), integration.DiscardedAtIsNil()).
		All(t.Context())
	require.NoError(t, err)
	require.NotEmpty(t, ses)
	for _, i := range ses {
		require.NoError(t, env.DB.Scoped(i.WorkspaceID).Integration().Discard(t.Context(), i.ID, time.Now()))
	}

	report := buildReport(t, env, time.Now())

	assert.Equal(t, []telemetryapi.TelemetryIntegrationKind{telemetryapi.TelemetryIntegrationKindSMTP}, report.IntegrationKinds)
}

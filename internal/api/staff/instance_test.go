package staff_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/app"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/buildinfo"
	"github.com/getsphericon/sphericon/internal/kernel/docslinks"
	"github.com/getsphericon/sphericon/internal/telemetryschema"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Instance's own settings are a core section of the Staff console (ADR 0063): a signed-in Staff
// member reads and switches the Telemetry report, acknowledges its notice and previews it
// (ADR 0032). Every test here runs on a self-hosted Instance without a License key unless it
// says otherwise.

// instanceState is the Instance's own row.
func (h *harness) instanceState(t *testing.T) *ent.InstanceState {
	t.Helper()
	row, err := h.env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	return row
}

func TestTheTelemetryReportIsOnAndItsNoticeUnacknowledgedAtFirst(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	state, err := staff.StaffInstanceGetState(t.Context())

	require.NoError(t, err)
	assert.True(t, state.Telemetry.Enabled)
	assert.False(t, state.Telemetry.Locked)
	assert.False(t, state.Telemetry.LockedBy.Set)
	assert.False(t, state.NoticeAcknowledged)
	assert.Equal(t, docslinks.TelemetrySchema, state.TelemetrySchemaURL)
	row := h.instanceState(t)
	assert.NotEmpty(t, row.InstanceID)
	assert.True(t, row.TelemetryEnabled)
}

// The write grant is enough: the member who switches it may not read the Instance.
func TestAStaffMemberSwitchesTheTelemetryReport(t *testing.T) {
	tests := map[string]struct {
		opts    []testhelper.Option
		enabled bool
	}{
		"off": {enabled: false},
		"on":  {opts: []testhelper.Option{testhelper.WithTelemetryStoredOff()}, enabled: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t, tc.opts...)
			staff := h.actor(t, fixtures.StaffSettingsWriterEmail)
			form := &staffapi.StaffInstanceTelemetryInput{Enabled: tc.enabled}

			err := staff.StaffInstanceSetTelemetry(t.Context(), form)

			require.NoError(t, err)
			state := h.instanceState(t)
			assert.Equal(t, tc.enabled, state.TelemetryEnabled)
		})
	}
}

// The setting has its own GET, the read the Staff console's switch takes.
func TestTheTelemetrySettingHasItsOwnRead(t *testing.T) {
	h := newHarness(t, testhelper.WithTelemetryStoredOff())
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	own, err := staff.StaffInstanceGetTelemetry(t.Context())

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInstanceTelemetry{Enabled: false}, *own)
}

func TestAcknowledgingTheNoticeStoresTheTime(t *testing.T) {
	h := newHarness(t)
	h.clock.Set(h.clock.Now().Truncate(time.Second))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	err := staff.StaffInstanceAcknowledgeNotice(t.Context())

	require.NoError(t, err)
	at := h.instanceState(t).NoticeAcknowledgedAt
	require.NotNil(t, at)
	assert.True(t, at.Equal(h.clock.Now()))
}

func TestAcknowledgingTheNoticeKeepsTheFirstTime(t *testing.T) {
	first := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	h := newHarness(t, testhelper.WithNoticeAcknowledged(first))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	err := staff.StaffInstanceAcknowledgeNotice(t.Context())

	require.NoError(t, err)
	at := h.instanceState(t).NoticeAcknowledgedAt
	require.NotNil(t, at)
	assert.True(t, at.Equal(first))
}

func TestTheStateShowsAnAcknowledgedNotice(t *testing.T) {
	h := newHarness(t, testhelper.WithNoticeAcknowledged(time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	state, err := staff.StaffInstanceGetState(t.Context())

	require.NoError(t, err)
	assert.True(t, state.NoticeAcknowledged)
}

// A locked report shows as off and says what locks it: the saas Mode as the environment, or
// SPHERICON_DO_NOT_TRACK. Which one wins is instancestates.Effective's own test.
func TestALockedSettingIsShownLocked(t *testing.T) {
	instances := map[string]struct {
		build    func(t *testing.T) *harness
		lockedBy staffapi.StaffInstanceTelemetryLock
	}{
		"the saas Mode": {func(t *testing.T) *harness {
			t.Helper()
			return newLicensedHarness(t, testhelper.WithMode(config.ModeSaaS))
		}, staffapi.StaffInstanceTelemetryLockEnvironment},
		"do not track": {func(t *testing.T) *harness {
			t.Helper()
			return newHarness(t, testhelper.WithConfig(func(c *config.Config) { c.DoNotTrack = true }))
		}, staffapi.StaffInstanceTelemetryLockDoNotTrack},
	}
	for name, tc := range instances {
		t.Run(name, func(t *testing.T) {
			h := tc.build(t)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			state, err := staff.StaffInstanceGetState(t.Context())

			require.NoError(t, err)
			assert.False(t, state.Telemetry.Enabled)
			assert.True(t, state.Telemetry.Locked)
			assert.Equal(t, staffapi.NewOptStaffInstanceTelemetryLock(tc.lockedBy), state.Telemetry.LockedBy)
		})
	}
}

func TestALockedSettingIsRefused(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSaaS))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := &staffapi.StaffInstanceTelemetryInput{Enabled: true}

	err := staff.StaffInstanceSetTelemetry(t.Context(), form)

	conflict := requireProblem(t, err, http.StatusConflict)
	assert.Equal(t, "the environment decides the telemetry report; change it there", conflict.Detail.Value)
	state := h.instanceState(t)
	assert.True(t, state.TelemetryEnabled, "the stored choice is untouched")
}

func TestThePreviewIsTheValidReportAndWorksWithSendingOff(t *testing.T) {
	h := newHarness(t, testhelper.WithConfig(func(c *config.Config) { c.DoNotTrack = true }))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	preview, err := staff.StaffInstancePreviewTelemetryReport(t.Context())

	require.NoError(t, err)
	body, err := json.Marshal(preview)
	require.NoError(t, err)
	require.NoError(t, telemetryschema.Validate(body))
	state := h.instanceState(t)
	instanceID := testhelper.JSONValue[string](t, preview["instanceId"])
	assert.Equal(t, state.InstanceID, instanceID)
}

// The email figures are the exact counts of the 30 days before the Instance clock: on a clock in
// Meter's month 21 (fixtures/outbound_messages.yml), the two emails a provider accepted and the
// one that ended Unconfirmed.
func TestTheEmailFiguresAreExactAndKeepUnconfirmedApartFromAccepted(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	fixturesNow := h.env.FixturesNow()
	h.clock.Set(time.Date(fixturesNow.Year(), fixturesNow.Month()-21, 5, 11, 0, 0, 0, time.UTC))

	got, err := staff.StaffInstanceGetEmailFigures(t.Context())

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInstanceEmailFigures{Accepted: 2, Unconfirmed: 1}, *got)
}

func TestTheConsoleShowsANewerRelease(t *testing.T) {
	// The Staff console shows a stored release only on an Instance that checks releases.
	h := newHarness(t, testhelper.WithRunningVersion("0.1.0"), testhelper.WithStoredRelease("0.2.0"), testhelper.WithConfig(func(c *config.Config) {
		c.ReleaseCheck = true
		c.IsDev = false // the Release check never runs in a development or test environment
	}))

	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	state, err := staff.StaffInstanceGetState(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "0.2.0", state.LatestRelease.Value)
}

// The Staff console names the build in every Mode, as `sphericon version` does (ADR 0034).
func TestTheConsoleNamesTheRunningBuildInEveryMode(t *testing.T) {
	builtAt := time.Date(2026, 10, 18, 10, 0, 0, 0, time.UTC)
	for _, mode := range []config.Mode{config.ModeSelfHosted, config.ModeSaaS} {
		t.Run(string(mode), func(t *testing.T) {
			h := newLicensedHarness(t, testhelper.WithMode(mode),
				testhelper.WithRunningBuild(buildinfo.Info{Version: "0.4.2", Commit: "abc1234", Date: "2026-10-18T10:00:00Z"}))

			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			state, err := staff.StaffInstanceGetState(t.Context())

			require.NoError(t, err)
			build := state.Build

			assert.Equal(t, "0.4.2", build.Version)
			assert.Equal(t, "abc1234", build.Commit.Value)
			assert.True(t, builtAt.Equal(time.Time(build.BuiltAt.Value)))
			assert.Equal(t, "sphericon 0.4.2 (commit abc1234, built 2026-10-18T10:00:00Z)", build.Line)
		})
	}
}

// A build that knows neither its commit nor its date (go run outside a checkout) says so by leaving
// them out.
func TestTheConsoleLeavesOutWhatTheBuildDoesNotKnow(t *testing.T) {
	h := newHarness(t, testhelper.WithRunningBuild(buildinfo.Info{Version: "dev", Commit: "unknown", Date: "unknown"}))

	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	state, err := staff.StaffInstanceGetState(t.Context())

	require.NoError(t, err)
	build := state.Build

	assert.Equal(t, "dev", build.Version)
	assert.False(t, build.Commit.Set)
	assert.False(t, build.BuiltAt.Set)
}

// licensed is a harness on a self-hosted Instance licensed for the Staff console.
func licensed(t *testing.T) *harness {
	t.Helper()
	return newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted))
}

// lapsed is a harness on a self-hosted Instance whose License key expired at expired.
func lapsed(t *testing.T, expired time.Time) *harness {
	t.Helper()
	return newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithGrant(app.EditionGrant{LapsedAt: expired}))
}

// License expiry is shown in the Staff console only (ADR 0035): no Workspace sees it.
func TestTheConsoleShowsWhenTheLicenseKeyExpired(t *testing.T) {
	expiredOn := time.Now().Add(-24 * time.Hour).Truncate(time.Second)
	h := lapsed(t, expiredOn)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	license, err := staff.StaffInstanceGetLicense(t.Context())

	require.NoError(t, err)
	require.True(t, license.ExpiredAt.Set)
	assert.True(t, time.Time(license.ExpiredAt.Value).Equal(expiredOn))
}

func TestAValidLicenseKeyShowsNoLapse(t *testing.T) {
	h := licensed(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	license, err := staff.StaffInstanceGetLicense(t.Context())

	require.NoError(t, err)
	assert.False(t, license.ExpiredAt.Set)
}

// Which Enterprise sections the Staff console offers depends on the License, so every signed-in Staff
// member reads it, whatever they may read of the Instance (ADR 0226).
func TestAStaffMemberWithOnlyTheWorkspacesReadGrantReadsTheLicenseFeaturesInEffect(t *testing.T) {
	h := licensed(t)
	staff := h.actor(t, fixtures.StaffWorkspacesReaderEmail)

	license, err := staff.StaffInstanceGetLicense(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []staffapi.StaffLicenseFeature{staffapi.StaffLicenseFeatureStaff}, license.Features)
}

func TestAStaffMemberWithOnlyTheWorkspacesReadGrantDoesNotReadTheInstance(t *testing.T) {
	h := licensed(t)
	staff := h.actor(t, fixtures.StaffWorkspacesReaderEmail)

	_, err := staff.StaffInstanceGetState(t.Context())

	requireProblem(t, err, http.StatusForbidden)
}

func TestALapsedLicenseKeyListsNoLicenseFeatures(t *testing.T) {
	h := lapsed(t, time.Now().Add(-24*time.Hour))
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	license, err := staff.StaffInstanceGetLicense(t.Context())

	require.NoError(t, err)
	assert.Empty(t, license.Features)
}

func TestTheLicenseNeedsASignedInStaffMember(t *testing.T) {
	h := newHarness(t)
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffInstanceGetLicense(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestTheInstanceSectionNeedsASignedInStaffMember(t *testing.T) {
	calls := map[string]func(t *testing.T, c *staffapi.Client) error{
		"the state": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return testhelper.ErrOf(c.StaffInstanceGetState(t.Context()))
		},
		"the notice": func(t *testing.T, c *staffapi.Client) error {
			t.Helper()
			return c.StaffInstanceAcknowledgeNotice(t.Context())
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			anonymous := h.env.StaffAnonymous(t)

			err := call(t, anonymous)

			requireProblem(t, err, http.StatusUnauthorized)
			state := h.instanceState(t)
			assert.Nil(t, state.NoticeAcknowledgedAt)
		})
	}
}

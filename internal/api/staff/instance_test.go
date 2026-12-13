package staff_test

import (
	"crypto/ed25519"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/licensekey"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/telemetryschema"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Instance's own settings are a core section of the console (ADR 0063): a signed-in Staff
// member reads and switches the Telemetry report, acknowledges its notice and previews it
// (ADR 0032). Every test here runs on a self-hosted Instance without a License key unless it
// says otherwise.

func instanceState(t *testing.T, c *staffapi.Client) *staffapi.StaffInstanceState {
	t.Helper()
	state, err := c.StaffInstanceGetState(t.Context())
	require.NoError(t, err)
	return state
}

func license(t *testing.T, c *staffapi.Client) *staffapi.StaffLicense {
	t.Helper()
	license, err := c.StaffInstanceGetLicense(t.Context())
	require.NoError(t, err)
	return license
}

func setTelemetry(t *testing.T, c *staffapi.Client, enabled bool) error {
	t.Helper()
	return c.StaffInstanceSetTelemetry(t.Context(), &staffapi.StaffInstanceTelemetryInput{Enabled: enabled})
}

func TestTheTelemetryReportIsOnAndItsNoticeUnacknowledgedAtFirst(t *testing.T) {
	h := newHarness(t)

	state := instanceState(t, h.console(t))

	assert.True(t, state.Telemetry.Enabled)
	assert.False(t, state.Telemetry.Locked)
	assert.False(t, state.Telemetry.LockedBy.Set)
	assert.False(t, state.NoticeAcknowledged)
	assert.NotEmpty(t, state.TelemetrySchemaUrl)
	row, err := h.env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.NotEmpty(t, row.InstanceID)
	assert.True(t, row.TelemetryEnabled)
}

func TestAStaffMemberSwitchesTheTelemetryReportOffAndOn(t *testing.T) {
	h := newHarness(t)
	c := h.console(t)

	err := setTelemetry(t, c, false)
	require.NoError(t, err)
	row, err := h.env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.False(t, row.TelemetryEnabled)
	switchedOff := instanceState(t, c)
	assert.False(t, switchedOff.Telemetry.Enabled)

	err = setTelemetry(t, c, true)
	require.NoError(t, err)
	switchedOn := instanceState(t, c)
	assert.True(t, switchedOn.Telemetry.Enabled)
}

func TestAcknowledgingTheNoticeKeepsTheFirstTime(t *testing.T) {
	h := newHarness(t)
	first := h.clock.Now()

	c := h.console(t)
	err := c.StaffInstanceAcknowledgeNotice(t.Context())
	require.NoError(t, err)
	state := instanceState(t, c)
	assert.True(t, state.NoticeAcknowledged)

	// Two days on, past the first session: a Staff member signs in again and acknowledges again.
	h.clock.Advance(48 * time.Hour)
	err = h.console(t).StaffInstanceAcknowledgeNotice(t.Context())
	require.NoError(t, err)
	row, err := h.env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	require.NotNil(t, row.NoticeAcknowledgedAt)
	assert.WithinDuration(t, first, *row.NoticeAcknowledgedAt, time.Millisecond)
}

func TestTheTelemetrySettingFollowsTheEnvironment(t *testing.T) {
	yes, no := true, false
	// The fixture Instance row stores the setting on.
	storedOn := func(*testing.T, *harness, *staffapi.Client) {}
	// Where the environment leaves the setting free, a stored off is saved through the console.
	storedOffByConsole := func(t *testing.T, _ *harness, c *staffapi.Client) {
		t.Helper()
		err := setTelemetry(t, c, false)
		require.NoError(t, err)
	}
	// Under a lock the console refuses a save, so a value stored before the lock is written beneath it.
	storedOffUnderLock := func(t *testing.T, h *harness, _ *staffapi.Client) {
		t.Helper()
		row, err := h.env.DB.InstanceState.Query().Only(t.Context())
		require.NoError(t, err)
		// test writes: the console refuses a save while the environment locks the setting, so a value stored before the lock is written under it to test the lock over that value
		err = h.env.DB.InstanceState.UpdateOneID(row.ID).SetTelemetryEnabled(false).Exec(t.Context())
		require.NoError(t, err)
	}
	tests := []struct {
		name       string
		telemetry  *bool
		doNotTrack bool
		stored     func(*testing.T, *harness, *staffapi.Client) // how the setting is stored before the check
		enabled    bool
		locked     bool
		lockedBy   staffapi.StaffInstanceTelemetryLock
	}{
		{name: "unset is on", stored: storedOn, enabled: true},
		{name: "stored off", stored: storedOffByConsole, enabled: false},
		{name: "stored on", stored: storedOn, enabled: true},
		{name: "true is on and locked over a stored off", telemetry: &yes, stored: storedOffUnderLock, enabled: true, locked: true, lockedBy: staffapi.StaffInstanceTelemetryLockEnvironment},
		{name: "false is off and locked over a stored on", telemetry: &no, stored: storedOn, locked: true, lockedBy: staffapi.StaffInstanceTelemetryLockEnvironment},
		{name: "do not track is off and locked", stored: storedOn, doNotTrack: true, locked: true, lockedBy: staffapi.StaffInstanceTelemetryLockDoNotTrack},
		{name: "do not track never switches on, even over true", telemetry: &yes, doNotTrack: true, stored: storedOn, locked: true, lockedBy: staffapi.StaffInstanceTelemetryLockDoNotTrack},
		{name: "false wins over do not track", stored: storedOn, telemetry: &no, doNotTrack: true, locked: true, lockedBy: staffapi.StaffInstanceTelemetryLockEnvironment},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h := newHarness(t, testhelper.WithConfig(func(c *config.Config) {
				c.Telemetry = tc.telemetry
				c.DoNotTrack = tc.doNotTrack
			}))
			c := h.console(t)
			tc.stored(t, h, c)

			state := instanceState(t, c)

			assert.Equal(t, tc.enabled, state.Telemetry.Enabled)
			assert.Equal(t, tc.locked, state.Telemetry.Locked)
			assert.Equal(t, tc.locked, state.Telemetry.LockedBy.Set)
			assert.Equal(t, tc.lockedBy, state.Telemetry.LockedBy.Value)
		})
	}
}

// The saas Mode keeps the report off: the switch shows as locked and a change answers 409.
func TestALockedSettingIsRefusedAndShownLocked(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSaaS))
	c := h.console(t)

	err := setTelemetry(t, c, true)

	conflict := testhelper.StaffRefusal(t, err, http.StatusConflict, "expected a conflict")
	assert.NotEmpty(t, conflict.Detail.Value)
	state := instanceState(t, c)
	assert.False(t, state.Telemetry.Enabled)
	assert.True(t, state.Telemetry.Locked)
	assert.Equal(t, staffapi.StaffInstanceTelemetryLockEnvironment, state.Telemetry.LockedBy.Value)
	row, err := h.env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.True(t, row.TelemetryEnabled, "the stored choice is untouched")
}

func TestThePreviewIsTheValidReportAndWorksWithSendingOff(t *testing.T) {
	h := newHarness(t, testhelper.WithConfig(func(c *config.Config) { c.DoNotTrack = true }))
	c := h.console(t)
	state := instanceState(t, c)
	require.False(t, state.Telemetry.Enabled)

	preview, err := c.StaffInstancePreviewTelemetryReport(t.Context())

	require.NoError(t, err)
	body, err := json.Marshal(preview)
	require.NoError(t, err)
	require.NoError(t, telemetryschema.Validate(body))
	row, err := h.env.DB.InstanceState.Get(t.Context(), 1)
	require.NoError(t, err)
	assert.JSONEq(t, `"`+row.InstanceID+`"`, string(preview["instanceId"]))
}

// releases is a GitHub Releases source whose latest release is tag.
func releases(t *testing.T, tag string) string {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		assert.NoError(t, json.NewEncoder(w).Encode(map[string]any{"tag_name": tag, "assets": []any{}}))
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestTheConsoleShowsANewerRelease(t *testing.T) {
	url := releases(t, "v0.2.0")
	h := newHarness(t, testhelper.WithRunningVersion("0.1.0"), testhelper.WithConfig(func(c *config.Config) {
		c.GitHubAPIURL = url
		c.ReleaseCheck = true
		c.IsDev = false // the Release check never runs in a development or test environment
	}))
	// test writes: the Release check stores the newer release the console shows: the Instance's one row is every test's, so no fixture can hold a newer release
	require.NoError(t, testhelper.Module[*instancestates.Module](h.env).CheckRelease(t.Context()))

	state := instanceState(t, h.console(t))

	assert.Equal(t, "0.2.0", state.LatestRelease.Value)
}

// licensed is a harness on a self-hosted Instance whose License key expires at expires.
func licensed(t *testing.T, expires time.Time) *harness {
	t.Helper()
	pub, priv, err := ed25519.GenerateKey(nil)
	require.NoError(t, err)
	key, err := licensekey.Issue(priv, &expires, licensekey.FeatureStaff)
	require.NoError(t, err)
	return newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithLicenseKey(pub, key))
}

// License expiry is shown in the console only (ADR 0035): no Workspace sees it.
func TestTheConsoleShowsWhenTheLicenseKeyExpired(t *testing.T) {
	expiredOn := time.Now().Add(-24 * time.Hour).Truncate(time.Second)
	h := licensed(t, expiredOn)

	lic := license(t, h.console(t))

	require.True(t, lic.ExpiredAt.Set)
	assert.True(t, time.Time(lic.ExpiredAt.Value).Equal(expiredOn))
}

func TestAValidLicenseKeyShowsNoLapse(t *testing.T) {
	h := licensed(t, time.Now().Add(24*time.Hour))

	lic := license(t, h.console(t))

	assert.False(t, lic.ExpiredAt.Set)
}

// Which Enterprise sections the console offers depends on the License, so every signed-in Staff
// member reads it, whatever they may read of the Instance (ADR 0226).
func TestAStaffMemberWithOnlyTheWorkspacesReadGrantReadsTheLicenseFeaturesInEffect(t *testing.T) {
	h := licensed(t, time.Now().Add(24*time.Hour))
	session := h.session(t, fixtures.StaffWorkspacesReaderEmail, fixtures.StaffWorkspacesReaderPassword, fixtures.StaffWorkspacesReaderTotpSecret)
	c := h.env.StaffWithToken(t, session.Value)

	requireProblem(t, testhelper.ErrOf(c.StaffInstanceGetState(t.Context())), http.StatusForbidden)
	lic := license(t, c)
	assert.Equal(t, []staffapi.StaffLicenseFeature{staffapi.StaffLicenseFeatureStaff}, lic.Features)
}

func TestALapsedLicenseKeyListsNoLicenseFeatures(t *testing.T) {
	h := licensed(t, time.Now().Add(-24*time.Hour))

	lic := license(t, h.console(t))

	assert.Empty(t, lic.Features)
}

func TestTheLicenseNeedsASignedInStaffMember(t *testing.T) {
	h := newHarness(t)

	requireProblem(t, testhelper.ErrOf(h.env.StaffAnonymous(t).StaffInstanceGetLicense(t.Context())), http.StatusUnauthorized)
}

func TestTheInstanceSectionNeedsASignedInStaffMember(t *testing.T) {
	h := newHarness(t)
	c := h.env.StaffAnonymous(t)

	_, err := c.StaffInstanceGetState(t.Context())
	requireProblem(t, err, 401)
	err = c.StaffInstanceAcknowledgeNotice(t.Context())
	requireProblem(t, err, 401)
	row, err := h.env.DB.InstanceState.Query().Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, row.NoticeAcknowledgedAt)
}

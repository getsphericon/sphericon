package staff_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The sign-up switch (ADR 0237): open by default in the saas Mode, closed by default in the
// selfhosted Mode, set either way by a Staff member with the Instance-settings write permission,
// and recorded in the Instance audit log.

func setSignUp(t *testing.T, c *staffapi.Client, open bool) (*staffapi.StaffInstanceSignUp, error) {
	t.Helper()
	// test writes: the sign-up switch is the operation under test: every caller asserts what it sets, its audit entry or its refusal
	return c.StaffInstanceSetSignUp(t.Context(), &staffapi.StaffInstanceSignUpInput{Open: open})
}

func TestTheSwitchFollowsTheModeUntilAStaffMemberSetsIt(t *testing.T) {
	tests := []struct {
		name        string
		mode        config.Mode
		modeDefault bool
	}{
		{"selfhosted", config.ModeSelfHosted, false},
		{"saas", config.ModeSaaS, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := newLicensedHarness(t, testhelper.WithMode(tt.mode))
			c := h.console(t)

			before := instanceState(t, c).SignUp
			assert.Equal(t, staffapi.StaffInstanceSignUp{Open: tt.modeDefault, ModeDefault: tt.modeDefault, Set: false}, before)

			set, err := setSignUp(t, c, !tt.modeDefault)
			require.NoError(t, err)
			assert.Equal(t, staffapi.StaffInstanceSignUp{Open: !tt.modeDefault, ModeDefault: tt.modeDefault, Set: true}, *set)
			after := instanceState(t, c).SignUp
			assert.Equal(t, *set, after, "the state reads what the write answered")
			// test writes: the switch has its own GET, which answers the same as the state carries
			own, err := c.StaffInstanceGetSignUp(t.Context())
			require.NoError(t, err)
			assert.Equal(t, *set, *own, "the switch reads what the write answered")
		})
	}
}

// Sign-up is open while the Instance has no User, whatever the Mode, so the Staff console shows it Open
// on a fresh Instance, where the Mode alone would say Closed (ADR 0237).
func TestTheConsoleShowsSignUpOpenOnAnInstanceWithNoUser(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun())

	state := instanceState(t, h.console(t)).SignUp

	assert.Equal(t, staffapi.StaffInstanceSignUp{Open: true, ModeDefault: false, Set: false}, state)
}

func TestEachChangeOfTheSwitchIsInTheInstanceAuditLogWithItsStaffMember(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted))
	c := h.console(t)

	_, err := setSignUp(t, c, true)
	require.NoError(t, err)
	_, err = setSignUp(t, c, false)
	require.NoError(t, err)

	log := auditPage(t, c, staffapi.StaffInstanceListAuditEntriesParams{Action: staffapi.NewOptString("instance.sign_up_change")})
	recorded := diffs(t, log.Items)
	assert.Equal(t, []string{
		`instance.sign_up_change {"sign_up":{"from":"mode_default","to":"open"}}`,
		`instance.sign_up_change {"sign_up":{"from":"open","to":"closed"}}`,
	}, recorded)
	for _, e := range log.Items {
		assert.Equal(t, testhelper.EID[staffapi.EntityID](fixtures.StaffEnrolledID), e.Actor.Value.ID)
	}
}

func TestSettingTheSwitchToItsValueRecordsNothing(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted))
	c := h.console(t)
	_, err := setSignUp(t, c, true)
	require.NoError(t, err)

	_, err = setSignUp(t, c, true)
	require.NoError(t, err)

	log := auditPage(t, c, staffapi.StaffInstanceListAuditEntriesParams{Action: staffapi.NewOptString("instance.sign_up_change")})
	recorded := diffs(t, log.Items)
	assert.Equal(t, []string{`instance.sign_up_change {"sign_up":{"from":"mode_default","to":"open"}}`}, recorded)
}

func TestAStaffMemberWithoutTheWritePermissionReadsTheSwitchButCannotSetIt(t *testing.T) {
	h := newHarness(t)
	reader := h.staffReader(t)

	state, err := reader.StaffInstanceGetState(t.Context())
	require.NoError(t, err)
	assert.False(t, state.SignUp.Open)

	_, err = setSignUp(t, reader, true)
	testhelper.StaffRefusal(t, err, http.StatusForbidden)
	after := instanceState(t, h.console(t)).SignUp
	assert.False(t, after.Set)
}

package staff_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/signupsetting"
	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/instance/instancestates"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The sign-up switch (ADR 0237): open by default in the saas Mode, closed by default in the
// selfhosted Mode, set either way by a Staff member with the Instance-settings write permission,
// and recorded in the Instance audit log.

const signUpChange = "instance.sign_up_change"

var signUpModes = map[string]struct {
	mode        config.Mode
	modeDefault bool
}{
	"selfhosted": {config.ModeSelfHosted, false},
	"saas":       {config.ModeSaaS, true},
}

// signUpChoice is the stored choice of the switch, empty while no one set it.
func (h *harness) signUpChoice(t *testing.T) string {
	t.Helper()
	row, err := h.env.DB.SignUpSetting.Query().Where(signupsetting.ID(1)).Only(t.Context())
	if ent.IsNotFound(err) {
		return ""
	}
	require.NoError(t, err)
	return string(row.Choice)
}

func TestTheSwitchFollowsTheModeUntilAStaffMemberSetsIt(t *testing.T) {
	for name, tc := range signUpModes {
		t.Run(name, func(t *testing.T) {
			h := newLicensedHarness(t, testhelper.WithMode(tc.mode))
			staff := h.actor(t, fixtures.StaffEnrolledEmail)

			state, err := staff.StaffInstanceGetState(t.Context())

			require.NoError(t, err)
			assert.Equal(t, staffapi.StaffInstanceSignUp{Open: tc.modeDefault, ModeDefault: tc.modeDefault, Set: false}, state.SignUp)
		})
	}
}

func TestAStaffMemberSetsTheSwitchAgainstTheModeDefault(t *testing.T) {
	for name, tc := range signUpModes {
		t.Run(name, func(t *testing.T) {
			h := newLicensedHarness(t, testhelper.WithMode(tc.mode))
			staff := h.actor(t, fixtures.StaffEnrolledEmail)
			form := &staffapi.StaffInstanceSignUpInput{Open: !tc.modeDefault}

			set, err := staff.StaffInstanceSetSignUp(t.Context(), form)

			require.NoError(t, err)
			assert.Equal(t, staffapi.StaffInstanceSignUp{Open: !tc.modeDefault, ModeDefault: tc.modeDefault, Set: true}, *set)
			choices := map[bool]string{true: "open", false: "closed"}
			choice := h.signUpChoice(t)
			assert.Equal(t, choices[form.Open], choice)
		})
	}
}

func TestTheSwitchHasItsOwnRead(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	own, err := staff.StaffInstanceGetSignUp(t.Context())

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInstanceSignUp{Open: true, ModeDefault: false, Set: true}, *own)
}

// Sign-up is open while the Instance has no User, whatever the Mode, so the Staff console shows it Open
// on a fresh Instance, where the Mode alone would say Closed (ADR 0237).
func TestTheConsoleShowsSignUpOpenOnAnInstanceWithNoUser(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithFirstRun())
	staff := h.actor(t, fixtures.StaffEnrolledEmail)

	state, err := staff.StaffInstanceGetState(t.Context())

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffInstanceSignUp{Open: true, ModeDefault: false, Set: false}, state.SignUp)
}

func TestAChangeOfTheSwitchIsInTheInstanceAuditLogWithItsStaffMember(t *testing.T) {
	tests := map[string]struct {
		opts []testhelper.Option
		open bool
		diff map[string]any
	}{
		"from the mode default": {open: true, diff: map[string]any{instancestates.DiffSignUp: events.Change("mode_default", "open")}},
		"from a stored choice":  {opts: []testhelper.Option{testhelper.WithSignUpOpen()}, open: false, diff: map[string]any{instancestates.DiffSignUp: events.Change("open", "closed")}},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			h := newLicensedHarness(t, append([]testhelper.Option{testhelper.WithMode(config.ModeSelfHosted)}, tc.opts...)...)
			staff := h.actor(t, fixtures.StaffEnrolledEmail)
			form := &staffapi.StaffInstanceSignUpInput{Open: tc.open}

			_, err := staff.StaffInstanceSetSignUp(t.Context(), form)

			require.NoError(t, err)
			recorded := h.auditLog(t, signUpChange)
			assert.Equal(t, []staffAudit{{By: fixtures.StaffEnrolledID, Diff: tc.diff}}, recorded)
		})
	}
}

func TestSettingTheSwitchToItsValueRecordsNothing(t *testing.T) {
	h := newLicensedHarness(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	form := &staffapi.StaffInstanceSignUpInput{Open: true}

	_, err := staff.StaffInstanceSetSignUp(t.Context(), form)

	require.NoError(t, err)
	recorded := h.auditLog(t, signUpChange)
	assert.Empty(t, recorded)
}

func TestAStaffMemberWithoutTheWritePermissionCannotSetTheSwitch(t *testing.T) {
	h := newHarness(t)
	reader := h.actor(t, fixtures.StaffAlsoCustomerEmail)
	form := &staffapi.StaffInstanceSignUpInput{Open: true}

	_, err := reader.StaffInstanceSetSignUp(t.Context(), form)

	requireProblem(t, err, http.StatusForbidden)
	choice := h.signUpChoice(t)
	assert.Empty(t, choice)
	recorded := h.auditLog(t, signUpChange)
	assert.Empty(t, recorded)
}

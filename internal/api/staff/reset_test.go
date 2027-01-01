package staff_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// resetTOTP resets the authenticator of the member with this address, as the CLI does.
func (h *harness) resetTOTP(t *testing.T, email string) {
	t.Helper()
	// test writes: resetting the TOTP is the operation under test
	require.NoError(t, h.staff().ResetTOTP(t.Context(), email))
}

func TestAResetTOTPForcesReenrolmentAtNextLogin(t *testing.T) {
	h := newHarness(t)
	h.resetTOTP(t, " "+fixtures.StaffEnrolledEmail+" ")
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffEnrolledEmail, Password: fixtures.StaffEnrolledPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffLoginOutcomeEnrolment, result.Outcome, "the password alone never gives a session")
	require.True(t, result.Enrolment.Set)
	assert.NotEqual(t, fixtures.StaffEnrolledTotpSecret, result.Enrolment.Value.Secret, "a fresh secret")
}

func TestAResetTOTPKillsAChallengeMintedBeforeIt(t *testing.T) {
	h := newHarness(t)
	challenge := h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)
	h.resetTOTP(t, fixtures.StaffEnrolledEmail)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffSecondFactorInput{Challenge: challenge, Code: h.code(t, fixtures.StaffEnrolledTotpSecret)}

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestAResetTOTPRefusesTheOldAuthenticator(t *testing.T) {
	h := newHarness(t)
	h.resetTOTP(t, fixtures.StaffEnrolledEmail)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword),
		Code:      h.code(t, fixtures.StaffEnrolledTotpSecret),
	}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestAResetTOTPEndsTheStaffMembersSessions(t *testing.T) {
	h := newHarness(t)
	staff := h.actor(t, fixtures.StaffEnrolledEmail)
	h.resetTOTP(t, fixtures.StaffEnrolledEmail)

	_, err := staff.StaffMeGet(t.Context())

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestResettingAnUnknownStaffIsRefused(t *testing.T) {
	h := newHarness(t)

	// test writes: resetting the TOTP is the operation under test
	err := testhelper.Module[*staffmembers.Module](h.env).ResetTOTP(t.Context(), "nobody@sphericon.test")

	require.ErrorIs(t, err, staffmembers.ErrNotFound)
}

// A lost TOTP is recoverable only through the CLI: no web route resets it.
func TestNoEndpointResetsATOTP(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPost} {
		for _, path := range []string{"/ui-staff/auth/reset-totp", "/ui-staff/auth/reset", "/ui-staff/totp/reset", "/ui-staff/me/totp"} {
			t.Run(method+" "+path, func(t *testing.T) {
				h := newHarness(t)
				cookie := h.signedIn(t, fixtures.StaffEnrolledEmail)
				req := jobsUIRequest(t, cookie, method, path)

				rec := h.env.Serve(req)

				assert.Contains(t, []int{http.StatusNotFound, http.StatusMethodNotAllowed}, rec.Code)
			})
		}
	}
}

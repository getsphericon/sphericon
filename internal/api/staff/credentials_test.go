package staff_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffCanChangeTheirPasswordWithAFreshCode(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	h.env.DB.StaffMember.UpdateOneID(fixtures.StaffEnrolledID).SetPermissions(nil).ExecX(ctx)
	cookie := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	actor := h.env.StaffWithToken(t, cookie.Value)
	change := &staffapi.StaffChangePasswordInput{
		CurrentPassword: fixtures.StaffEnrolledPassword,
		NewPassword:     "a replacement staff password",
		Code:            h.code(t, fixtures.StaffEnrolledTotpSecret),
	}
	_, err := actor.StaffMeChangePassword(ctx, change)
	requireProblem(t, err, http.StatusBadRequest)

	h.clock.Advance(30 * time.Second)
	change.Code = h.code(t, fixtures.StaffEnrolledTotpSecret)
	out, err := actor.StaffMeChangePassword(ctx, change)
	require.NoError(t, err)
	cleared := parseCookie(t, out.SetCookie)
	assert.Negative(t, cleared.MaxAge)
	requireProblem(t, testhelper.ErrOf(h.me(t, cookie.Value)), http.StatusUnauthorized)
	requireProblem(t, testhelper.ErrOf(h.passwordStep(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)), http.StatusUnauthorized)

	h.clock.Advance(30 * time.Second)
	signedIn := h.session(t, fixtures.StaffEnrolledEmail, change.NewPassword, fixtures.StaffEnrolledTotpSecret)
	assert.NotEmpty(t, signedIn.Value)
}

func TestStaffAuthenticatorIsReplacedOnlyAfterBothCodesAreProven(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	h.env.DB.StaffMember.UpdateOneID(fixtures.StaffEnrolledID).SetPermissions(nil).ExecX(ctx)
	cookie := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	actor := h.env.StaffWithToken(t, cookie.Value)
	start, err := actor.StaffMeStartAuthenticatorReplacement(ctx)
	require.NoError(t, err)
	assert.Equal(t, "no-store", start.CacheControl)
	assert.NotEqual(t, fixtures.StaffEnrolledTotpSecret, start.Response.Enrolment.Secret)

	h.clock.Advance(30 * time.Second)
	change := &staffapi.StaffReplaceAuthenticatorInput{
		Challenge:       start.Response.Challenge,
		CurrentPassword: fixtures.StaffEnrolledPassword,
		Code:            h.code(t, fixtures.StaffEnrolledTotpSecret),
		NewCode:         "invalid",
	}
	_, err = actor.StaffMeReplaceAuthenticator(ctx, change)
	requireProblem(t, err, http.StatusBadRequest)
	_, err = h.me(t, cookie.Value)
	require.NoError(t, err)

	change.NewCode = h.code(t, start.Response.Enrolment.Secret)
	out, err := actor.StaffMeReplaceAuthenticator(ctx, change)
	require.NoError(t, err)
	cleared := parseCookie(t, out.SetCookie)
	assert.Negative(t, cleared.MaxAge)
	requireProblem(t, testhelper.ErrOf(h.me(t, cookie.Value)), http.StatusUnauthorized)

	h.clock.Advance(30 * time.Second)
	challenge := h.challenge(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword)
	requireProblem(t, testhelper.ErrOf(h.secondStep(t, challenge.Challenge, h.code(t, fixtures.StaffEnrolledTotpSecret))), http.StatusUnauthorized)
	_, err = h.secondStep(t, challenge.Challenge, h.code(t, start.Response.Enrolment.Secret))
	require.NoError(t, err)
}

func TestStaffCannotConfirmAReplacementStartedBySomeoneElse(t *testing.T) {
	h := newHarness(t)
	ctx := t.Context()
	first := h.session(t, fixtures.StaffEnrolledEmail, fixtures.StaffEnrolledPassword, fixtures.StaffEnrolledTotpSecret)
	other := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	start, err := h.env.StaffWithToken(t, first.Value).StaffMeStartAuthenticatorReplacement(ctx)
	require.NoError(t, err)

	h.clock.Advance(30 * time.Second)
	_, err = h.env.StaffWithToken(t, other.Value).StaffMeReplaceAuthenticator(ctx, &staffapi.StaffReplaceAuthenticatorInput{
		Challenge:       start.Response.Challenge,
		CurrentPassword: fixtures.StaffAlsoCustomerPassword,
		Code:            h.code(t, fixtures.StaffAlsoCustomerTotpSecret),
		NewCode:         h.code(t, start.Response.Enrolment.Secret),
	})
	requireProblem(t, err, http.StatusConflict)
}

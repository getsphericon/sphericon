package staff_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
	"github.com/getsphericon/sphericon/internal/domain/identity/staffmembers"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// passwordChange is the change of StaffNoGrant's password, proven with its password and the code of
// the harness clock.
func (h *harness) passwordChange(t *testing.T) *staffapi.StaffChangePasswordInput {
	t.Helper()
	return &staffapi.StaffChangePasswordInput{
		CurrentPassword: fixtures.StaffNoGrantPassword,
		NewPassword:     fakeStaffPassword(gofakeit.New(1)),
		Code:            h.code(t, fixtures.StaffNoGrantTotpSecret),
	}
}

// changePassword changes StaffNoGrant's password to the one the returned change names.
func (h *harness) changePassword(t *testing.T) *staffapi.StaffChangePasswordInput {
	t.Helper()
	change := h.passwordChange(t)
	member := h.member(t, fixtures.StaffNoGrantID)
	// test writes: the change of the password is part of the rule under test, what signs in after it
	require.NoError(t, h.staff().ChangePassword(t.Context(), member, staffmembers.ChangePasswordInput{
		CurrentPassword: change.CurrentPassword, NewPassword: change.NewPassword, Code: change.Code,
	}))
	return change
}

func TestStaffCanChangeTheirPasswordWithAFreshCode(t *testing.T) {
	h := newHarness(t)
	noGrant := h.actor(t, fixtures.StaffNoGrantEmail)
	form := h.passwordChange(t)
	before := h.member(t, fixtures.StaffNoGrantID)

	out, err := noGrant.StaffMeChangePassword(t.Context(), form)

	require.NoError(t, err)
	cookie := parseCookie(t, out.SetCookie)
	assert.Negative(t, cookie.MaxAge)
	after := h.member(t, fixtures.StaffNoGrantID)
	assert.NotEqual(t, before.PasswordHash, after.PasswordHash)
	stored := credentials.VerifyPassword(after.PasswordHash, form.NewPassword)
	assert.True(t, stored, "the password asked for is the one stored")
	assert.Equal(t, int64(1), after.SessionEpoch, "every session ends")
}

func TestACodeSpentAtLoginDoesNotChangeThePassword(t *testing.T) {
	h := newHarness(t)
	noGrant := h.actor(t, fixtures.StaffNoGrantEmail)
	h.spendCode(t, h.loginChallenge(t, fixtures.StaffNoGrantEmail, fixtures.StaffNoGrantPassword), h.code(t, fixtures.StaffNoGrantTotpSecret))
	form := h.passwordChange(t)
	before := h.member(t, fixtures.StaffNoGrantID)

	_, err := noGrant.StaffMeChangePassword(t.Context(), form)

	problem := requireProblem(t, err, http.StatusBadRequest)
	fields := testhelper.FieldDetails(problem.Errors)
	assert.Equal(t, map[string][]string{"/code": {"the code is not valid"}}, fields)
	after := h.member(t, fixtures.StaffNoGrantID)
	assert.Equal(t, before.PasswordHash, after.PasswordHash)
	assert.Equal(t, before.SessionEpoch, after.SessionEpoch)
}

func TestTheReplacedPasswordNoLongerSignsIn(t *testing.T) {
	h := newHarness(t)
	h.changePassword(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffNoGrantEmail, Password: fixtures.StaffNoGrantPassword}

	_, err := anonymous.StaffSessionCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestTheNewPasswordSignsIn(t *testing.T) {
	h := newHarness(t)
	change := h.changePassword(t)
	anonymous := h.env.StaffAnonymous(t)
	form := &staffapi.StaffLoginInput{Email: fixtures.StaffNoGrantEmail, Password: change.NewPassword}

	result, err := anonymous.StaffSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.StaffLoginOutcomeChallenge, result.Outcome)
}

func TestStartingAnAuthenticatorReplacementLeavesTheStoredOne(t *testing.T) {
	h := newHarness(t)
	noGrant := h.actor(t, fixtures.StaffNoGrantEmail)
	before := h.member(t, fixtures.StaffNoGrantID)

	start, err := noGrant.StaffMeStartAuthenticatorReplacement(t.Context())

	require.NoError(t, err)
	assert.Equal(t, "no-store", start.CacheControl)
	assert.NotEmpty(t, start.Response.Challenge)
	assert.NotEqual(t, fixtures.StaffNoGrantTotpSecret, start.Response.Enrolment.Secret)
	member := h.member(t, fixtures.StaffNoGrantID)
	assert.Equal(t, before.TotpSecretEncrypted, member.TotpSecretEncrypted)
	replace := staffmembers.ReplaceAuthenticatorInput{
		Challenge: start.Response.Challenge, CurrentPassword: fixtures.StaffNoGrantPassword,
		Code: h.code(t, fixtures.StaffNoGrantTotpSecret), NewCode: h.code(t, start.Response.Enrolment.Secret),
	}
	// test writes: completing the replacement is what shows that the returned challenge and secret are one
	require.NoError(t, h.staff().ReplaceAuthenticator(t.Context(), member, replace))
	secret := h.authenticatorSecret(t, fixtures.StaffNoGrantID)
	assert.Equal(t, start.Response.Enrolment.Secret, secret)
}

// replacement is a replacement of the authenticator of the member with this id, started and proven
// with password and both codes.
func (h *harness) replacement(t *testing.T, id int64, password, secret string) (form *staffapi.StaffReplaceAuthenticatorInput, newSecret string) {
	t.Helper()
	// test writes: the replacement challenge is a credential the test mints, no fixture row can hold it
	key, challenge, err := h.staff().StartAuthenticatorReplacement(h.member(t, id))
	require.NoError(t, err)
	return &staffapi.StaffReplaceAuthenticatorInput{
		Challenge: challenge, CurrentPassword: password, Code: h.code(t, secret), NewCode: h.code(t, key.Secret),
	}, key.Secret
}

// authenticatorSecret is the secret the member's authenticator holds.
func (h *harness) authenticatorSecret(t *testing.T, id int64) string {
	t.Helper()
	secret, err := testhelper.Cipher(t).Decrypt(h.member(t, id).TotpSecretEncrypted)
	require.NoError(t, err)
	return string(secret)
}

func TestStaffAuthenticatorIsReplacedOnceBothCodesAreProven(t *testing.T) {
	h := newHarness(t)
	noGrant := h.actor(t, fixtures.StaffNoGrantEmail)
	form, secret := h.replacement(t, fixtures.StaffNoGrantID, fixtures.StaffNoGrantPassword, fixtures.StaffNoGrantTotpSecret)

	out, err := noGrant.StaffMeReplaceAuthenticator(t.Context(), form)

	require.NoError(t, err)
	cookie := parseCookie(t, out.SetCookie)
	assert.Negative(t, cookie.MaxAge)
	secretAfter := h.authenticatorSecret(t, fixtures.StaffNoGrantID)
	assert.Equal(t, secret, secretAfter)
	member := h.member(t, fixtures.StaffNoGrantID)
	assert.Equal(t, int64(1), member.SessionEpoch, "every session ends")
}

func TestAWrongNewCodeKeepsTheAuthenticator(t *testing.T) {
	h := newHarness(t)
	noGrant := h.actor(t, fixtures.StaffNoGrantEmail)
	form, _ := h.replacement(t, fixtures.StaffNoGrantID, fixtures.StaffNoGrantPassword, fixtures.StaffNoGrantTotpSecret)
	form.NewCode = "invalid"

	_, err := noGrant.StaffMeReplaceAuthenticator(t.Context(), form)

	problem := requireProblem(t, err, http.StatusBadRequest)
	fields := testhelper.FieldDetails(problem.Errors)
	assert.Equal(t, map[string][]string{"/newCode": {"the code is not valid"}}, fields)
	secret := h.authenticatorSecret(t, fixtures.StaffNoGrantID)
	assert.Equal(t, fixtures.StaffNoGrantTotpSecret, secret)
	member := h.member(t, fixtures.StaffNoGrantID)
	assert.Equal(t, int64(0), member.SessionEpoch)
	assert.Equal(t, int64(0), member.TotpLastStep, "the refused replacement spends no code")
}

func TestStaffCannotConfirmAReplacementStartedBySomeoneElse(t *testing.T) {
	h := newHarness(t)
	other := h.actor(t, fixtures.StaffAlsoCustomerEmail)
	form, _ := h.replacement(t, fixtures.StaffEnrolledID, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)

	_, err := other.StaffMeReplaceAuthenticator(t.Context(), form)

	requireProblem(t, err, http.StatusConflict)
	secret := h.authenticatorSecret(t, fixtures.StaffAlsoCustomerID)
	assert.Equal(t, fixtures.StaffAlsoCustomerTotpSecret, secret)
	secretAfter := h.authenticatorSecret(t, fixtures.StaffEnrolledID)
	assert.Equal(t, fixtures.StaffEnrolledTotpSecret, secretAfter)
}

// replaced replaces StaffNoGrant's authenticator and returns the new secret.
func (h *harness) replaced(t *testing.T) string {
	t.Helper()
	form, secret := h.replacement(t, fixtures.StaffNoGrantID, fixtures.StaffNoGrantPassword, fixtures.StaffNoGrantTotpSecret)
	member := h.member(t, fixtures.StaffNoGrantID)
	// test writes: the replacement is part of the rule under test, which codes sign in after it
	require.NoError(t, h.staff().ReplaceAuthenticator(t.Context(), member, staffmembers.ReplaceAuthenticatorInput{
		Challenge: form.Challenge, CurrentPassword: form.CurrentPassword, Code: form.Code, NewCode: form.NewCode,
	}))
	return secret
}

func TestTheReplacedAuthenticatorNoLongerSignsIn(t *testing.T) {
	h := newHarness(t)
	h.replaced(t)
	// past the step the replacement spent, so that only the replaced secret refuses the code
	h.clock.Advance(30 * time.Second)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffNoGrantEmail, fixtures.StaffNoGrantPassword),
		Code:      h.code(t, fixtures.StaffNoGrantTotpSecret),
	}
	anonymous := h.env.StaffAnonymous(t)

	_, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	requireProblem(t, err, http.StatusUnauthorized)
}

func TestTheNewAuthenticatorSignsIn(t *testing.T) {
	h := newHarness(t)
	secret := h.replaced(t)
	h.clock.Advance(30 * time.Second)
	form := &staffapi.StaffSecondFactorInput{
		Challenge: h.loginChallenge(t, fixtures.StaffNoGrantEmail, fixtures.StaffNoGrantPassword),
		Code:      h.code(t, secret),
	}
	anonymous := h.env.StaffAnonymous(t)

	result, err := anonymous.StaffSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, staffapi.EmailAddress(fixtures.StaffNoGrantEmail), result.Response.Email)
}

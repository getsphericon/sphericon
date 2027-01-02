package site_test

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/recoverycode"
	"github.com/getsphericon/sphericon/ent/secondfactor"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// samActive is the state Sam's Second factor starts in: active, with one unused Recovery code.
var samActive = secondfactors.Status{Enabled: true, RecoveryCodesRemaining: 1}

// storedRecoveryCodeHashes are the hashes of the Recovery codes stored for the User.
func storedRecoveryCodeHashes(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	hashes, err := env.Unscoped.RecoveryCode.Query().Where(recoverycode.UserID(userID)).Select(recoverycode.FieldCodeHash).Strings(t.Context())
	require.NoError(t, err)
	return hashes
}

// shownRecoveryCodes are the codes of an answer as the texts a person copies.
func shownRecoveryCodes(answer siteapi.SiteRecoveryCodes) []string {
	return lo.Map(answer.Codes, func(code siteapi.RecoveryCode, _ int) string { return string(code) })
}

// recoveryCodeHashes are the hashes the store keeps of codes.
func recoveryCodeHashes(codes []string) []string {
	return lo.Map(codes, func(code string, _ int) string { return credentials.HashRecoveryCode(code) })
}

// wrong is a code that differs from c in its last digit.
func wrong(c string) string {
	return c[:len(c)-1] + string('0'+(c[len(c)-1]-'0'+1)%10)
}

// storedTotpSecret is the secret of the user's Second factor in the clear.
func storedTotpSecret(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	factor, err := env.Unscoped.SecondFactor.Query().Where(secondfactor.UserID(userID)).Only(t.Context())
	require.NoError(t, err)
	secret, err := env.Cipher.Decrypt(factor.SecretEncrypted)
	require.NoError(t, err)
	return string(secret)
}

// An unconfirmed secret is not a Second factor.
func TestSecondFactorEnrollmentStartsPending(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword)}

	enrollment, err := john.SiteSecondFactorStartEnrollment(t.Context(), form)

	require.NoError(t, err)
	assert.NotEmpty(t, enrollment.Secret)
	assert.Contains(t, enrollment.OtpauthURI, "otpauth://totp/")
	assert.Contains(t, enrollment.OtpauthURI, "secret="+enrollment.Secret)
	factor := signinFactorOf(t, env, fixtures.OwnerJohnID)
	assert.Equal(t, secondfactors.Status{Pending: true}, factor)
	stored := env.User(t, fixtures.OwnerJohnID)
	assert.Equal(t, int64(0), stored.SessionEpoch, "nothing ended yet")
	secret := storedTotpSecret(t, env, fixtures.OwnerJohnID)
	assert.Equal(t, enrollment.Secret, secret)
}

// Starting again is a new enrollment: the id moves on, so the code of the earlier secret confirms nothing.
func TestSecondFactorEnrollmentStartedAgainReplacesThePendingOne(t *testing.T) {
	env := testhelper.Setup(t)
	penny := env.SiteActor(t, fixtures.SignetPendingPennyEmail)
	form := &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString(fixtures.SignetPendingPennyPassword)}

	enrollment, err := penny.SiteSecondFactorStartEnrollment(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, eid(3), enrollment.EnrollmentID)
	assert.NotEqual(t, fixtures.SignetPennySecondFactorTotpSecret, enrollment.Secret)
	factor := signinFactorOf(t, env, fixtures.SignetPendingPennyID)
	assert.Equal(t, secondfactors.Status{Pending: true}, factor)
	secret := storedTotpSecret(t, env, fixtures.SignetPendingPennyID)
	assert.Equal(t, enrollment.Secret, secret)
}

// A hijacked session must not enroll a factor of its own and sign the real User out elsewhere: both
// enrollment steps prove the password (the other one is in TestSecondFactorConfirmationRefusals).
func TestSecondFactorEnrollmentNeedsThePassword(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString("wrong-password")}

	_, err := john.SiteSecondFactorStartEnrollment(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	factor := signinFactorOf(t, env, fixtures.OwnerJohnID)
	assert.Equal(t, secondfactors.Status{}, factor, "nothing pending")
}

func TestSecondFactorCannotBeReplacedByEnrollingAgainWhileActive(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	form := &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword)}

	_, err := sam.SiteSecondFactorStartEnrollment(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	factor := signinFactorOf(t, env, fixtures.SecondFactorSamID)
	assert.Equal(t, samActive, factor)
}

// Confirming ends the other sessions and goes on with the acting one. The codes are shown once: the
// store keeps their hashes only.
func TestSecondFactorConfirmationActivatesItAndIssuesTheRecoveryCodes(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	penny := env.SiteActor(t, fixtures.SignetPendingPennyEmail)
	code := testhelper.TOTPCode(t, fixtures.SignetPennySecondFactorTotpSecret, signinStep)
	form := &siteapi.SiteSecondFactorConfirmInput{
		EnrollmentID: eid(2), CurrentPassword: siteapi.NewOptString(fixtures.SignetPendingPennyPassword), Code: code,
	}

	issued, err := penny.SiteSecondFactorConfirmEnrollment(t.Context(), form)

	require.NoError(t, err)
	stored := storedRecoveryCodeHashes(t, env, fixtures.SignetPendingPennyID)
	codes := shownRecoveryCodes(issued.Response)
	shown := recoveryCodeHashes(codes)
	assert.ElementsMatch(t, stored, shown, "the codes shown are the set stored")
	distinct := lo.Uniq(codes)
	assert.Equal(t, distinct, codes, "every code differs")
	factor := signinFactorOf(t, env, fixtures.SignetPendingPennyID)
	assert.Equal(t, secondfactors.Status{Enabled: true, RecoveryCodesRemaining: 10}, factor)
	row, err := env.Unscoped.SecondFactor.Query().Where(secondfactor.UserID(fixtures.SignetPendingPennyID)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, int64(59104440), row.LastStep, "the code is spent: its time step, 2026-03-10 09:00 UTC, is the last one used")
	session := signinSessionOf(t, env, issued.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.SignetPendingPennyID, Epoch: 1, Method: sessions.MethodPassword}, session)
	after := env.User(t, fixtures.SignetPendingPennyID)
	assert.Equal(t, int64(1), after.SessionEpoch, "every earlier session ended")
	assertSigninAudited(t, env, signinAudit{fixtures.SignetID, auditaction.UserSecondFactorEnroll, fixtures.SignetPendingPennyID, "Penny"},
		append(codes, fixtures.SignetPennySecondFactorTotpSecret, code)...)
}

func TestSecondFactorConfirmationRefusals(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	penny := env.SiteActor(t, fixtures.SignetPendingPennyEmail)
	code := testhelper.TOTPCode(t, fixtures.SignetPennySecondFactorTotpSecret, signinStep)
	for name, refusal := range map[string]struct {
		enrollment     int64
		password, code string
		status         int
	}{
		"with a wrong code":                           {2, fixtures.SignetPendingPennyPassword, wrong(code), http.StatusBadRequest},
		"with a wrong password":                       {2, "wrong-password", code, http.StatusForbidden},
		"of an earlier enrollment, whatever the code": {1, fixtures.SignetPendingPennyPassword, code, http.StatusConflict},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteSecondFactorConfirmInput{
				EnrollmentID: eid(refusal.enrollment), CurrentPassword: siteapi.NewOptString(refusal.password), Code: refusal.code,
			}

			_, err := penny.SiteSecondFactorConfirmEnrollment(t.Context(), form)

			testhelper.SiteRefusal(t, err, refusal.status)
			factor := signinFactorOf(t, env, fixtures.SignetPendingPennyID)
			assert.Equal(t, secondfactors.Status{Pending: true}, factor)
			stored := env.User(t, fixtures.SignetPendingPennyID)
			assert.Equal(t, int64(0), stored.SessionEpoch, "no session ends")
		})
	}
}

// The previous set stops working: the store holds the new one only. The spent code confirmed the change.
func TestRecoveryCodesRegeneratedReplaceThePreviousSet(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	form := &siteapi.SiteRecoveryCodesInput{
		CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword), Code: fixtures.SecondFactorSamRecoveryCode,
	}

	issued, err := sam.SiteSecondFactorRegenerateRecoveryCodes(t.Context(), form)

	require.NoError(t, err)
	stored := storedRecoveryCodeHashes(t, env, fixtures.SecondFactorSamID)
	codes := shownRecoveryCodes(issued.Response)
	shown := recoveryCodeHashes(codes)
	assert.ElementsMatch(t, stored, shown, "the codes shown are the set stored")
	distinct := lo.Uniq(codes)
	assert.Equal(t, distinct, codes, "every code differs")
	assert.NotContains(t, codes, fixtures.SecondFactorSamRecoveryCode)
	factor := signinFactorOf(t, env, fixtures.SecondFactorSamID)
	assert.Equal(t, secondfactors.Status{Enabled: true, RecoveryCodesRemaining: 10}, factor)
	session := signinSessionOf(t, env, issued.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.SecondFactorSamID, Epoch: 1, Method: sessions.MethodPassword}, session)
	after := env.User(t, fixtures.SecondFactorSamID)
	assert.Equal(t, int64(1), after.SessionEpoch, "every earlier session ended")
	secrets := slices.Concat(codes, []string{fixtures.SecondFactorSamRecoveryCode, fixtures.SamSecondFactorTotpSecret})
	assertSigninAudited(t, env, signinAudit{fixtures.GlobexID, auditaction.UserRecoveryCodesRegenerate, fixtures.SecondFactorSamID, "Sam"}, secrets...)
	assertSigninAudited(t, env, signinAudit{fixtures.GlobexID, auditaction.UserRecoveryCodeUse, fixtures.SecondFactorSamID, "Sam"}, secrets...)
}

func TestRecoveryCodesRegenerationRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	before := storedRecoveryCodeHashes(t, env, fixtures.SecondFactorSamID)
	for name, refusal := range map[string]struct {
		password, code string
		status         int
	}{
		"with a wrong password": {"wrong-password", fixtures.SecondFactorSamRecoveryCode, http.StatusForbidden},
		"with a wrong code":     {fixtures.SecondFactorSamPassword, "wrong-code", http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteRecoveryCodesInput{CurrentPassword: siteapi.NewOptString(refusal.password), Code: refusal.code}

			_, err := sam.SiteSecondFactorRegenerateRecoveryCodes(t.Context(), form)

			testhelper.SiteRefusal(t, err, refusal.status)
			after := storedRecoveryCodeHashes(t, env, fixtures.SecondFactorSamID)
			assert.ElementsMatch(t, before, after)
			factor := signinFactorOf(t, env, fixtures.SecondFactorSamID)
			assert.Equal(t, samActive, factor)
			stored := env.User(t, fixtures.SecondFactorSamID)
			assert.Equal(t, int64(0), stored.SessionEpoch)
		})
	}
}

func TestSecondFactorDisablingRemovesItAndEndsTheOtherSessions(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	code := testhelper.TOTPCode(t, fixtures.SamSecondFactorTotpSecret, signinStep)
	form := &siteapi.SiteSecondFactorDisableInput{CurrentPassword: siteapi.NewOptString(fixtures.SecondFactorSamPassword), Code: code}

	disabled, err := sam.SiteSecondFactorDisable(t.Context(), form)

	require.NoError(t, err)
	session := signinSessionOf(t, env, disabled.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.SecondFactorSamID, Epoch: 1, Method: sessions.MethodPassword}, session)
	stored := env.User(t, fixtures.SecondFactorSamID)
	assert.Equal(t, int64(1), stored.SessionEpoch, "every earlier session ended")
	factor := signinFactorOf(t, env, fixtures.SecondFactorSamID)
	assert.Equal(t, secondfactors.Status{}, factor)
	codes := storedRecoveryCodeHashes(t, env, fixtures.SecondFactorSamID)
	assert.Empty(t, codes)
	assertSigninAudited(t, env, signinAudit{fixtures.GlobexID, auditaction.UserSecondFactorDisable, fixtures.SecondFactorSamID, "Sam"},
		fixtures.SamSecondFactorTotpSecret, code)
}

// A refused disable ends nothing.
func TestSecondFactorDisablingRefusals(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)
	code := testhelper.TOTPCode(t, fixtures.SamSecondFactorTotpSecret, signinStep)
	for name, refusal := range map[string]struct {
		password, code string
		status         int
	}{
		"with a wrong password": {"wrong-password", code, http.StatusForbidden},
		"with a wrong code":     {fixtures.SecondFactorSamPassword, wrong(code), http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteSecondFactorDisableInput{CurrentPassword: siteapi.NewOptString(refusal.password), Code: refusal.code}

			_, err := sam.SiteSecondFactorDisable(t.Context(), form)

			testhelper.SiteRefusal(t, err, refusal.status)
			factor := signinFactorOf(t, env, fixtures.SecondFactorSamID)
			assert.Equal(t, samActive, factor)
			stored := env.User(t, fixtures.SecondFactorSamID)
			assert.Equal(t, int64(0), stored.SessionEpoch)
		})
	}
}

func TestSecondFactorDisablingNeedsAnActiveOne(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	form := &siteapi.SiteSecondFactorDisableInput{CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), Code: "123456"}

	_, err := john.SiteSecondFactorDisable(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// Steve has used the code of this time step (fixtures/second_factors.yml).
func TestSecondFactorDisablingRefusesATOTPCodeUsedBefore(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	steve := env.SiteActor(t, fixtures.SignetSpentSteveEmail)
	form := &siteapi.SiteSecondFactorDisableInput{
		CurrentPassword: siteapi.NewOptString(fixtures.SignetSpentStevePassword),
		Code:            testhelper.TOTPCode(t, fixtures.SignetSteveSecondFactorTotpSecret, signinStep),
	}

	_, err := steve.SiteSecondFactorDisable(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	factor := signinFactorOf(t, env, fixtures.SignetSpentSteveID)
	assert.Equal(t, secondfactors.Status{Enabled: true}, factor)
}

func TestSecondFactorDisablingTakesTheCodeOfTheStepAfterTheUsedOne(t *testing.T) {
	next := signinStep.Add(30 * time.Second)
	env := signinEnvAt(t, next)
	steve := env.SiteActor(t, fixtures.SignetSpentSteveEmail)
	form := &siteapi.SiteSecondFactorDisableInput{
		CurrentPassword: siteapi.NewOptString(fixtures.SignetSpentStevePassword),
		Code:            testhelper.TOTPCode(t, fixtures.SignetSteveSecondFactorTotpSecret, next),
	}

	_, err := steve.SiteSecondFactorDisable(t.Context(), form)

	require.NoError(t, err)
	factor := signinFactorOf(t, env, fixtures.SignetSpentSteveID)
	assert.Equal(t, secondfactors.Status{}, factor)
}

// What the server may still say of a Second factor holds neither its secret nor a Recovery code, spent or not.
func TestSecondFactorSecretsAreNotRetrievableLater(t *testing.T) {
	env := testhelper.Setup(t)
	stored, err := env.Unscoped.SecondFactor.Query().Where(secondfactor.UserID(fixtures.SecondFactorSamID)).Only(t.Context())
	require.NoError(t, err)
	hashes := storedRecoveryCodeHashes(t, env, fixtures.SecondFactorSamID)
	secrets := slices.Concat(hashes, []string{stored.SecretEncrypted, fixtures.SamSecondFactorTotpSecret,
		fixtures.SecondFactorSamRecoveryCode, fixtures.SecondFactorSamSpentRecoveryCode})
	for name, path := range map[string]string{"in its status": "/ui/me/second-factor", "in the User's own answer": "/ui/me"} {
		t.Run(name, func(t *testing.T) {
			status, body := siteGet(t, env, fixtures.SecondFactorSamEmail, path)

			require.Equal(t, http.StatusOK, status)
			for _, secret := range secrets {
				assert.NotContains(t, string(body), secret)
			}
		})
	}
}

func TestSecondFactorStatusCountsTheUnusedRecoveryCodes(t *testing.T) {
	env := testhelper.Setup(t)
	sam := env.SiteActor(t, fixtures.SecondFactorSamEmail)

	status, err := sam.SiteSecondFactorGetStatus(t.Context())

	require.NoError(t, err)
	assert.True(t, status.Enabled)
	assert.False(t, status.Pending)
	assert.Equal(t, int32(1), status.RecoveryCodesRemaining)
}

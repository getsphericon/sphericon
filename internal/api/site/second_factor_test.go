package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/recoverycode"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// secondFactorEnv is a test env on a clock the test moves, with John signed in.
type secondFactorEnv struct {
	env   *testhelper.TestEnv
	clock *testhelper.Clock
}

func newSecondFactorEnv(t *testing.T) *secondFactorEnv {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	return &secondFactorEnv{env: testhelper.Setup(t, testhelper.WithClock(c.Now)), clock: c}
}

// send sends a JSON site request under the session and decodes a JSON answer into out.
func (s *secondFactorEnv) send(t *testing.T, method, path, session, body string, out any) (status int, raw string) {
	t.Helper()
	rec := sendWithSession(t, s.env, method, path, session, body)
	if out != nil && rec.Code < 300 && rec.Body.Len() > 0 {
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), out))
	}
	return rec.Code, reissued(t, rec)
}

// code is the authenticator app's current code for the secret.
func (s *secondFactorEnv) code(t *testing.T, secret string) string {
	t.Helper()
	c, err := totp.GenerateCode(secret, s.clock.Now())
	require.NoError(t, err)
	return c
}

type factorStatus struct {
	Enabled                bool `json:"enabled"`
	Pending                bool `json:"pending"`
	RecoveryCodesRemaining int  `json:"recoveryCodesRemaining"`
}

func (s *secondFactorEnv) status(t *testing.T, session string) factorStatus {
	t.Helper()
	var st factorStatus
	code, _ := s.send(t, http.MethodGet, "/ui/me/second-factor", session, "", &st)
	require.Equal(t, http.StatusOK, code)
	return st
}

type enrollmentRes struct {
	EnrollmentID string `json:"enrollmentId"`
	Secret       string `json:"secret"`
	OtpauthURI   string `json:"otpauthUri"`
}

func (s *secondFactorEnv) start(t *testing.T, session string) enrollmentRes {
	t.Helper()
	var e enrollmentRes
	code, _ := s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment", session, startBody(t, fixtures.OwnerJohnPassword), &e)
	require.Equal(t, http.StatusOK, code)
	return e
}

// startBody is a request to start an enrollment with password.
func startBody(t *testing.T, password string) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString(password)})
}

// confirmBody is a confirmation request with password and code.
func confirmBody(t *testing.T, id, password, code string) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.SiteSecondFactorConfirmInput{
		EnrollmentID: siteapi.EntityID(id), CurrentPassword: siteapi.NewOptString(password), Code: code,
	})
}

// codeBody is a request that proves both password and code.
func codeBody(t *testing.T, password, code string) string {
	t.Helper()
	return testhelper.JSONOf(t, &siteapi.SiteSecondFactorDisableInput{CurrentPassword: siteapi.NewOptString(password), Code: code})
}

type recoveryCodesRes struct {
	Codes []string `json:"codes"`
}

// enroll enrolls John and returns the secret, his Recovery codes and the
// reissued acting session.
func (s *secondFactorEnv) enroll(t *testing.T, session string) (secret string, codes []string, fresh string) {
	t.Helper()
	e := s.start(t, session)
	var rc recoveryCodesRes
	status, fresh := s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment/confirm", session,
		confirmBody(t, e.EnrollmentID, fixtures.OwnerJohnPassword, s.code(t, e.Secret)), &rc)
	require.Equal(t, http.StatusOK, status)
	require.NotEmpty(t, fresh)
	return e.Secret, rc.Codes, fresh
}

func TestEnrollmentIsPendingUntilConfirmedWithAValidCode(t *testing.T) {
	s := newSecondFactorEnv(t)
	other := s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	acting := s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)

	e := s.start(t, acting)
	assert.NotEmpty(t, e.Secret)
	assert.Contains(t, e.OtpauthURI, "otpauth://totp/")
	assert.Contains(t, e.OtpauthURI, "secret="+e.Secret)
	pending := s.status(t, acting)
	assert.Equal(t, factorStatus{Pending: true}, pending, "an unconfirmed secret is not a Second factor")

	status, fresh := s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment/confirm", acting,
		confirmBody(t, e.EnrollmentID, fixtures.OwnerJohnPassword, wrong(s.code(t, e.Secret))), nil)
	assert.Equal(t, http.StatusBadRequest, status, "a wrong code")
	assert.Empty(t, fresh)
	afterWrong := s.status(t, acting)
	assert.False(t, afterWrong.Enabled, "a wrong code does not activate it")
	otherStatus := workspacesStatus(t, s.env, other)
	assert.Equal(t, http.StatusOK, otherStatus, "nothing ended yet")

	var rc recoveryCodesRes
	status, fresh = s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment/confirm", acting,
		confirmBody(t, e.EnrollmentID, fixtures.OwnerJohnPassword, s.code(t, e.Secret)), &rc)
	require.Equal(t, http.StatusOK, status)
	stored := storedRecoveryCodeHashes(t, s.env, fixtures.OwnerJohnID)
	shown := recoveryCodeHashes(rc.Codes)
	assert.ElementsMatch(t, stored, shown, "the codes shown are the set stored")
	distinct := lo.Uniq(rc.Codes)
	assert.Equal(t, distinct, rc.Codes, "every code differs")

	otherEnded := workspacesStatus(t, s.env, other)
	assert.Equal(t, http.StatusUnauthorized, otherEnded, "other sessions end")
	actingEnded := workspacesStatus(t, s.env, acting)
	assert.Equal(t, http.StatusUnauthorized, actingEnded, "the acting cookie as sent")
	require.NotEmpty(t, fresh)
	freshStatus := workspacesStatus(t, s.env, fresh)
	assert.Equal(t, http.StatusOK, freshStatus, "the acting session continues")
	enrolled := s.status(t, fresh)
	assert.Equal(t, factorStatus{Enabled: true, RecoveryCodesRemaining: 10}, enrolled)
}

// A hijacked session must not enroll a factor of its own and sign the real User out
// elsewhere: both enrollment steps prove the password.
func TestEnrollmentRequiresThePasswordOnBothSteps(t *testing.T) {
	s := newSecondFactorEnv(t)
	other := s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	acting := s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	const wrongPassword = "wrong-password"

	status, _ := s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment", acting, startBody(t, wrongPassword), nil)
	assert.Equal(t, http.StatusForbidden, status, "starting with a wrong password")
	nothingPending := s.status(t, acting)
	assert.Equal(t, factorStatus{}, nothingPending, "nothing pending")

	e := s.start(t, acting)
	status, fresh := s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment/confirm", acting,
		confirmBody(t, e.EnrollmentID, wrongPassword, s.code(t, e.Secret)), nil)
	assert.Equal(t, http.StatusForbidden, status, "confirming with a wrong password")
	assert.Empty(t, fresh)
	stillPending := s.status(t, acting)
	assert.Equal(t, factorStatus{Pending: true}, stillPending, "still only pending")
	otherStatus := workspacesStatus(t, s.env, other)
	assert.Equal(t, http.StatusOK, otherStatus, "no session ends")
}

// storedRecoveryCodeHashes are the hashes of the Recovery codes stored for the User.
func storedRecoveryCodeHashes(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	hashes, err := env.DB.RecoveryCode.Query().Where(recoverycode.UserID(userID)).Select(recoverycode.FieldCodeHash).Strings(t.Context())
	require.NoError(t, err)
	return hashes
}

// recoveryCodeHashes are the hashes the store keeps of codes.
func recoveryCodeHashes(codes []string) []string {
	return lo.Map(codes, func(code string, _ int) string { return credentials.HashRecoveryCode(code) })
}

// wrong is a code that differs from c in its last digit.
func wrong(c string) string {
	return c[:len(c)-1] + string('0'+(c[len(c)-1]-'0'+1)%10)
}

func (s *secondFactorEnv) disable(t *testing.T, session, password, code string) (status int, raw string) {
	t.Helper()
	return s.send(t, http.MethodDelete, "/ui/me/second-factor", session,
		codeBody(t, password, code), nil)
}

func (s *secondFactorEnv) regenerate(t *testing.T, session, password, code string) (status int, codes []string, raw string) {
	t.Helper()
	var rc recoveryCodesRes
	status, fresh := s.send(t, http.MethodPost, "/ui/me/second-factor/recovery-codes", session,
		codeBody(t, password, code), &rc)
	return status, rc.Codes, fresh
}

func TestAnActiveSecondFactorCannotBeReplacedByStartingAgain(t *testing.T) {
	s := newSecondFactorEnv(t)
	session := s.env.SiteToken(t, fixtures.SecondFactorSamEmail, nil)

	status, _ := s.send(t, http.MethodPost, "/ui/me/second-factor/enrollment", session, startBody(t, fixtures.SecondFactorSamPassword), nil)
	assert.Equal(t, http.StatusConflict, status)
	factor := s.status(t, session)
	assert.True(t, factor.Enabled)
}

func TestRegeneratingRecoveryCodesInvalidatesThePreviousSet(t *testing.T) {
	s := newSecondFactorEnv(t)
	session := s.env.SiteToken(t, fixtures.SecondFactorSamEmail, nil)
	other := s.env.SiteToken(t, fixtures.SecondFactorSamEmail, nil)
	first := fixtures.SecondFactorSamRecoveryCode

	status, _, fresh := s.regenerate(t, session, "wrong-password", first)
	assert.Equal(t, http.StatusForbidden, status, "the password is required")
	assert.Empty(t, fresh)

	status, _, fresh = s.regenerate(t, session, fixtures.SecondFactorSamPassword, "wrong-code")
	assert.Equal(t, http.StatusBadRequest, status, "a current code is required")
	assert.Empty(t, fresh)

	status, second, fresh := s.regenerate(t, session, fixtures.SecondFactorSamPassword, first)
	require.Equal(t, http.StatusOK, status)
	stored := storedRecoveryCodeHashes(t, s.env, fixtures.SecondFactorSamID)
	shown := recoveryCodeHashes(second)
	assert.ElementsMatch(t, stored, shown, "the codes shown are the set stored")
	distinct := lo.Uniq(second)
	assert.Equal(t, distinct, second, "every code differs")
	assert.NotContains(t, second, first)
	otherStatus := workspacesStatus(t, s.env, other)
	assert.Equal(t, http.StatusUnauthorized, otherStatus, "other sessions end")
	require.NotEmpty(t, fresh)
	freshStatus := workspacesStatus(t, s.env, fresh)
	assert.Equal(t, http.StatusOK, freshStatus, "the acting session continues")
	regenerated := s.status(t, fresh)
	assert.Equal(t, factorStatus{Enabled: true, RecoveryCodesRemaining: 10}, regenerated)
	session = fresh

	status, _ = s.disable(t, session, fixtures.SecondFactorSamPassword, first)
	assert.Equal(t, http.StatusBadRequest, status, "a code of the previous set")
	status, _ = s.disable(t, session, fixtures.SecondFactorSamPassword, second[0])
	assert.Equal(t, http.StatusNoContent, status, "a code of the new set")
}

func TestDisableRequiresThePasswordAndACurrentCode(t *testing.T) {
	s := newSecondFactorEnv(t)
	secret := fixtures.SamSecondFactorTotpSecret
	session := s.env.SiteToken(t, fixtures.SecondFactorSamEmail, nil)
	other := s.env.SiteToken(t, fixtures.SecondFactorSamEmail, nil)

	s.clock.Advance(30 * time.Second)
	status, fresh := s.disable(t, session, "wrong-password", s.code(t, secret))
	assert.Equal(t, http.StatusForbidden, status, "a wrong password")
	assert.Empty(t, fresh)
	status, _ = s.disable(t, session, fixtures.SecondFactorSamPassword, wrong(s.code(t, secret)))
	assert.Equal(t, http.StatusBadRequest, status, "a wrong code")
	factor := s.status(t, session)
	assert.True(t, factor.Enabled)
	otherStatus := workspacesStatus(t, s.env, other)
	assert.Equal(t, http.StatusOK, otherStatus, "a refused disable ends nothing")

	status, fresh = s.disable(t, session, fixtures.SecondFactorSamPassword, s.code(t, secret))
	require.Equal(t, http.StatusNoContent, status)
	otherEnded := workspacesStatus(t, s.env, other)
	assert.Equal(t, http.StatusUnauthorized, otherEnded, "other sessions end")
	require.NotEmpty(t, fresh)
	freshStatus := workspacesStatus(t, s.env, fresh)
	assert.Equal(t, http.StatusOK, freshStatus, "the acting session continues")
	disabled := s.status(t, fresh)
	assert.Equal(t, factorStatus{}, disabled)

	status, _ = s.disable(t, fresh, fixtures.SecondFactorSamPassword, s.code(t, secret))
	assert.Equal(t, http.StatusConflict, status, "nothing left to disable")
}

func TestATOTPCodeWorksOnce(t *testing.T) {
	s := newSecondFactorEnv(t)
	secret, _, session := s.enroll(t, s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	status, _ := s.disable(t, session, fixtures.OwnerJohnPassword, s.code(t, secret))
	assert.Equal(t, http.StatusBadRequest, status, "the confirmation code replayed")

	s.clock.Advance(30 * time.Second)
	status, _ = s.disable(t, session, fixtures.OwnerJohnPassword, s.code(t, secret))
	assert.Equal(t, http.StatusNoContent, status, "the next step's code")
}

func TestRecoveryCodesAreNotRetrievableLater(t *testing.T) {
	s := newSecondFactorEnv(t)
	_, codes, session := s.enroll(t, s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil))

	for _, path := range []string{"/ui/me/second-factor", "/ui/me"} {
		rec := sendWithSession(t, s.env, http.MethodGet, path, session, "")
		require.Equal(t, http.StatusOK, rec.Code)
		for _, c := range codes {
			assert.NotContains(t, rec.Body.String(), c, path)
		}
	}
}

func TestEnrollRegenerateAndDisableAreAuditedWithoutSecrets(t *testing.T) {
	s := newSecondFactorEnv(t)
	secret, codes, session := s.enroll(t, s.env.SiteToken(t, fixtures.OwnerJohnEmail, nil))
	status, regenerated, session := s.regenerate(t, session, fixtures.OwnerJohnPassword, codes[0])
	require.Equal(t, http.StatusOK, status)
	status, _ = s.disable(t, session, fixtures.OwnerJohnPassword, regenerated[0])
	require.Equal(t, http.StatusNoContent, status)

	for action, times := range map[auditaction.Action]int{
		auditaction.UserSecondFactorEnroll:      1,
		auditaction.UserRecoveryCodesRegenerate: 1,
		auditaction.UserRecoveryCodeUse:         2, // one confirmed the regeneration, one the disabling
		auditaction.UserSecondFactorDisable:     1,
	} {
		got := s.env.AuditEntries(t, fixtures.AcmeID, action)
		targets := auditTargetIDs(got)
		require.Equal(t, slices.Repeat([]string{testhelper.ID(fixtures.OwnerJohnID)}, times), targets, action)
		assert.Equal(t, "John", got[0].Actor.Name)
		assert.Equal(t, "user", got[0].TargetType)
		assert.Empty(t, got[0].Diff, "no diff: nothing secret to show")
		raw := fmt.Sprintf("%+v", got[0])
		assert.NotContains(t, raw, secret)
		for _, c := range append(codes, regenerated...) {
			assert.NotContains(t, raw, c)
		}
	}
}

func TestSecondFactorConfirmRefusesAnEarlierEnrollmentEvenWithTheCurrentCode(t *testing.T) {
	s := newSecondFactorEnv(t)
	actor := s.env.SiteActor(t, fixtures.OwnerJohnEmail)
	password := siteapi.NewOptString(fixtures.OwnerJohnPassword)
	first, err := actor.SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{CurrentPassword: password})
	require.NoError(t, err)
	current, err := actor.SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{CurrentPassword: password})
	require.NoError(t, err)
	code := s.code(t, current.Secret)

	_, err = actor.SiteSecondFactorConfirmEnrollment(t.Context(), &siteapi.SiteSecondFactorConfirmInput{CurrentPassword: password, EnrollmentID: first.EnrollmentID, Code: code})

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	status, err := actor.SiteSecondFactorGetStatus(t.Context())
	require.NoError(t, err)
	assert.True(t, status.Pending)
	assert.False(t, status.Enabled)
	assert.Zero(t, status.RecoveryCodesRemaining)
	issued, err := actor.SiteSecondFactorConfirmEnrollment(t.Context(), &siteapi.SiteSecondFactorConfirmInput{CurrentPassword: password, EnrollmentID: current.EnrollmentID, Code: code})
	require.NoError(t, err)
	assert.NotEmpty(t, issued.Response.Codes)
	assert.NotEmpty(t, issued.SetCookie)
}

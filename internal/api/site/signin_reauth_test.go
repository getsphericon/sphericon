package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	enrollmentPath = "/ui/me/second-factor/enrollment"
	confirmPath    = "/ui/me/second-factor/enrollment/confirm"
	regeneratePath = "/ui/me/second-factor/recovery-codes"
	disablePath    = "/ui/me/second-factor"
	statusPath     = "/ui/me/second-factor"
)

// reauthEnv is a Sign-in provider env on a clock the test moves.
type reauthEnv struct {
	env   *testhelper.TestEnv
	fake  *testhelper.FakeSignin
	clock *testhelper.Clock
}

func newReauthEnv(t *testing.T) *reauthEnv {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	env, fake := signinEnv(t, testhelper.WithClock(c.Now))
	return &reauthEnv{env: env, fake: fake, clock: c}
}

// signIn is a provider sign-in of who, returning the session cookie the callback set.
func (r *reauthEnv) signIn(t *testing.T, who testhelper.SigninIdentity) string {
	t.Helper()
	resp := signInWith(t, r.fake, r.env.NewRedirectBrowser(t), who, "")
	cookie := sessionCookie(&http.Response{Header: resp.Header})
	require.NotNil(t, cookie, "the callback started a session")
	return cookie.Value
}

// call sends a request under the session and returns the answer and the reissued session.
func (r *reauthEnv) call(t *testing.T, method, path, session, body string) (code int, next, raw string) {
	t.Helper()
	rec := sendWithSession(t, r.env, method, path, session, body)
	return rec.Code, reissued(t, rec), rec.Body.String()
}

func (r *reauthEnv) totp(t *testing.T, secret string) string {
	t.Helper()
	c, err := totp.GenerateCode(secret, r.clock.Now())
	require.NoError(t, err)
	return c
}

// enroll enrolls the session's User with no password and returns the reissued session.
func (r *reauthEnv) enroll(t *testing.T, session string) (next, secret string) {
	t.Helper()
	code, _, raw := r.call(t, http.MethodPost, enrollmentPath, session, `{}`)
	require.Equal(t, http.StatusOK, code, raw)
	var e enrollmentRes
	require.NoError(t, json.Unmarshal([]byte(raw), &e))
	code, next, raw = r.call(t, http.MethodPost, confirmPath, session, testhelper.JSONOf(t, &siteapi.SiteSecondFactorConfirmInput{EnrollmentID: siteapi.EntityID(e.EnrollmentID), Code: r.totp(t, e.Secret)}))
	require.Equal(t, http.StatusOK, code, raw)
	return next, e.Secret
}

func TestReauthAPasswordlessUserWithAFreshProviderLoginEnrollsRegeneratesAndDisables(t *testing.T) {
	r := newReauthEnv(t)
	session := r.signIn(t, newcomer)

	session, secret := r.enroll(t, session)

	r.clock.Advance(time.Minute) // a code works once: the next one is of the next step
	code, session, raw := r.call(t, http.MethodPost, regeneratePath, session, testhelper.JSONOf(t, &siteapi.SiteRecoveryCodesInput{Code: r.totp(t, secret)}))
	require.Equal(t, http.StatusOK, code, raw)
	require.NotEmpty(t, session)
	r.clock.Advance(time.Minute)
	code, _, raw = r.call(t, http.MethodDelete, disablePath, session, testhelper.JSONOf(t, &siteapi.SiteSecondFactorDisableInput{Code: r.totp(t, secret)}))
	assert.Equal(t, http.StatusNoContent, code, raw)
}

func TestReauthAnExpiredProviderLoginIsRefusedUntilANewOne(t *testing.T) {
	r := newReauthEnv(t)
	session := r.signIn(t, newcomer)
	r.clock.Advance(time.Hour)

	code, _, raw := r.call(t, http.MethodPost, enrollmentPath, session, `{}`)

	assert.Equal(t, http.StatusForbidden, code)
	assert.Contains(t, raw, "sign in again with your provider")

	fresh := r.signIn(t, newcomer)
	code, _, raw = r.call(t, http.MethodPost, enrollmentPath, fresh, `{}`)
	assert.Equal(t, http.StatusOK, code, raw)
}

func TestReauthTheProofDoesNotOutliveItsWindowWhileEnrolling(t *testing.T) {
	r := newReauthEnv(t)
	session := r.signIn(t, newcomer)
	code, _, raw := r.call(t, http.MethodPost, enrollmentPath, session, `{}`)
	require.Equal(t, http.StatusOK, code, raw)
	var e enrollmentRes
	require.NoError(t, json.Unmarshal([]byte(raw), &e))
	r.clock.Advance(time.Hour)

	code, _, _ = r.call(t, http.MethodPost, confirmPath, session, testhelper.JSONOf(t, &siteapi.SiteSecondFactorConfirmInput{EnrollmentID: siteapi.EntityID(e.EnrollmentID), Code: r.totp(t, e.Secret)}))

	assert.Equal(t, http.StatusForbidden, code)
}

func TestReauthASessionThatDidNotComeFromAProviderIsNotAProof(t *testing.T) {
	r := newReauthEnv(t)
	r.signIn(t, newcomer)
	other := r.env.SiteToken(t, newcomer.Email, nil)

	code, _, _ := r.call(t, http.MethodPost, enrollmentPath, other, `{}`)

	assert.Equal(t, http.StatusForbidden, code)
}

func TestReauthAUserWithAPasswordStillProvesThePassword(t *testing.T) {
	r := newReauthEnv(t)
	maryNow := testhelper.SigninIdentity{Subject: fixtures.MaryGoogleIdentitySubject}
	session := r.signIn(t, maryNow)

	withoutPassword, _, _ := r.call(t, http.MethodPost, enrollmentPath, session, `{}`)
	withPassword, _, raw := r.call(t, http.MethodPost, enrollmentPath, session, testhelper.JSONOf(t, &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)}))

	assert.Equal(t, http.StatusBadRequest, withoutPassword, "a fresh provider login does not replace a password that exists")
	assert.Equal(t, http.StatusOK, withPassword, raw)
}

func TestReauthTheProofSurvivesTheChallengeOfASecondFactor(t *testing.T) {
	r := newReauthEnv(t)
	_, secret := r.enroll(t, r.signIn(t, newcomer))
	challenge := challengeOf(t, signInWith(t, r.fake, r.env.NewRedirectBrowser(t), newcomer, ""))
	r.clock.Advance(time.Minute) // the enrollment's code is spent: the next one is of the next step

	rec := secondStepStatus(t, r.env, challenge, r.totp(t, secret))
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	session := sessionCookie(rec.Result()).Value
	r.clock.Advance(time.Minute)

	code, _, raw := r.call(t, http.MethodPost, regeneratePath, session, testhelper.JSONOf(t, &siteapi.SiteRecoveryCodesInput{Code: r.totp(t, secret)}))
	assert.Equal(t, http.StatusOK, code, raw)
}

func TestReauthTheStatusTellsWhetherAProviderLoginIsNeeded(t *testing.T) {
	r := newReauthEnv(t)
	session := r.signIn(t, newcomer)
	type status struct {
		PasswordSet        bool `json:"passwordSet"`
		IdentityProofFresh bool `json:"identityProofFresh"`
	}
	read := func(session string) status {
		code, _, raw := r.call(t, http.MethodGet, statusPath, session, "")
		require.Equal(t, http.StatusOK, code, raw)
		var s status
		require.NoError(t, json.Unmarshal([]byte(raw), &s))
		return s
	}

	assert.Equal(t, status{PasswordSet: false, IdentityProofFresh: true}, read(session))
	r.clock.Advance(time.Hour)
	assert.Equal(t, status{PasswordSet: false, IdentityProofFresh: false}, read(session))

	john := r.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	assert.Equal(t, status{PasswordSet: true, IdentityProofFresh: false}, read(john))
}

// ADR 0176: a User with no password links a provider only on a fresh proof, as they add a
// Passkey.
func TestReauthLinkingIsRefusedOnceTheProofIsStale(t *testing.T) {
	r := newReauthEnv(t)
	b := r.env.NewRedirectBrowser(t)
	signInWith(t, r.fake, b, newcomer, "")
	r.clock.Advance(time.Hour) // the login's proof has expired

	resp := startLink(t, b, "google", "")

	assert.Equal(t, http.StatusForbidden, resp.StatusCode)
	assert.Empty(t, resp.Header.Values("Set-Cookie"), "no flow was begun")
}

func TestReauthLinkingANewProviderAccountDoesNotRefreshTheProof(t *testing.T) {
	r := newReauthEnv(t)
	b := r.env.NewRedirectBrowser(t)
	signInWith(t, r.fake, b, newcomer, "")
	r.clock.Advance(4 * time.Minute) // the login's proof still holds, for a minute more
	other := testhelper.SigninIdentity{Subject: "google-subject-of-someone-else", Email: "someone@gmail.test", EmailVerified: true}
	resp := link(t, r.fake, b, other, "")
	r.clock.Advance(2 * time.Minute)

	cookie := sessionCookie(&http.Response{Header: resp.Header})
	require.NotNil(t, cookie, "the acting session is reissued")
	code, _, _ := r.call(t, http.MethodPost, enrollmentPath, cookie.Value, `{}`)
	assert.Equal(t, http.StatusForbidden, code, "a provider account added now is not a proof of the person")
}

func TestReauthLinkingAnAlreadyLinkedProviderAccountRefreshesTheProof(t *testing.T) {
	r := newReauthEnv(t)
	b := r.env.NewRedirectBrowser(t)
	signInWith(t, r.fake, b, newcomer, "")
	r.clock.Advance(4 * time.Minute)
	resp := link(t, r.fake, b, newcomer, "")
	r.clock.Advance(2 * time.Minute) // past the first login's proof, not the link's

	cookie := sessionCookie(&http.Response{Header: resp.Header})
	require.NotNil(t, cookie)
	code, _, raw := r.call(t, http.MethodPost, enrollmentPath, cookie.Value, `{}`)
	assert.Equal(t, http.StatusOK, code, raw)
}

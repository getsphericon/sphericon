package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A provider login of the last five minutes stands in for the password of a User who has none (ADR 0048).

// staleProviderLogin is a session whose provider login is past the five minutes at signinStep.
func staleProviderLogin(claims *apiauth.SessionClaims) {
	withProviderLogin(signinStep.Add(-5*time.Minute - time.Second))(claims)
}

func TestReauthAFreshProviderLoginStartsTheEnrollmentOfAPasswordlessUser(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	gita := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGitaEmail, withProviderLogin(signinStep.Add(-5*time.Minute))))

	enrollment, err := gita.SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{})

	require.NoError(t, err)
	assert.NotEmpty(t, enrollment.Secret)
	factor := signinFactorOf(t, env, fixtures.SignetProviderGitaID)
	assert.Equal(t, secondfactors.Status{Pending: true}, factor)
}

func TestReauthAPasswordlessUserIsRefusedTheEnrollmentWithoutAFreshProviderLogin(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	for name, session := range map[string]func(*apiauth.SessionClaims){
		"a provider login too long ago":               staleProviderLogin,
		"a session that did not come from a provider": nil,
	} {
		t.Run(name, func(t *testing.T) {
			gita := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGitaEmail, session))

			_, err := gita.SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{})

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Contains(t, testhelper.SiteMessage(refused), "sign in again with your provider")
			factor := signinFactorOf(t, env, fixtures.SignetProviderGitaID)
			assert.Equal(t, secondfactors.Status{}, factor)
		})
	}
}

// The password that exists is what proves its User, right after a provider login too.
func TestReauthAProviderLoginDoesNotReplaceAPasswordThatExists(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	mary := env.SiteWithToken(t, env.SiteToken(t, fixtures.MemberMaryEmail, withProviderLogin(signinStep)))

	_, err := mary.SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{})

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	factor := signinFactorOf(t, env, fixtures.MemberMaryID)
	assert.Equal(t, secondfactors.Status{}, factor)
}

// The session goes on as the provider login it was, so the proof keeps its own time.
func TestReauthAFreshProviderLoginConfirmsTheEnrollment(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	gil := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGilEmail, withProviderLogin(signinStep.Add(-time.Minute))))
	form := &siteapi.SiteSecondFactorConfirmInput{EnrollmentID: eid(1), Code: testhelper.TOTPCode(t, fixtures.SignetGilSecondFactorTotpSecret, signinStep)}

	issued, err := gil.SiteSecondFactorConfirmEnrollment(t.Context(), form)

	require.NoError(t, err)
	factor := signinFactorOf(t, env, fixtures.SignetProviderGilID)
	assert.Equal(t, secondfactors.Status{Enabled: true, RecoveryCodesRemaining: 10}, factor)
	session := signinSessionOf(t, env, issued.SetCookie)
	assert.Equal(t, int64(1), session.Epoch)
	assert.Equal(t, signinStep.Add(-time.Minute), session.ProviderLoginAt)
}

func TestReauthTheProofDoesNotOutliveItsWindowWhileEnrolling(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	gil := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGilEmail, staleProviderLogin))
	form := &siteapi.SiteSecondFactorConfirmInput{EnrollmentID: eid(1), Code: testhelper.TOTPCode(t, fixtures.SignetGilSecondFactorTotpSecret, signinStep)}

	_, err := gil.SiteSecondFactorConfirmEnrollment(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	factor := signinFactorOf(t, env, fixtures.SignetProviderGilID)
	assert.Equal(t, secondfactors.Status{Pending: true}, factor)
}

func TestReauthAFreshProviderLoginRegeneratesTheRecoveryCodes(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	gwen := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGwenEmail, withProviderLogin(signinStep)))
	form := &siteapi.SiteRecoveryCodesInput{Code: testhelper.TOTPCode(t, fixtures.SignetGwenSecondFactorTotpSecret, signinStep)}

	issued, err := gwen.SiteSecondFactorRegenerateRecoveryCodes(t.Context(), form)

	require.NoError(t, err)
	stored := storedRecoveryCodeHashes(t, env, fixtures.SignetProviderGwenID)
	shown := recoveryCodeHashes(shownRecoveryCodes(issued.Response))
	assert.ElementsMatch(t, stored, shown)
}

func TestReauthAFreshProviderLoginDisablesTheSecondFactor(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	gwen := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGwenEmail, withProviderLogin(signinStep)))
	form := &siteapi.SiteSecondFactorDisableInput{Code: testhelper.TOTPCode(t, fixtures.SignetGwenSecondFactorTotpSecret, signinStep)}

	_, err := gwen.SiteSecondFactorDisable(t.Context(), form)

	require.NoError(t, err)
	factor := signinFactorOf(t, env, fixtures.SignetProviderGwenID)
	assert.Equal(t, secondfactors.Status{}, factor)
}

// The proof survives the challenge: the session the second step starts carries the time of the provider
// login the challenge came from.
func TestSecondStepAfterAProviderLoginKeepsItsTime(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	loginAt := signinStep.Add(-time.Minute)
	gwen := env.User(t, fixtures.SignetProviderGwenID)
	challenge, err := testhelper.Module[*userlogin.Module](env).Challenge(gwen, signinChallengeBinding(t, env, gwen.ID), "google", loginAt)
	require.NoError(t, err)
	form := &siteapi.SiteLoginSecondFactorInput{Challenge: challenge, Code: testhelper.TOTPCode(t, fixtures.SignetGwenSecondFactorTotpSecret, signinStep)}

	login, err := env.SiteAnonymous(t).SiteAuthSessionSecondFactorCreate(t.Context(), form)

	require.NoError(t, err)
	session := signinSessionOf(t, env, login.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: gwen.ID, Method: sessions.MethodSecondFactor, ProviderLoginAt: loginAt}, session)
}

func TestReauthTheStatusTellsWhetherAProviderLoginIsNeeded(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	for name, person := range map[string]struct {
		email        string
		session      func(*apiauth.SessionClaims)
		password     bool
		proofIsFresh bool
	}{
		"no password, a fresh provider login": {fixtures.SignetProviderGitaEmail, withProviderLogin(signinStep), false, true},
		"no password, an old provider login":  {fixtures.SignetProviderGitaEmail, staleProviderLogin, false, false},
		"a password":                          {fixtures.OwnerJohnEmail, nil, true, false},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteWithToken(t, env.SiteToken(t, person.email, person.session))

			status, err := actor.SiteSecondFactorGetStatus(t.Context())

			require.NoError(t, err)
			assert.Equal(t, &siteapi.SiteSecondFactorStatus{PasswordSet: person.password, IdentityProofFresh: person.proofIsFresh}, status)
		})
	}
}

// ADR 0176: a User with no password links a provider only on a fresh proof, as they add a Passkey. A refused
// start has no flow: its answer has no cookie.
func TestReauthLinkingIsRefusedOnceTheProofIsStale(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env := testhelper.Setup(t, testhelper.WithSignin(fake), testhelper.WithClock(func() time.Time { return signinStep }))
	gita := env.SiteWithToken(t, env.SiteToken(t, fixtures.SignetProviderGitaEmail, staleProviderLogin))

	_, err := gita.SiteIdentitiesLinksCreate(t.Context(), &siteapi.SiteIdentityLinkInput{Provider: "google"})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// A provider account added now is not a proof of the person: a stolen session could add its own. One the
// User had already is a fresh login.
func TestReauthOnlyALinkedAccountRefreshesTheProof(t *testing.T) {
	for name, linked := range map[string]struct {
		subject  string
		proofAge time.Duration
	}{
		"an account linked already": {"google-subject-of-gita", 0},
		"a new account":             {"google-subject-of-someone-else", 4 * time.Minute},
	} {
		t.Run(name, func(t *testing.T) {
			fake := testhelper.NewFakeSignin(t)
			env, at := signinEnvNow(t, testhelper.WithSignin(fake))
			who := testhelper.SigninIdentity{Subject: linked.subject, Email: "someone@gmail.test", EmailVerified: true}
			params := signinReturn(t, env, fake, "google", who, func(f *signinprovider.Flow) { f.LinkUserID = fixtures.SignetProviderGitaID })
			params.JWT = siteapi.NewOptString(env.SiteToken(t, fixtures.SignetProviderGitaEmail, withProviderLogin(at.Add(-4*time.Minute))))

			landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			session := signinSessionOf(t, env, landed.SetCookie.Value)
			assert.Equal(t, int64(fixtures.SignetProviderGitaID), session.UserID)
			assert.Equal(t, at.Add(-linked.proofAge), session.ProviderLoginAt)
		})
	}
}

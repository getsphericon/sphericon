package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/authattempt"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/userlogin"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/attemptkind"
)

// passkeyLoginFailed is the one answer of every refused Passkey login: it does not say why.
const passkeyLoginFailed = "the passkey sign-in failed, try again or use your password"

// signinFailures are the failed sign-ins counted on the addresses.
func signinFailures(t *testing.T, env *testhelper.TestEnv, addresses ...string) map[string]int {
	t.Helper()
	rows, err := env.Unscoped.AuthAttempt.Query().
		Where(authattempt.KindEQ(attemptkind.Login), authattempt.EmailIn(addresses...)).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(rows, func(row *ent.AuthAttempt) (string, int) { return row.Email, row.Failures })
}

// passkeyLoginForm is the finish of the begun login with the authenticator's response.
func passkeyLoginForm(t *testing.T, begun passkeys.Begun, response []byte) (*siteapi.SitePasskeyLoginInput, siteapi.SiteAuthSessionPasskeyCreateParams) {
	t.Helper()
	return &siteapi.SitePasskeyLoginInput{Credential: passkeyCredential[siteapi.SitePasskeyAssertion](t, response)},
		siteapi.SiteAuthSessionPasskeyCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
}

// The User is found by the credential, not named up front.
func TestPasskeyLoginAsksForUserVerificationAndNamesNoCredential(t *testing.T) {
	env := testhelper.Setup(t)

	begun, err := env.SiteAnonymous(t).SiteAuthSessionPasskeyChallengeCreate(t.Context())

	require.NoError(t, err)
	assert.Equal(t, siteapi.SitePasskeyRequestOptionsUserVerificationRequired, begun.Response.Options.UserVerification.Value)
	assert.Empty(t, begun.Response.Options.AllowCredentials)
	cookie := signinCookieOf(t, begun.SetCookie)
	assert.Equal(t, passkeyCeremonyCookie, cookie.Name)
}

func TestPasskeyLoginDoesNotBeginOnAnInstanceServedOnAnIPAddress(t *testing.T) {
	env := testhelper.Setup(t, onAnIPAddress())

	_, err := env.SiteAnonymous(t).SiteAuthSessionPasskeyChallengeCreate(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// No email, no password and no second step. The login is a fresh Passkey check too: a User with no password
// goes on to a proved step with it (TestPasskeyCheckLetsAUserWithNoPasswordEnrollASecondFactor).
func TestPasskeyLoginStartsASessionAndRecordsTheUse(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	begun := passkeyLogin(t, env)
	form, params := passkeyLoginForm(t, begun, env.FixturePasskey(t).Assert(begun.Options))

	signedIn, err := env.SiteAnonymous(t).SiteAuthSessionPasskeyCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeSession}, signedIn.Response)
	session := signinSessionOf(t, env, signedIn.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.PasskeyPatID, Method: sessions.MethodPasskey, PasskeyCheckAt: signinStep}, session)
	laptop, err := env.Unscoped.Passkey.Get(t.Context(), fixtures.PasskeyPatLaptopID)
	require.NoError(t, err)
	require.NotNil(t, laptop.LastUsedAt)
	assert.Equal(t, signinStep, laptop.LastUsedAt.UTC())
}

// Steve has a Second factor, and the delay of two failed sign-ins is running for his address.
func TestPasskeyLoginReplacesTheSecondFactorAndPassesTheLoginDelay(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 2}))
	begun := passkeyLogin(t, env)
	form, params := passkeyLoginForm(t, begun, stevePasskey(t, env, begun.Options))

	signedIn, err := env.SiteAnonymous(t).SiteAuthSessionPasskeyCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginResult{Outcome: siteapi.SiteLoginOutcomeSession}, signedIn.Response, "no challenge follows")
	failures := signinFailures(t, env, fixtures.SignetSpentSteveEmail)
	assert.Empty(t, failures, "the Passkey login reset the counter")
}

func TestPasskeyLoginDelayRefusesThePasswordOfTheSameUser(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 2}))

	delayed := postLogin(t, env, fixtures.SignetSpentSteveEmail, fixtures.SignetSpentStevePassword)

	assert.Equal(t, http.StatusTooManyRequests, delayed.Code)
	assert.Equal(t, "1", delayed.Header().Get("Retry-After"))
}

// Every failure gets one answer, also while the delay runs, and counts against nobody: an unknown credential
// names no User, and a stranger must not start the delay of one.
func TestPasskeyLoginRefusals(t *testing.T) {
	env := testhelper.SetupAtFixturesNow(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 2}))
	begun, other := passkeyLogin(t, env), passkeyLogin(t, env)
	registration := passkeyRegistration(t, env, fixtures.PasskeyPatID)
	stranger := env.NewAuthenticator(t)
	stranger.Attest(registration.Options)
	addresses := []string{fixtures.PasskeyPatEmail, fixtures.SignetSpentSteveEmail, fixtures.PasskeyUnverifiedUnaEmail}
	before := signinFailures(t, env, addresses...)
	for name, refusal := range map[string]struct {
		ceremony string
		response []byte
	}{
		"without the verification of the User":   {begun.Ceremony, env.FixturePasskey(t, testhelper.WithoutUserVerification()).Assert(begun.Options)},
		"with an unknown credential":             {begun.Ceremony, stranger.Assert(begun.Options)},
		"without the ceremony cookie":            {"", env.FixturePasskey(t).Assert(begun.Options)},
		"for the challenge of another login":     {other.Ceremony, env.FixturePasskey(t).Assert(begun.Options)},
		"under the ceremony of a registration":   {registration.Ceremony, env.FixturePasskey(t).Assert(begun.Options)},
		"of a User not verified yet":             {begun.Ceremony, env.FixtureUnverifiedPasskey(t).Assert(begun.Options)},
		"for another challenge during the delay": {other.Ceremony, stevePasskey(t, env, begun.Options)},
	} {
		t.Run(name, func(t *testing.T) {
			form, params := passkeyLoginForm(t, passkeys.Begun{Ceremony: refusal.ceremony}, refusal.response)

			_, err := env.SiteAnonymous(t).SiteAuthSessionPasskeyCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
			assert.Equal(t, passkeyLoginFailed, testhelper.SiteMessage(refused))
			after := signinFailures(t, env, addresses...)
			assert.Equal(t, before, after)
		})
	}
}

// A challenge is spent by its first login: neither the same assertion nor a fresh, valid signature on it
// starts a second session.
func TestPasskeyLoginSpendsItsChallenge(t *testing.T) {
	for name, again := range map[string]func(*testhelper.Authenticator, passkeys.Begun, []byte) []byte{
		"for the same assertion": func(_ *testhelper.Authenticator, _ passkeys.Begun, first []byte) []byte { return first },
		"for a fresh signature": func(a *testhelper.Authenticator, begun passkeys.Begun, _ []byte) []byte {
			return a.Assert(begun.Options)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			begun, authenticator := passkeyLogin(t, env), env.FixturePasskey(t)
			first := authenticator.Assert(begun.Options)
			// test writes: the first login is part of the rule under test, that a challenge starts one session; the random challenge is in no fixture row
			_, err := testhelper.Module[*userlogin.Module](env).Passkey(t.Context(), login.PasskeyAssertion{Ceremony: begun.Ceremony, Response: first})
			require.NoError(t, err)
			form, params := passkeyLoginForm(t, begun, again(authenticator, begun, first))

			_, err = env.SiteAnonymous(t).SiteAuthSessionPasskeyCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
			assert.Equal(t, passkeyLoginFailed, testhelper.SiteMessage(refused))
		})
	}
}

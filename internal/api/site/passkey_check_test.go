package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/login"
	"github.com/getsphericon/sphericon/internal/domain/identity/secondfactors"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The check names the User's own Passkeys with the transports each was registered over, so the
// browser offers the right authenticator.
func TestPasskeyCheckOptionsNameTheUsersPasskeysWithTheirTransports(t *testing.T) {
	env := testhelper.Setup(t)
	peg := env.SiteActor(t, fixtures.PasskeyOnlyPegEmail)

	begun, err := peg.SitePasskeysCheckChallengeCreate(t.Context())

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SitePasskeyDescriptor{{
		Type: siteapi.SitePasskeyDescriptorTypePublicKey, ID: fixtures.PasskeyPegKeyCredentialID,
		Transports: []siteapi.SitePasskeyDescriptorTransportsItem{
			siteapi.SitePasskeyDescriptorTransportsItemUsb, siteapi.SitePasskeyDescriptorTransportsItemNfc,
		},
	}}, begun.Response.Options.AllowCredentials)
	cookie := signinCookieOf(t, begun.SetCookie)
	assert.Equal(t, passkeyCeremonyCookie, cookie.Name)
}

func TestPasskeyCheckNeedsAPasskey(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	_, err := john.SitePasskeysCheckChallengeCreate(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestPasskeyCheckReissuesTheSessionWithTheTimeOfTheCheck(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	begun := passkeyCheck(t, env, fixtures.PasskeyOnlyPegID)
	params := siteapi.SitePasskeysChecksCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
	form := &siteapi.SitePasskeyCheckInput{
		Credential: passkeyCredential[siteapi.SitePasskeyAssertion](t, env.FixturePegPasskey(t).Assert(begun.Options)),
	}

	checked, err := env.SiteActor(t, fixtures.PasskeyOnlyPegEmail).SitePasskeysChecksCreate(t.Context(), form, params)

	require.NoError(t, err)
	session := signinSessionOf(t, env, checked.SetCookie)
	assert.Equal(t, signinSession{UserID: fixtures.PasskeyOnlyPegID, Method: sessions.MethodPassword, PasskeyCheckAt: signinStep}, session)
}

// withoutAllowList are the options as a browser reads them that ignores the list of allowed Passkeys.
func withoutAllowList(t *testing.T, options []byte) []byte {
	t.Helper()
	var open map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(options, &open))
	delete(open, "allowCredentials")
	raw, err := json.Marshal(open)
	require.NoError(t, err)
	return raw
}

func TestPasskeyCheckRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	check, passkeyLogin := passkeyCheck(t, env, fixtures.PasskeyOnlyPegID), passkeyLogin(t, env)
	for name, refusal := range map[string]struct {
		ceremony string
		response []byte
	}{
		"with another User's Passkey": {
			check.Ceremony, env.FixturePasskey(t).Assert(withoutAllowList(t, check.Options)),
		},
		"without the verification of the User": {
			check.Ceremony, env.FixturePegPasskey(t, testhelper.WithoutUserVerification()).Assert(check.Options),
		},
		"under the ceremony of a login": {
			passkeyLogin.Ceremony, env.FixturePegPasskey(t).Assert(passkeyLogin.Options),
		},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SitePasskeysChecksCreateParams{PASSKEY: siteapi.NewOptString(refusal.ceremony)}
			form := &siteapi.SitePasskeyCheckInput{Credential: passkeyCredential[siteapi.SitePasskeyAssertion](t, refusal.response)}

			_, err := env.SiteActor(t, fixtures.PasskeyOnlyPegEmail).SitePasskeysChecksCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Equal(t, "the passkey check failed, try again with one of your passkeys", testhelper.SiteMessage(refused))
		})
	}
}

func TestPasskeyCheckIsNotReplayed(t *testing.T) {
	env := testhelper.Setup(t)
	begun := passkeyCheck(t, env, fixtures.PasskeyOnlyPegID)
	response := env.FixturePegPasskey(t).Assert(begun.Options)
	// test writes: the first use of the ceremony is part of the rule under test, that a check is made once; its random challenge is in no fixture row
	err := passkeyModule(env).Check(t.Context(), env.User(t, fixtures.PasskeyOnlyPegID), login.PasskeyAssertion{Ceremony: begun.Ceremony, Response: response})
	require.NoError(t, err)
	params := siteapi.SitePasskeysChecksCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
	form := &siteapi.SitePasskeyCheckInput{Credential: passkeyCredential[siteapi.SitePasskeyAssertion](t, response)}

	_, err = env.SiteActor(t, fixtures.PasskeyOnlyPegEmail).SitePasskeysChecksCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

// The frontend's forms send the password field as it is, blank for a User who has none: blank reads
// as no password, and the fresh check is the proof.
func TestPasskeyCheckLetsAUserWithNoPasswordEnrollASecondFactor(t *testing.T) {
	for name, password := range map[string]siteapi.OptString{
		"with no password sent":                  {},
		"with the blank password the form sends": siteapi.NewOptString(""),
	} {
		t.Run(name, func(t *testing.T) {
			env := signinEnvAt(t, signinStep)
			token := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, withPasskeyCheck(signinStep))
			form := &siteapi.SiteSecondFactorStartInput{CurrentPassword: password}

			_, err := env.SiteWithToken(t, token).SiteSecondFactorStartEnrollment(t.Context(), form)

			require.NoError(t, err)
			factor := signinFactorOf(t, env, fixtures.PasskeyOnlyPegID)
			assert.Equal(t, secondfactors.Status{Pending: true}, factor)
		})
	}
}

func TestPasskeyCheckIsAskedOfAUserWithNoPassword(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	for name, claims := range map[string]func(*apiauth.SessionClaims){
		"who made none":              nil,
		"whose check is an hour old": withPasskeyCheck(signinStep.Add(-time.Hour)),
	} {
		t.Run(name, func(t *testing.T) {
			token := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, claims)

			_, err := env.SiteWithToken(t, token).SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{})

			refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
			assert.Contains(t, testhelper.SiteMessage(refused), "Passkey")
			factor := signinFactorOf(t, env, fixtures.PasskeyOnlyPegID)
			assert.Equal(t, secondfactors.Status{}, factor)
		})
	}
}

// Past the proof: there is no Second factor to regenerate codes for.
func TestPasskeyCheckProvesTheRegenerationOfRecoveryCodes(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	token := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, withPasskeyCheck(signinStep))
	form := &siteapi.SiteRecoveryCodesInput{Code: "123456"}

	_, err := env.SiteWithToken(t, token).SiteSecondFactorRegenerateRecoveryCodes(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

// A blank password is refused under its field, uncounted, whatever else the session proves.
func TestPasskeyCheckDoesNotReplaceAPasswordThatExists(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	token := env.SiteToken(t, fixtures.PasskeyPatEmail, withPasskeyCheck(signinStep))

	_, err := env.SiteWithToken(t, token).SiteSecondFactorStartEnrollment(t.Context(), &siteapi.SiteSecondFactorStartInput{})

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, refused.Fields, "currentPassword")
	factor := signinFactorOf(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, secondfactors.Status{}, factor)
}

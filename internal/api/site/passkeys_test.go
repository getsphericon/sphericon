package site_test

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/descope/virtualwebauthn"
	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/passkey"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/passkeys"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	passkeyBeginPath      = "/ui/me/passkey-challenge"
	passkeyFinishPath     = "/ui/me/passkeys"
	passkeyCeremonyCookie = "PASSKEY"
)

// passkeyCall is one request of a Passkey ceremony: the session cookie and, when set, the ceremony cookie.
func passkeyCall(t *testing.T, env *testhelper.TestEnv, method, path, session, ceremony, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(testhelper.RequestCookie("JWT", session))
	req.AddCookie(testhelper.RequestCookie(passkeyCeremonyCookie, ceremony))
	rec := env.Serve(req)
	return rec
}

// ceremonyCookie is the value of the ceremony cookie a response sets.
func ceremonyCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	res := rec.Result()
	defer func() { require.NoError(t, res.Body.Close()) }()
	cookies := res.Cookies()
	for _, c := range cookies {
		if c.Name == passkeyCeremonyCookie {
			return c
		}
	}
	require.Fail(t, "no ceremony cookie")
	return nil
}

// begin starts a registration and returns the creation options and the ceremony cookie value.
func begin(t *testing.T, env *testhelper.TestEnv, session string) (options []byte, ceremony string) {
	t.Helper()
	rec := passkeyCall(t, env, http.MethodPost, passkeyBeginPath, session, "", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var res struct {
		Options json.RawMessage `json:"options"`
	}
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &res))
	return res.Options, ceremonyCookie(t, rec).Value
}

// finishBody is the finish request: the proof, the name and the authenticator's response.
func finishBody(t *testing.T, password, name string, credential []byte) string {
	t.Helper()
	body := map[string]any{"name": name, "credential": json.RawMessage(credential)}
	if password != "" {
		body["currentPassword"] = password
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	return string(raw)
}

// passkeyModule begins the ceremonies a test finishes: a begun ceremony is stored nowhere, it travels in
// the ceremony cookie.
func passkeyModule(env *testhelper.TestEnv) *passkeys.Module {
	return testhelper.Module[*passkeys.Module](env)
}

// passkeyRegistration is a registration the User has begun.
func passkeyRegistration(t *testing.T, env *testhelper.TestEnv, userID int64) passkeys.Begun {
	t.Helper()
	begun, err := passkeyModule(env).BeginRegistration(t.Context(), env.User(t, userID))
	require.NoError(t, err)
	return begun
}

// passkeyLogin is a begun usernameless Passkey login.
func passkeyLogin(t *testing.T, env *testhelper.TestEnv) passkeys.Begun {
	t.Helper()
	begun, err := passkeyModule(env).BeginLogin()
	require.NoError(t, err)
	return begun
}

// passkeyCheck is a Passkey check the User has begun.
func passkeyCheck(t *testing.T, env *testhelper.TestEnv, userID int64) passkeys.Begun {
	t.Helper()
	begun, err := passkeyModule(env).BeginCheck(t.Context(), env.User(t, userID))
	require.NoError(t, err)
	return begun
}

// passkeyCredential reads the authenticator's response into the contract's type.
func passkeyCredential[T siteapi.SitePasskeyAssertion | siteapi.SitePasskeyRegistrationResponse](t *testing.T, response []byte) T {
	t.Helper()
	var credential T
	require.NoError(t, json.Unmarshal(response, &credential))
	return credential
}

// stevePasskey answers the request options with the Passkey of SignetSpentSteve, whose key pair is Pat's.
func stevePasskey(t *testing.T, env *testhelper.TestEnv, options []byte) []byte {
	t.Helper()
	app, err := url.Parse(env.AppURL)
	require.NoError(t, err)
	key, err := base64.StdEncoding.DecodeString(fixtures.PasskeyPatLaptopPrivateKey)
	require.NoError(t, err)
	id, err := base64.RawURLEncoding.DecodeString(fixtures.SignetSteveKeyCredentialID)
	require.NoError(t, err)
	credential := virtualwebauthn.NewCredentialWithImportedKey(virtualwebauthn.KeyTypeEC2, key)
	credential.ID, credential.Counter = id, 1
	parsed, err := virtualwebauthn.ParseAssertionOptions(string(options))
	require.NoError(t, err)
	return []byte(virtualwebauthn.CreateAssertionResponse(
		virtualwebauthn.RelyingParty{ID: app.Hostname(), Name: users.Issuer, Origin: app.Scheme + "://" + app.Host},
		virtualwebauthn.NewAuthenticatorWithOptions(virtualwebauthn.AuthenticatorOptions{UserHandle: passkeys.UserHandle(fixtures.SignetSpentSteveID)}),
		credential, *parsed))
}

// passkeyNames are the names of the Passkeys stored for the User, in the order they were added.
func passkeyNames(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	stored, err := env.Unscoped.Passkey.Query().Where(passkey.UserID(userID)).Order(passkey.ByID()).Select(passkey.FieldName).Strings(t.Context())
	require.NoError(t, err)
	return stored
}

// withProviderLogin is a session that began with a provider login at at.
func withProviderLogin(at time.Time) func(*apiauth.SessionClaims) {
	return func(c *apiauth.SessionClaims) { c.ProviderLogin = jwt.NewNumericDate(at) }
}

// withPasskeyCheck is a session that held a Passkey check at at.
func withPasskeyCheck(at time.Time) func(*apiauth.SessionClaims) {
	return func(c *apiauth.SessionClaims) { c.PasskeyCheck = jwt.NewNumericDate(at) }
}

// onAnIPAddress is an Instance served on an IP address, where a browser has no Passkeys.
func onAnIPAddress() testhelper.Option {
	return testhelper.WithConfig(func(c *config.Config) { c.AppURL = "http://127.0.0.1:3300" })
}

func TestPasskeysListTheOnesTheUserHolds(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)

	list, err := pat.SitePasskeysList(t.Context())

	require.NoError(t, err)
	for i := range list.Items {
		list.Items[i].CreatedAt = signinUTC(list.Items[i].CreatedAt)
	}
	assert.Equal(t, &siteapi.SitePasskeyList{
		Items: []siteapi.SitePasskey{{
			ID: eid(fixtures.PasskeyPatLaptopID), Name: fixtures.PasskeyPatLaptopName,
			CreatedAt: siteapi.Timestamp(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)),
		}},
		Available: true, PasswordSet: true,
	}, list)
}

func TestPasskeysListSaysWhetherTheSessionHoldsAFreshProof(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	for name, session := range map[string]struct {
		claims func(*apiauth.SessionClaims)
		fresh  bool
	}{
		"none":                      {nil, false},
		"a Passkey check just now":  {withPasskeyCheck(signinStep), true},
		"a Passkey check long past": {withPasskeyCheck(signinStep.Add(-time.Hour)), false},
	} {
		t.Run(name, func(t *testing.T) {
			token := env.SiteToken(t, fixtures.PasskeyOnlyPegEmail, session.claims)

			list, err := env.SiteWithToken(t, token).SitePasskeysList(t.Context())

			require.NoError(t, err)
			assert.False(t, list.PasswordSet)
			assert.Equal(t, session.fresh, list.IdentityProofFresh)
		})
	}
}

func TestPasskeyRegistrationWithThePasswordStoresItAndMailsTheOwner(t *testing.T) {
	env := testhelper.Setup(t)
	begun := passkeyRegistration(t, env, fixtures.PasskeyPatID)
	params := siteapi.SitePasskeysCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
	form := fakePasskeyForm(gofakeit.New(1), fixtures.PasskeyPatPassword)
	form.Name = "Pat's phone"
	form.Credential = passkeyCredential[siteapi.SitePasskeyRegistrationResponse](t, env.NewAuthenticator(t).Attest(begun.Options))

	registered, err := env.SiteActor(t, fixtures.PasskeyPatEmail).SitePasskeysCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.Name("Pat's phone"), registered.Name)
	held := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName, "Pat's phone"}, held)
	pat := env.User(t, fixtures.PasskeyPatID)
	assert.Equal(t, int64(0), pat.SessionEpoch, "another session goes on")
	sent := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(sent)
	require.Equal(t, []string{fixtures.PasskeyPatEmail}, recipients)
	assert.Contains(t, sent[0].Subject, "passkey was added")
	assert.Contains(t, sent[0].Text, "Pat's phone")
}

// A User with no password proves themselves with a fresh provider login or a fresh Passkey check.
func TestPasskeyRegistrationWithoutAPasswordTakesAFreshProof(t *testing.T) {
	for name, person := range map[string]struct {
		email  string
		userID int64
		proof  func(time.Time) func(*apiauth.SessionClaims)
		held   []string
	}{
		"a provider login": {fixtures.ProviderOnlyPiaEmail, fixtures.ProviderOnlyPiaID, withProviderLogin, []string{"New key"}},
		"a Passkey check":  {fixtures.PasskeyOnlyPegEmail, fixtures.PasskeyOnlyPegID, withPasskeyCheck, []string{fixtures.PasskeyPegKeyName, "New key"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := signinEnvAt(t, signinStep)
			begun := passkeyRegistration(t, env, person.userID)
			params := siteapi.SitePasskeysCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
			form := fakePasskeyForm(gofakeit.New(1), "")
			form.Name = "New key"
			form.Credential = passkeyCredential[siteapi.SitePasskeyRegistrationResponse](t, env.NewAuthenticator(t).Attest(begun.Options))
			token := env.SiteToken(t, person.email, person.proof(signinStep))

			_, err := env.SiteWithToken(t, token).SitePasskeysCreate(t.Context(), form, params)

			require.NoError(t, err)
			held := passkeyNames(t, env, person.userID)
			assert.Equal(t, person.held, held)
		})
	}
}

// A provider login proves identity for five minutes.
func TestPasskeyRegistrationIsRefusedOnAnExpiredProviderLogin(t *testing.T) {
	env := signinEnvAt(t, signinStep)
	begun := passkeyRegistration(t, env, fixtures.ProviderOnlyPiaID)
	params := siteapi.SitePasskeysCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
	form := fakePasskeyForm(gofakeit.New(1), "")
	form.Credential = passkeyCredential[siteapi.SitePasskeyRegistrationResponse](t, env.NewAuthenticator(t).Attest(begun.Options))
	token := env.SiteToken(t, fixtures.ProviderOnlyPiaEmail, withProviderLogin(signinStep.Add(-6*time.Minute)))

	_, err := env.SiteWithToken(t, token).SitePasskeysCreate(t.Context(), form, params)

	refused := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Contains(t, testhelper.SiteMessage(refused), "sign in again with your provider")
	held := passkeyNames(t, env, fixtures.ProviderOnlyPiaID)
	assert.Empty(t, held)
}

func TestPasskeyRegistrationAsksForADiscoverableCredentialAndUserVerification(t *testing.T) {
	env := testhelper.Setup(t)
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)

	begun, err := pat.SitePasskeysChallengeCreate(t.Context())

	require.NoError(t, err)
	selection := begun.Response.Options.AuthenticatorSelection.Value
	assert.Equal(t, siteapi.SitePasskeyAuthenticatorSelectionResidentKeyRequired, selection.ResidentKey.Value)
	assert.Equal(t, siteapi.SitePasskeyAuthenticatorSelectionUserVerificationRequired, selection.UserVerification.Value)
	assert.Equal(t, []siteapi.SitePasskeyDescriptor{{
		Type: siteapi.SitePasskeyDescriptorTypePublicKey, ID: fixtures.PasskeyPatLaptopCredentialID,
		Transports: []siteapi.SitePasskeyDescriptorTransportsItem{
			siteapi.SitePasskeyDescriptorTransportsItemInternal, siteapi.SitePasskeyDescriptorTransportsItemHybrid,
		},
	}}, begun.Response.Options.ExcludeCredentials, "the Passkey the User holds is excluded, with the transports it was registered over")
	cookie := signinCookieOf(t, begun.SetCookie)
	assert.Equal(t, passkeyCeremonyCookie, cookie.Name)
}

// Only the Passkeys a User holds now are excluded, so a removed one may be registered again.
func TestPasskeyRegistrationExcludesNothingForAUserWhoHoldsNone(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)

	begun, err := john.SitePasskeysChallengeCreate(t.Context())

	require.NoError(t, err)
	assert.Empty(t, begun.Response.Options.ExcludeCredentials)
}

func TestPasskeyRegistrationRefusals(t *testing.T) {
	env := testhelper.Setup(t)
	for name, refusal := range map[string]struct {
		edit   func(*siteapi.SitePasskeyRegistrationInput, *siteapi.SitePasskeysCreateParams)
		device []testhelper.AuthenticatorOption
		status int
		fields siteapi.SiteErrorFields
	}{
		"without the verification of the User": {
			func(*siteapi.SitePasskeyRegistrationInput, *siteapi.SitePasskeysCreateParams) {},
			[]testhelper.AuthenticatorOption{testhelper.WithoutUserVerification()}, http.StatusBadRequest, siteapi.SiteErrorFields{},
		},
		"without the ceremony cookie": {
			func(_ *siteapi.SitePasskeyRegistrationInput, params *siteapi.SitePasskeysCreateParams) {
				params.PASSKEY = siteapi.OptString{}
			},
			nil, http.StatusBadRequest, siteapi.SiteErrorFields{},
		},
		"with a wrong password": {
			func(form *siteapi.SitePasskeyRegistrationInput, _ *siteapi.SitePasskeysCreateParams) {
				form.CurrentPassword = siteapi.NewOptString("not the password")
			},
			nil, http.StatusForbidden, siteapi.SiteErrorFields{},
		},
		"with a blank name": {
			func(form *siteapi.SitePasskeyRegistrationInput, _ *siteapi.SitePasskeysCreateParams) {
				form.Name = "  "
			},
			nil, http.StatusBadRequest, siteapi.SiteErrorFields{"name": "name must not be empty"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			begun := passkeyRegistration(t, env, fixtures.PasskeyPatID)
			params := siteapi.SitePasskeysCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
			form := fakePasskeyForm(gofakeit.New(1), fixtures.PasskeyPatPassword)
			form.Credential = passkeyCredential[siteapi.SitePasskeyRegistrationResponse](t, env.NewAuthenticator(t, refusal.device...).Attest(begun.Options))
			refusal.edit(form, &params)

			_, err := env.SiteActor(t, fixtures.PasskeyPatEmail).SitePasskeysCreate(t.Context(), form, params)

			refused := testhelper.SiteRefusal(t, err, refusal.status)
			assert.Equal(t, refusal.fields, refused.Fields)
			held := passkeyNames(t, env, fixtures.PasskeyPatID)
			assert.Equal(t, []string{fixtures.PasskeyPatLaptopName}, held)
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

func TestPasskeyRegistrationBegunByOneUserIsNotFinishedByAnother(t *testing.T) {
	env := testhelper.Setup(t)
	begun := passkeyRegistration(t, env, fixtures.PasskeyPatID)
	params := siteapi.SitePasskeysCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
	form := fakePasskeyForm(gofakeit.New(1), fixtures.OwnerJohnPassword)
	form.Credential = passkeyCredential[siteapi.SitePasskeyRegistrationResponse](t, env.NewAuthenticator(t).Attest(begun.Options))

	_, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SitePasskeysCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	johns := passkeyNames(t, env, fixtures.OwnerJohnID)
	assert.Empty(t, johns)
	pats := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName}, pats)
}

func TestPasskeyRegistrationIsNotReplayed(t *testing.T) {
	env := testhelper.Setup(t)
	begun := passkeyRegistration(t, env, fixtures.PasskeyPatID)
	response := env.NewAuthenticator(t).Attest(begun.Options)
	// test writes: the first use of the ceremony is part of the rule under test, that a ceremony finishes once; its random challenge is in no fixture row
	_, err := passkeyModule(env).FinishRegistration(t.Context(), env.User(t, fixtures.PasskeyPatID), passkeys.Registration{
		Proof: users.IdentityProof{Password: fixtures.PasskeyPatPassword}, Ceremony: begun.Ceremony, Response: response, Name: "Pat's phone",
	})
	require.NoError(t, err)
	params := siteapi.SitePasskeysCreateParams{PASSKEY: siteapi.NewOptString(begun.Ceremony)}
	form := fakePasskeyForm(gofakeit.New(1), fixtures.PasskeyPatPassword)
	form.Credential = passkeyCredential[siteapi.SitePasskeyRegistrationResponse](t, response)

	_, err = env.SiteActor(t, fixtures.PasskeyPatEmail).SitePasskeysCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	held := passkeyNames(t, env, fixtures.PasskeyPatID)
	assert.Equal(t, []string{fixtures.PasskeyPatLaptopName, "Pat's phone"}, held)
}

func TestPasskeysNeedASession(t *testing.T) {
	env := testhelper.Setup(t)
	for name, call := range map[string]func(context.Context, *siteapi.Client) error{
		"to be listed": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SitePasskeysList(ctx)
			return err
		},
		"to begin a registration": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SitePasskeysChallengeCreate(ctx)
			return err
		},
		"to begin a check": func(ctx context.Context, c *siteapi.Client) error {
			_, err := c.SitePasskeysCheckChallengeCreate(ctx)
			return err
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := call(t.Context(), env.SiteAnonymous(t))

			testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
		})
	}
}

func TestPasskeysAreUnavailableOnAnInstanceServedOnAnIPAddress(t *testing.T) {
	env := testhelper.Setup(t, onAnIPAddress())
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)

	list, err := pat.SitePasskeysList(t.Context())

	require.NoError(t, err)
	assert.False(t, list.Available)
}

func TestPasskeyRegistrationDoesNotBeginOnAnInstanceServedOnAnIPAddress(t *testing.T) {
	env := testhelper.Setup(t, onAnIPAddress())
	pat := env.SiteActor(t, fixtures.PasskeyPatEmail)

	_, err := pat.SitePasskeysChallengeCreate(t.Context())

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

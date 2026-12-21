package site_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const (
	botCheckFailedMessage      = "the bot check failed: try again with a new check"
	botCheckUnavailableMessage = "the bot check could not be made right now: try again in a moment"
)

func botCheckMessage(t *testing.T, raw []byte) string {
	t.Helper()
	var reply siteapi.SiteError
	require.NoError(t, json.Unmarshal(raw, &reply))
	return reply.Form.Value
}

// guardedEnv is an Instance with the operator's Turnstile keys set, pointed at a fake siteverify.
func guardedEnv(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.FakeTurnstile) {
	t.Helper()
	fake := testhelper.NewFakeTurnstile(t)
	opts = append([]testhelper.Option{testhelper.WithMode(config.ModeSaaS), testhelper.WithTurnstile(fake)}, opts...)
	return testhelper.Setup(t, opts...), fake
}

// signUpWithToken is a password Sign-up carrying a bot-check token ("" sends none).
func signUpWithToken(t *testing.T, env *testhelper.TestEnv, email, token string) *httptest.ResponseRecorder {
	t.Helper()
	body := map[string]any{"name": "Grace Hopper", "email": email, "password": formPassword, "signupItems": testhelper.RequiredSignupAnswers()}
	if token != "" {
		body["turnstileToken"] = token
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/sign-ups", strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	return env.Serve(req)
}

func nobodyHolds(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	exists, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "a refused bot check writes nothing")
	assert.Empty(t, env.SystemMail.Messages(), "and mails nothing")
}

func TestASignUpWithAPassedBotCheckIsAccepted(t *testing.T) {
	env, fake := guardedEnv(t)

	rec := signUpWithToken(t, env, "grace@example.com", fake.Pass("sign_up"))

	// The fake refuses a request with the wrong secret or without the caller's address or an
	// idempotency key, so an accepted Sign-up is one that sent them.
	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
}

func TestASignUpWhoseBotCheckFailsAnswersBotCheckFailedAndWritesNothing(t *testing.T) {
	env, fake := guardedEnv(t)
	for name, token := range map[string]string{
		"no token":     "",
		"refused":      "forged-token",
		"wrong action": fake.Pass("password_recovery"),
		"wrong host":   fake.PassOnHost("sign_up", "other.example"),
	} {
		t.Run(name, func(t *testing.T) {
			rec := signUpWithToken(t, env, "grace@example.com", token)

			require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
			message := botCheckMessage(t, rec.Body.Bytes())
			assert.Equal(t, botCheckFailedMessage, message)
			nobodyHolds(t, env, "grace@example.com")
		})
	}
}

func TestTheBotCheckRunsBeforeTheAddressCheck(t *testing.T) {
	env, _ := guardedEnv(t)

	rec := signUpWithToken(t, env, "bot@mailinator.com", "")

	message := botCheckMessage(t, rec.Body.Bytes())
	assert.Equal(t, botCheckFailedMessage, message, "a disposable address is not told to a visitor who failed the check")
}

func TestASignUpWhenTheVendorDoesNotAnswerIsRefusedWithRetryAfter(t *testing.T) {
	cases := map[string]func(*testhelper.FakeTurnstile){
		"silence":   func(f *testhelper.FakeTurnstile) { f.Down() },
		"a 5xx":     func(f *testhelper.FakeTurnstile) { f.Failing(http.StatusBadGateway) },
		"an outage": func(f *testhelper.FakeTurnstile) { f.Failing(http.StatusInternalServerError) },
	}
	for name, break_ := range cases {
		t.Run(name, func(t *testing.T) {
			env, fake := guardedEnv(t)
			token := fake.Pass("sign_up")
			break_(fake)

			rec := signUpWithToken(t, env, "grace@example.com", token)

			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
			message := botCheckMessage(t, rec.Body.Bytes())
			assert.Equal(t, botCheckUnavailableMessage, message)
			assert.NotEmpty(t, rec.Header().Get("Retry-After"))
			nobodyHolds(t, env, "grace@example.com")
		})
	}
}

// A 4xx from the vendor refuses the token, as a 200 with the same reason does: the visitor is told
// the check failed, not that the vendor is down.
func TestASignUpWhoseTokenTheVendorRefusesWithA4xxAnswersBotCheckFailed(t *testing.T) {
	env, fake := guardedEnv(t)
	token := fake.Pass("sign_up")
	fake.Rejecting(http.StatusBadRequest)

	rec := signUpWithToken(t, env, "grace@example.com", token)

	require.Equal(t, http.StatusBadRequest, rec.Code, rec.Body.String())
	message := botCheckMessage(t, rec.Body.Bytes())
	assert.Equal(t, botCheckFailedMessage, message)
	nobodyHolds(t, env, "grace@example.com")
}

// The operator's secret key wrong is no fault of the visitor and nothing they can mend: the answer
// is the retryable "unavailable", and the operator reads why in the log.
func TestASignUpWhenTheOperatorsSecretIsWrongIsRefusedAsUnavailable(t *testing.T) {
	env, fake := guardedEnv(t)
	token := fake.Pass("sign_up")
	fake.SecretKey = "another-secret"

	rec := signUpWithToken(t, env, "grace@example.com", token)

	require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
	message := botCheckMessage(t, rec.Body.Bytes())
	assert.Equal(t, botCheckUnavailableMessage, message)
	nobodyHolds(t, env, "grace@example.com")
}

func TestAProviderSignUpAndALoginTakeNoBotCheck(t *testing.T) {
	signin := testhelper.NewFakeSignin(t)
	turnstile := testhelper.NewFakeTurnstile(t)
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS), testhelper.WithSignin(signin), testhelper.WithTurnstile(turnstile))
	b := env.NewRedirectBrowser(t)
	who := testhelper.SigninIdentity{Subject: "google-subject-of-dan", Email: "dan@example.com", EmailVerified: true, HostedDomain: "example.com", Name: "Dan"}

	// With the vendor down, a request that asked it would be refused as unavailable.
	turnstile.Down()

	resp := signInWith(t, signin, b, who, "")
	require.Equal(t, "/", resp.Header.Get("Location"))
	rec := postLogin(t, env, who.Email, "wrong-password-1")

	assert.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestWithoutKeysASignUpIsNotChecked(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

	rec := signUpWithToken(t, env, "grace@example.com", "")

	require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
	providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())
	require.NoError(t, err)
	assert.False(t, providers.TurnstileSiteKey.Set, "no key is handed to the page")
}

func TestThePublicAnswerCarriesTheSiteKeyWhenTheKeysAreSet(t *testing.T) {
	env, fake := guardedEnv(t)

	providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptString(fake.SiteKey), providers.TurnstileSiteKey)
}

func TestTheBotCheckCountersCarryEachOutcome(t *testing.T) {
	metricstest.StartMetrics(t)
	env, fake := guardedEnv(t)

	signUpWithToken(t, env, "a@example.com", fake.Pass("sign_up"))
	signUpWithToken(t, env, "b@example.com", "forged")
	signUpWithToken(t, env, "c@example.com", "")
	fake.Down()
	signUpWithToken(t, env, "d@example.com", fake.Pass("sign_up"))

	scrape := metricstest.ScrapeMetrics(t)
	for outcome, want := range map[string]float64{"passed": 1, "refused": 2, "unavailable": 1} {
		got := scrape.Value(t, "bot_check_total", map[string]string{"request": "sign_up", "outcome": outcome})
		assert.InDelta(t, want, got, 0, outcome)
	}
}

// guardedRequest is one of the two other guarded requests: its path, the address whose mail it
// would send, the action its token is made for, and whether it answers a silent 202.
type guardedRequest struct {
	path, email string
	action      string
}

var otherGuardedRequests = map[string]guardedRequest{
	"verification resend": {path: "/site/verification-emails", email: fixtures.FreshUnverifiedUserEmail, action: "verification_resend"},
	"password recovery":   {path: "/site/password-resets", email: fixtures.OwnerJohnEmail, action: "password_recovery"},
}

func (g guardedRequest) send(t *testing.T, env *testhelper.TestEnv, token string) *httptest.ResponseRecorder {
	t.Helper()
	body := map[string]any{"email": g.email}
	if token != "" {
		body["turnstileToken"] = token
	}
	raw, err := json.Marshal(body)
	require.NoError(t, err)
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, g.path, strings.NewReader(string(raw)))
	req.Header.Set("Content-Type", "application/json")
	return env.Serve(req)
}

func TestTheResendAndTheRecoveryWithAPassedBotCheckAreAcceptedAndMail(t *testing.T) {
	for name, g := range otherGuardedRequests {
		t.Run(name, func(t *testing.T) {
			env, fake := guardedEnv(t)

			rec := g.send(t, env, fake.Pass(g.action))

			require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
			assert.Equal(t, []string{g.email}, testhelper.MailRecipients(env.SystemMail.Messages()))
		})
	}
}

func TestTheResendAndTheRecoveryWhoseBotCheckFailsAnswerBotCheckFailedAndMailNothing(t *testing.T) {
	for name, g := range otherGuardedRequests {
		t.Run(name, func(t *testing.T) {
			env, fake := guardedEnv(t)
			for reason, token := range map[string]string{
				"no token":     "",
				"refused":      "forged-token",
				"wrong action": fake.Pass("sign_up"),
				"wrong host":   fake.PassOnHost(g.action, "other.example"),
			} {
				rec := g.send(t, env, token)

				require.Equal(t, http.StatusBadRequest, rec.Code, "%s: %s", reason, rec.Body.String())
				message := botCheckMessage(t, rec.Body.Bytes())
				assert.Equal(t, botCheckFailedMessage, message, reason)
				assert.Empty(t, env.SystemMail.Messages(), reason)
			}
		})
	}
}

func TestAnotherRequestsTokenIsRefusedOnTheResendAndTheRecovery(t *testing.T) {
	env, fake := guardedEnv(t)
	resend, recovery := otherGuardedRequests["verification resend"], otherGuardedRequests["password recovery"]

	resendRec := resend.send(t, env, fake.Pass("password_recovery"))
	recoveryRec := recovery.send(t, env, fake.Pass("verification_resend"))

	assert.Equal(t, http.StatusBadRequest, resendRec.Code)
	assert.Equal(t, http.StatusBadRequest, recoveryRec.Code)
}

func TestTheResendAndTheRecoveryWhenTheVendorDoesNotAnswerAreRefusedWithRetryAfter(t *testing.T) {
	for name, g := range otherGuardedRequests {
		t.Run(name, func(t *testing.T) {
			env, fake := guardedEnv(t)
			token := fake.Pass(g.action)
			fake.Down()

			rec := g.send(t, env, token)

			require.Equal(t, http.StatusServiceUnavailable, rec.Code, rec.Body.String())
			message := botCheckMessage(t, rec.Body.Bytes())
			assert.Equal(t, botCheckUnavailableMessage, message)
			assert.NotEmpty(t, rec.Header().Get("Retry-After"))
			assert.Empty(t, env.SystemMail.Messages())
		})
	}
}

func TestWithoutKeysTheResendAndTheRecoveryAreNotChecked(t *testing.T) {
	for name, g := range otherGuardedRequests {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

			rec := g.send(t, env, "")

			require.Equal(t, http.StatusAccepted, rec.Code, rec.Body.String())
			assert.Equal(t, []string{g.email}, testhelper.MailRecipients(env.SystemMail.Messages()))
		})
	}
}

func TestTheBotCheckCountersCarryTheResendAndTheRecovery(t *testing.T) {
	metricstest.StartMetrics(t)
	env, fake := guardedEnv(t)

	for _, g := range otherGuardedRequests {
		g.send(t, env, fake.Pass(g.action))
		g.send(t, env, "")
	}

	scrape := metricstest.ScrapeMetrics(t)
	for _, g := range otherGuardedRequests {
		for outcome, want := range map[string]float64{"passed": 1, "refused": 1} {
			got := scrape.Value(t, "bot_check_total", map[string]string{"request": g.action, "outcome": outcome})
			assert.InDelta(t, want, got, 0, g.action+" "+outcome)
		}
	}
}

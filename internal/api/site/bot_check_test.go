package site_test

import (
	"errors"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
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

// guardedEnv is an Instance with the operator's Turnstile keys set, pointed at a fake siteverify.
func guardedEnv(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.FakeTurnstile) {
	t.Helper()
	fake := testhelper.NewFakeTurnstile(t)
	opts = append([]testhelper.Option{testhelper.WithMode(config.ModeSaaS), testhelper.WithTurnstile(fake)}, opts...)
	return testhelper.Setup(t, opts...), fake
}

func nobodyHolds(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	exists, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(email))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "a refused bot check writes nothing")
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail, "and mails nothing")
}

// botCheckedSignUpForm is a Sign-up carrying a bot-check token, "" for none.
func botCheckedSignUpForm(token string) *siteapi.SiteSignUpInput {
	form := fakePeopleSignUpForm(gofakeit.New(1))
	form.TurnstileToken = siteapi.OptString{Value: token, Set: token != ""}
	return form
}

// botCheckedMail is one of the two other guarded requests: the address whose mail it sends and the action its token
// is made for.
type botCheckedMail struct {
	email, action string
	send          func(t *testing.T, env *testhelper.TestEnv, email string, token siteapi.OptString) error
}

// botCheckedMails are the resend of the verification mail and the password recovery.
var botCheckedMails = map[string]botCheckedMail{
	"verification resend": {fixtures.FreshUnverifiedUserEmail, "verification_resend", func(t *testing.T, env *testhelper.TestEnv, email string, token siteapi.OptString) error {
		t.Helper()
		form := &siteapi.SiteResendVerificationInput{Email: siteapi.EmailAddress(email), TurnstileToken: token}
		// test writes: the resend is the operation under test: every caller asserts whether it is accepted and mails
		_, err := env.SiteAnonymous(t).SiteAuthVerificationEmailsCreate(t.Context(), form)
		return err
	}},
	"password recovery": {fixtures.OwnerJohnEmail, "password_recovery", func(t *testing.T, env *testhelper.TestEnv, email string, token siteapi.OptString) error {
		t.Helper()
		form := &siteapi.SiteForgotPasswordInput{Email: siteapi.EmailAddress(email), TurnstileToken: token}
		// test writes: the recovery is the operation under test: every caller asserts whether it is accepted and mails
		return env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), form)
	}},
}

// retryAfterOf is the Retry-After header a refusal carries.
func retryAfterOf(t *testing.T, err error) siteapi.OptInt32 {
	t.Helper()
	refusal, ok := errors.AsType[*siteapi.SiteErrorStatusCodeWithHeaders](err)
	require.True(t, ok)
	return refusal.RetryAfter
}

// The fake refuses a request with the wrong secret or without an idempotency key, so an accepted Sign-up is one that
// sent them.
func TestASignUpWithAPassedBotCheckIsAccepted(t *testing.T) {
	env, fake := guardedEnv(t)
	form := botCheckedSignUpForm(fake.Pass("sign_up"))

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	made := userExists(t, env, string(form.Email))
	assert.True(t, made)
}

func TestASignUpWhoseBotCheckFailsIsRefusedAndWritesNothing(t *testing.T) {
	env, fake := guardedEnv(t)

	for name, token := range map[string]string{
		"no token":     "",
		"refused":      "forged-token",
		"wrong action": fake.Pass("password_recovery"),
		"wrong host":   fake.PassOnHost("sign_up", "other.example"),
	} {
		t.Run(name, func(t *testing.T) {
			form := botCheckedSignUpForm(token)

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, botCheckFailedMessage, refused.Form.Value)
			nobodyHolds(t, env, string(form.Email))
		})
	}
}

// A disposable address is not told to a visitor who failed the check.
func TestTheBotCheckRunsBeforeTheAddressCheck(t *testing.T) {
	env, _ := guardedEnv(t)
	form := botCheckedSignUpForm("")
	form.Email = "bot@mailinator.com"

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, botCheckFailedMessage, refused.Form.Value)
	assert.Empty(t, refused.Fields)
}

// The operator's secret key wrong is no fault of the visitor and nothing they can mend: the answer is the retryable
// "unavailable" too, and the operator reads why in the log.
func TestASignUpWhenTheVendorCannotSayIsRefusedWithRetryAfter(t *testing.T) {
	for name, breakVendor := range map[string]func(*testhelper.FakeTurnstile){
		"silence":                     func(f *testhelper.FakeTurnstile) { f.Down() },
		"a bad gateway":               func(f *testhelper.FakeTurnstile) { f.Failing(http.StatusBadGateway) },
		"an outage":                   func(f *testhelper.FakeTurnstile) { f.Failing(http.StatusInternalServerError) },
		"the operator's wrong secret": func(f *testhelper.FakeTurnstile) { f.SecretKey = "another-secret" },
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := guardedEnv(t)
			form := botCheckedSignUpForm(fake.Pass("sign_up"))
			breakVendor(fake)

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			refused := testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
			assert.Equal(t, botCheckUnavailableMessage, refused.Form.Value)
			retryAfter := retryAfterOf(t, err)
			assert.Equal(t, siteapi.NewOptInt32(10), retryAfter)
			nobodyHolds(t, env, string(form.Email))
		})
	}
}

// A 4xx from the vendor refuses the token, as a 200 with the same reason does: the visitor is told
// the check failed, not that the vendor is down.
func TestASignUpWhoseTokenTheVendorRefusesWithA4xxIsRefusedAsFailed(t *testing.T) {
	env, fake := guardedEnv(t)
	form := botCheckedSignUpForm(fake.Pass("sign_up"))
	fake.Rejecting(http.StatusBadRequest)

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, botCheckFailedMessage, refused.Form.Value)
	nobodyHolds(t, env, string(form.Email))
}

// With the vendor down, a request that asked it would be refused as unavailable.
func TestAProviderSignUpTakesNoBotCheck(t *testing.T) {
	signin := testhelper.NewFakeSignin(t)
	env, turnstile := guardedEnv(t, testhelper.WithSignin(signin), testhelper.WithFirstRunKeeping("users.yml"))
	turnstile.Down()
	dan := testhelper.SigninIdentity{Subject: "google-subject-of-dan", Email: "dan@example.com", EmailVerified: true, HostedDomain: "example.com", Name: "Dan"}
	params := peopleProviderReturn(t, env, signin, dan)

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/", landed.Location)
	made := userExists(t, env, dan.Email)
	assert.True(t, made)
}

func TestALoginTakesNoBotCheck(t *testing.T) {
	env, turnstile := guardedEnv(t)
	turnstile.Down()
	form := &siteapi.SiteLoginInput{Email: fixtures.OwnerJohnEmail, Password: fixtures.OwnerJohnPassword}

	result, err := env.SiteAnonymous(t).SiteAuthSessionCreate(t.Context(), form)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteLoginOutcomeSession, result.Response.Outcome)
}

func TestWithoutKeysASignUpIsNotChecked(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))
	form := botCheckedSignUpForm("")

	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	made := userExists(t, env, string(form.Email))
	assert.True(t, made)
}

func TestSiteAuthSignInProvidersListHandsThePageTheSiteKey(t *testing.T) {
	env, fake := guardedEnv(t)

	providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptString(fake.SiteKey), providers.TurnstileSiteKey)
}

func TestSiteAuthSignInProvidersListHandsThePageNoSiteKeyWithoutTheKeys(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

	providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

	require.NoError(t, err)
	assert.False(t, providers.TurnstileSiteKey.Set)
}

// The count is what an operator watches: each outcome is a label of its own, and a missing token is a refused one.
func TestTheBotCheckCountsTheOutcomeOfASignUp(t *testing.T) {
	passed := func(f *testhelper.FakeTurnstile) string { return f.Pass("sign_up") }

	for name, tc := range map[string]struct {
		token    func(*testhelper.FakeTurnstile) string
		outcome  string
		accepted bool
	}{
		"passed":   {passed, "passed", true},
		"forged":   {func(*testhelper.FakeTurnstile) string { return "forged" }, "refused", false},
		"no token": {func(*testhelper.FakeTurnstile) string { return "" }, "refused", false},
		"no answer": {func(f *testhelper.FakeTurnstile) string {
			f.Down()
			return passed(f)
		}, "unavailable", false},
	} {
		t.Run(name, func(t *testing.T) {
			metricstest.StartMetrics(t)
			env, fake := guardedEnv(t)
			form := botCheckedSignUpForm(tc.token(fake))

			_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

			accepted := err == nil
			assert.Equal(t, tc.accepted, accepted)
			scrape := metricstest.ScrapeMetrics(t)
			counted := scrape.Value(t, "bot_check_total", map[string]string{"request": "sign_up", "outcome": tc.outcome})
			assert.InDelta(t, 1, counted, 0)
		})
	}
}

func TestTheResendAndTheRecoveryWithAPassedBotCheckMailAndAreCounted(t *testing.T) {
	for name, guarded := range botCheckedMails {
		t.Run(name, func(t *testing.T) {
			metricstest.StartMetrics(t)
			env, fake := guardedEnv(t)
			token := siteapi.NewOptString(fake.Pass(guarded.action))

			err := guarded.send(t, env, guarded.email, token)

			require.NoError(t, err)
			mail := env.SystemMail.Messages()
			recipients := testhelper.MailRecipients(mail)
			assert.Equal(t, []string{guarded.email}, recipients)
			scrape := metricstest.ScrapeMetrics(t)
			counted := scrape.Value(t, "bot_check_total", map[string]string{"request": guarded.action, "outcome": "passed"})
			assert.InDelta(t, 1, counted, 0)
		})
	}
}

// A token made for another guarded request is refused as one made for a Sign-up is.
func TestTheResendAndTheRecoveryWhoseBotCheckFailsAreRefusedMailNothingAndAreCounted(t *testing.T) {
	for name, guarded := range botCheckedMails {
		for reason, token := range map[string]func(*testhelper.FakeTurnstile) string{
			"no token":     func(*testhelper.FakeTurnstile) string { return "" },
			"refused":      func(*testhelper.FakeTurnstile) string { return "forged-token" },
			"of a Sign-up": func(f *testhelper.FakeTurnstile) string { return f.Pass("sign_up") },
			"of the other": func(f *testhelper.FakeTurnstile) string { return f.Pass(otherBotCheckedAction[guarded.action]) },
			"wrong host":   func(f *testhelper.FakeTurnstile) string { return f.PassOnHost(guarded.action, "other.example") },
		} {
			t.Run(name+", "+reason, func(t *testing.T) {
				metricstest.StartMetrics(t)
				env, fake := guardedEnv(t)
				value := token(fake)

				err := guarded.send(t, env, guarded.email, siteapi.OptString{Value: value, Set: value != ""})

				refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				assert.Equal(t, botCheckFailedMessage, refused.Form.Value)
				mail := env.SystemMail.Messages()
				assert.Empty(t, mail)
				scrape := metricstest.ScrapeMetrics(t)
				counted := scrape.Value(t, "bot_check_total", map[string]string{"request": guarded.action, "outcome": "refused"})
				assert.InDelta(t, 1, counted, 0)
			})
		}
	}
}

// otherBotCheckedAction is the action of the other of botCheckedMails.
var otherBotCheckedAction = map[string]string{
	"verification_resend": "password_recovery",
	"password_recovery":   "verification_resend",
}

func TestTheResendAndTheRecoveryWhenTheVendorDoesNotAnswerAreRefusedWithRetryAfter(t *testing.T) {
	for name, guarded := range botCheckedMails {
		t.Run(name, func(t *testing.T) {
			env, fake := guardedEnv(t)
			token := siteapi.NewOptString(fake.Pass(guarded.action))
			fake.Down()

			err := guarded.send(t, env, guarded.email, token)

			refused := testhelper.SiteRefusal(t, err, http.StatusServiceUnavailable)
			assert.Equal(t, botCheckUnavailableMessage, refused.Form.Value)
			retryAfter := retryAfterOf(t, err)
			assert.Equal(t, siteapi.NewOptInt32(10), retryAfter)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

func TestWithoutKeysTheResendAndTheRecoveryAreNotChecked(t *testing.T) {
	for name, guarded := range botCheckedMails {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSaaS))

			err := guarded.send(t, env, guarded.email, siteapi.OptString{})

			require.NoError(t, err)
			mail := env.SystemMail.Messages()
			recipients := testhelper.MailRecipients(mail)
			assert.Equal(t, []string{guarded.email}, recipients)
		})
	}
}

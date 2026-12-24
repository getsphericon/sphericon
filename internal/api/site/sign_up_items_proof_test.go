package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/consentrecords"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// The Sign-up items of a Sign-up completed outside the Sign-up browser (ADR 0062): whoever proves
// the address answers them, whatever the person who filled the sign-up form answered.

const provingEmail = "grace@example.com"

var newsTicked = itemAnswer(fixtures.OperatorNewsKey, fixtures.OperatorNewsCurrentLabel, true)

// signUpEveryItemTicked signs a new person up with both boxes ticked, from a browser that is not
// kept, and returns the token of the verification mail.
func signUpEveryItemTicked(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	err := signUpAnswering(t, env, provingEmail, termsTicked, newsTicked)
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	return tokenFromEmail(t, body)
}

// resetLink asks for a reset link to the signed-up address and returns its token.
func resetLink(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	// test writes: the reset request only mails the link the caller follows
	err := env.SiteAnonymous(t).SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: provingEmail})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	return tokenFromEmail(t, body)
}

// completions is the two links that complete a Sign-up, each followed outside the Sign-up browser
// with a new password and the answers given there.
func completions() map[string]struct {
	source consentdecision.Source
	link   func(*testing.T, *testhelper.TestEnv) string
	follow func(*testing.T, *testhelper.TestEnv, string, ...siteapi.SiteSignupItemAnswer) error
} {
	type completion = struct {
		source consentdecision.Source
		link   func(*testing.T, *testhelper.TestEnv) string
		follow func(*testing.T, *testhelper.TestEnv, string, ...siteapi.SiteSignupItemAnswer) error
	}
	return map[string]completion{
		"verification link": {
			source: consentdecision.VerificationLink,
			link:   signUpEveryItemTicked,
			follow: func(t *testing.T, env *testhelper.TestEnv, token string, answers ...siteapi.SiteSignupItemAnswer) error {
				t.Helper()
				// test writes: following the link is the operation under test
				_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), &siteapi.SiteVerifyEmailInput{
					Token: token, Password: siteapi.NewOptString("proved-password-1"), SignupItems: answers,
				}, siteapi.SiteAuthEmailVerificationsCreateParams{})
				return err
			},
		},
		"password reset link": {
			source: consentdecision.PasswordReset,
			link: func(t *testing.T, env *testhelper.TestEnv) string {
				t.Helper()
				signUpEveryItemTicked(t, env)
				return resetLink(t, env)
			},
			follow: func(t *testing.T, env *testhelper.TestEnv, token string, answers ...siteapi.SiteSignupItemAnswer) error {
				t.Helper()
				// test writes: following the link is the operation under test
				return env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{
					Token: token, Password: "proved-password-1", SignupItems: answers,
				}, siteapi.SiteAuthPasswordUpdateParams{})
			},
		},
	}
}

// decidedBy is the User's current answers, each as its key, decision and source.
func decidedBy(t *testing.T, env *testhelper.TestEnv, userID int64) []string {
	t.Helper()
	records, err := testhelper.Module[*consentrecords.Module](env).Current(t.Context(), userID)
	require.NoError(t, err)
	return lo.Map(records, func(r consentrecords.Record, _ int) string {
		return r.Key + ": " + string(r.Decision) + " (" + string(r.Source) + ")"
	})
}

func TestTheAnswersGivenOutsideTheSignUpBrowserReplaceTheOnesGivenAtSignUp(t *testing.T) {
	for name, c := range completions() {
		for answering, answers := range map[string][]siteapi.SiteSignupItemAnswer{
			"the optional consent unticked": {termsTicked, newsUnticked},
			"the optional consent left out": {termsTicked},
		} {
			t.Run(name+", "+answering, func(t *testing.T) {
				env := testhelper.Setup(t)
				token := c.link(t, env)

				err := c.follow(t, env, token, answers...)
				require.NoError(t, err)

				grace := userByEmail(t, env, provingEmail)
				require.NotNil(t, grace.EmailVerifiedAt)
				from := " (" + string(c.source) + ")"
				decided := decidedBy(t, env, grace.ID)
				assert.Equal(t, []string{
					fixtures.ServiceTermsKey + ": accepted" + from,
					fixtures.OperatorNewsKey + ": declined" + from,
					fixtures.DataNoticeKey + ": shown" + from,
				}, decided)
				mailings, err := testhelper.Module[*consentrecords.Module](env).Mailings(t.Context(), grace.ID)
				require.NoError(t, err)
				assert.False(t, mailings[grace.ID].Accepted, "the operator's feed of Users reads no consent")
			})
		}
	}
}

func TestACompletionWithoutARequiredAcceptanceIsRefusedAndKeepsTheLink(t *testing.T) {
	for name, c := range completions() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := c.link(t, env)

			err := c.follow(t, env, token, newsUnticked, termsUnticked)

			problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, map[string]string{
				"signupItems[1].accepted": "accept the Terms of service to sign up",
			}, map[string]string(problem.Fields))
			grace := userByEmail(t, env, provingEmail)
			assert.Nil(t, grace.EmailVerifiedAt)
			err = c.follow(t, env, token, termsTicked)
			require.NoError(t, err, "the same link then works")
		})
	}
}

func TestAResetThatWouldCompleteASignUpWithoutAnswersAsksForTheItems(t *testing.T) {
	env := testhelper.Setup(t)
	signUpEveryItemTicked(t, env)
	token := resetLink(t, env)
	c := completions()["password reset link"]

	err := c.follow(t, env, token)

	testhelper.SiteRefusal(t, err, http.StatusPreconditionRequired)
	grace := userByEmail(t, env, provingEmail)
	assert.Nil(t, grace.EmailVerifiedAt)
	err = c.follow(t, env, token, termsTicked)
	require.NoError(t, err, "the same link then works")
	err = c.follow(t, env, token)
	testhelper.SiteRefusal(t, err, http.StatusBadRequest, "a used link answers as any link that does not stand")
}

func TestAResetInTheSignUpBrowserAsksNoItems(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteBrowser(t)
	// test writes: the sign-up makes the browser the Sign-up browser of its password
	_, err := browser.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: provingEmail, Password: siteapi.NewOptString(formPassword),
		SignupItems: []siteapi.SiteSignupItemAnswer{termsTicked, newsTicked},
	})
	require.NoError(t, err)
	token := resetLink(t, env)

	// test writes: following the link is the operation under test
	require.NoError(t, browser.SiteAuthPasswordUpdate(t.Context(),
		&siteapi.SiteResetPasswordInput{Token: token, Password: "proved-password-1"}, siteapi.SiteAuthPasswordUpdateParams{}))

	grace := userByEmail(t, env, provingEmail)
	require.NotNil(t, grace.EmailVerifiedAt)
	decided := decidedBy(t, env, grace.ID)
	assert.Contains(t, decided, fixtures.OperatorNewsKey+": accepted ("+string(consentdecision.SignUpForm)+")")
}

func TestTheVerificationLinkInTheSignUpBrowserAsksNoItems(t *testing.T) {
	env := testhelper.Setup(t)
	browser := env.SiteBrowser(t)
	// test writes: the sign-up makes the browser the Sign-up browser of its password
	_, err := browser.SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Grace Hopper", Email: provingEmail, Password: siteapi.NewOptString(formPassword),
		SignupItems: []siteapi.SiteSignupItemAnswer{termsTicked, newsTicked},
	})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)

	verifyIn(t, browser, tokenFromEmail(t, body), "")

	grace := userByEmail(t, env, provingEmail)
	decided := decidedBy(t, env, grace.ID)
	assert.Contains(t, decided, fixtures.OperatorNewsKey+": accepted ("+string(consentdecision.SignUpForm)+")")
}

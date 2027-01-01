package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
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
// the address answers them, whatever the person who filled the sign-up form answered. Ulla's address
// was signed up with every box ticked (fixtures/signup_consent_records.yml).

// signupCompletions are the two links that complete Ulla's Sign-up, each followed with a new password and
// the answers given, in a browser with the Sign-up browser cookie or without.
var signupCompletions = map[string]struct {
	source consentdecision.Source
	follow func(t *testing.T, env *testhelper.TestEnv, browser siteapi.OptString, answers []siteapi.SiteSignupItemAnswer) error
}{
	"the verification link": {consentdecision.VerificationLink, func(t *testing.T, env *testhelper.TestEnv, browser siteapi.OptString, answers []siteapi.SiteSignupItemAnswer) error {
		t.Helper()
		form := fakeVerifyEmailForm(gofakeit.New(1), signinVerifyToken(t, env, fixtures.SignetUnverifiedUllaID))
		form.SignupItems = answers
		// test writes: following the link is the operation under test
		_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{SIGNUPBROWSER: browser})
		return err
	}},
	"the password reset link": {consentdecision.PasswordReset, func(t *testing.T, env *testhelper.TestEnv, browser siteapi.OptString, answers []siteapi.SiteSignupItemAnswer) error {
		t.Helper()
		form := fakePasswordResetForm(gofakeit.New(1), signinResetToken(t, env, fixtures.SignetUnverifiedUllaID))
		form.SignupItems = answers
		// test writes: following the link is the operation under test
		return env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{SIGNUPBROWSER: browser})
	}},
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

// signupFormAnswers are Ulla's answers of the sign-up form.
var signupFormAnswers = []string{
	fixtures.ServiceTermsKey + ": accepted (" + string(consentdecision.SignUpForm) + ")",
	fixtures.OperatorNewsKey + ": accepted (" + string(consentdecision.SignUpForm) + ")",
	fixtures.DataNoticeKey + ": shown (" + string(consentdecision.SignUpForm) + ")",
}

func TestSignUpItemsAnsweredOutsideTheSignUpBrowserReplaceTheOnesOfTheForm(t *testing.T) {
	for name, completion := range signupCompletions {
		for answering, answers := range map[string][]siteapi.SiteSignupItemAnswer{
			"the optional consent unticked": {termsTicked, newsUnticked},
			"the optional consent left out": {termsTicked},
		} {
			t.Run(name+", "+answering, func(t *testing.T) {
				env := testhelper.Setup(t)

				err := completion.follow(t, env, siteapi.OptString{}, answers)

				require.NoError(t, err)
				ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
				assert.NotNil(t, ulla.EmailVerifiedAt)
				from := " (" + string(completion.source) + ")"
				decided := decidedBy(t, env, fixtures.SignetUnverifiedUllaID)
				assert.Equal(t, []string{
					fixtures.ServiceTermsKey + ": accepted" + from,
					fixtures.OperatorNewsKey + ": declined" + from,
					fixtures.DataNoticeKey + ": shown" + from,
				}, decided)
				mailings, err := testhelper.Module[*consentrecords.Module](env).Mailings(t.Context(), fixtures.SignetUnverifiedUllaID)
				require.NoError(t, err)
				assert.False(t, mailings[fixtures.SignetUnverifiedUllaID].Accepted, "the operator's feed of Users reads no consent")
			})
		}
	}
}

// The person who filled the form follows the link in the same browser: their answers and no question.
func TestSignUpItemsAreNotAskedInTheSignUpBrowser(t *testing.T) {
	for name, completion := range signupCompletions {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			browser := signinOwnBrowser(t, env, fixtures.SignetUnverifiedUllaID)

			err := completion.follow(t, env, browser, nil)

			require.NoError(t, err)
			ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
			assert.NotNil(t, ulla.EmailVerifiedAt)
			decided := decidedBy(t, env, fixtures.SignetUnverifiedUllaID)
			assert.Equal(t, signupFormAnswers, decided)
		})
	}
}

// Nothing changes, the password a link is bound to included, so the same link then works with the answers.
func TestSignUpItemsLeftUnansweredCompleteNothing(t *testing.T) {
	for name, refusal := range map[string]struct {
		link    string
		answers []siteapi.SiteSignupItemAnswer
		status  int
		fields  siteapi.SiteErrorFields
	}{
		"the required acceptance unticked at the verification link": {
			"the verification link", []siteapi.SiteSignupItemAnswer{newsUnticked, termsUnticked},
			http.StatusBadRequest, siteapi.SiteErrorFields{"signupItems[1].accepted": "tick this box to sign up"},
		},
		"the required acceptance unticked at the password reset link": {
			"the password reset link", []siteapi.SiteSignupItemAnswer{newsUnticked, termsUnticked},
			http.StatusBadRequest, siteapi.SiteErrorFields{"signupItems[1].accepted": "tick this box to sign up"},
		},
		// The page of a reset link learns only here that the address was never verified, and asks the items then.
		"no answers at the password reset link": {
			"the password reset link", nil, http.StatusPreconditionRequired, siteapi.SiteErrorFields{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)

			err := signupCompletions[refusal.link].follow(t, env, siteapi.OptString{}, refusal.answers)

			refused := testhelper.SiteRefusal(t, err, refusal.status)
			assert.Equal(t, refusal.fields, refused.Fields)
			ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
			assert.Nil(t, ulla.EmailVerifiedAt)
			assertSigninPassword(t, env, fixtures.SignetUnverifiedUllaID, fixtures.SignetUnverifiedUllaPassword)
			decided := decidedBy(t, env, fixtures.SignetUnverifiedUllaID)
			assert.Equal(t, signupFormAnswers, decided)
		})
	}
}

package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Who comes through a provider owes the Sign-up survey as who signs up with a password does
// (TestSubmittingTheAnswersMakesTheUserAndSignsThemIn): a new person of their own, on an Instance that asks.

func TestSigninANewPersonIsNotAskedWhenTheSurveyIsOff(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
	form := &siteapi.SiteSigninPendingSubmitInput{
		Token: signinPendingReference(t, env, fixtures.PendingSignupOpenID), SignupItems: testhelper.RequiredSignupAnswers(),
	}

	_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	require.NoError(t, err)
	visitor := userByEmail(t, env, fixtures.PendingSignupOpenEmail)
	assert.Nil(t, visitor.SignupSurveyDueAt)
}

// Who a Join domain admits joins its Workspace and is never asked, an invited one as well.
func TestSigninJoinsByTheDomain(t *testing.T) {
	for name, joiner := range map[string]struct {
		pendingID int64
		email     string
		signet    []string
	}{
		"a new person":                         {fixtures.PendingSignupJoinerID, fixtures.PendingSignupJoinerEmail, []string{}},
		"one invited to another Workspace too": {fixtures.PendingSignupInvitedJoinerID, fixtures.PendingSignupInvitedJoinerEmail, []string{"member"}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			form := &siteapi.SiteSigninPendingSubmitInput{
				Token: signinPendingReference(t, env, joiner.pendingID), SignupItems: testhelper.RequiredSignupAnswers(),
			}

			_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

			require.NoError(t, err)
			joined := userByEmail(t, env, joiner.email)
			assert.Nil(t, joined.SignupSurveyDueAt)
			globex := signinRolesIn(t, env, joined.ID, fixtures.GlobexID)
			assert.Equal(t, []string{"member"}, globex)
			signet := signinRolesIn(t, env, joined.ID, fixtures.SignetID)
			assert.Equal(t, joiner.signet, signet)
		})
	}
}

// Signing in changes nothing about the survey of a User there was already.
func TestSigninLinkingAProviderLeavesTheSurveyAsItWas(t *testing.T) {
	for name, person := range map[string]struct {
		userID int64
		email  string
		due    bool
	}{
		"not asked":  {fixtures.OutsiderOscarID, fixtures.OutsiderOscarEmail, false},
		"still owed": {fixtures.SurveyDueDanID, fixtures.SurveyDueDanEmail, true},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			who := testhelper.SigninIdentity{Subject: "google-subject-of-a-survey", Email: person.email, EmailVerified: true, HostedDomain: "example.com"}
			params := signinReturn(t, env, fake, "google", who)

			_, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			subjects := signinSubjectsOf(t, env, person.userID)
			require.Equal(t, []string{"google google-subject-of-a-survey"}, subjects)
			user := env.User(t, person.userID)
			assert.Equal(t, person.due, user.SignupSurveyDueAt != nil)
		})
	}
}

// Jo owed the survey of a password Sign-up until the verification link joined the Workspace of the domain.
func TestAPasswordSignUpAdmittedThroughAJoinDomainIsNeverAsked(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteVerifyEmailInput{Token: signinVerifyToken(t, env, fixtures.SignetUnverifiedJoID)}
	params := siteapi.SiteAuthEmailVerificationsCreateParams{SIGNUPBROWSER: signinOwnBrowser(t, env, fixtures.SignetUnverifiedJoID)}

	verified, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NilEntityID{Value: eid(fixtures.GlobexID)}, verified.Response.LandingWorkspaceID)
	jo := env.User(t, fixtures.SignetUnverifiedJoID)
	assert.Nil(t, jo.SignupSurveyDueAt)
}

// Acme holds acme.com as a Join domain and has the domain join switch off: the address admits Cass nowhere.
func TestAPasswordSignUpOnAJoinDomainSwitchedOffStillOwesTheSurvey(t *testing.T) {
	env := testhelper.Setup(t)
	form := &siteapi.SiteVerifyEmailInput{Token: signinVerifyToken(t, env, fixtures.SignetUnverifiedCassID)}
	params := siteapi.SiteAuthEmailVerificationsCreateParams{SIGNUPBROWSER: signinOwnBrowser(t, env, fixtures.SignetUnverifiedCassID)}

	verified, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NilEntityID{Null: true}, verified.Response.LandingWorkspaceID)
	cass := env.User(t, fixtures.SignetUnverifiedCassID)
	assert.NotNil(t, cass.EmailVerifiedAt)
	assert.NotNil(t, cass.SignupSurveyDueAt)
	memberships := signupMemberships(t, env, fixtures.SignetUnverifiedCassID)
	assert.Empty(t, memberships)
}

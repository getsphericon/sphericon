package site_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func surveySigninEnv(t *testing.T) (*testhelper.TestEnv, *testhelper.FakeSignin) {
	t.Helper()
	return signinEnv(t)
}

func TestSigninANewPersonOwesTheSurveyWhenTheInstanceAsksIt(t *testing.T) {
	env, fake := surveySigninEnv(t)

	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	due := surveyDue(t, env.SiteActor(t, newcomer.Email))
	assert.True(t, due)
}

func TestSigninANewPersonIsNotAskedWhenTheSurveyIsOff(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	setSignUpSwitch(t, env, true)

	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	due := surveyDue(t, env.SiteActor(t, newcomer.Email))
	assert.False(t, due)
}

func TestSigninTheSecondSignInOfTheSamePersonKeepsTheSurveyDue(t *testing.T) {
	env, fake := surveySigninEnv(t)
	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	due := surveyDue(t, env.SiteActor(t, newcomer.Email))
	assert.True(t, due)
}

func TestSigninANewPersonWhoAcceptsAnInvitationIsNeverAsked(t *testing.T) {
	env, fake := surveySigninEnv(t)
	token := fixtures.InvitationAcmeNinaToken

	signInToAccept(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	due := surveyDue(t, env.SiteActor(t, newcomer.Email))
	assert.False(t, due)
}

func TestSigninLinkingAProviderToAnExistingUserDoesNotAskTheSurvey(t *testing.T) {
	env, fake := surveySigninEnv(t)
	oscar := testhelper.SigninIdentity{Subject: "google-subject-of-oscar", Email: fixtures.OutsiderOscarEmail, EmailVerified: true, HostedDomain: "nowhere.test"}

	signInWith(t, fake, env.NewRedirectBrowser(t), oscar, "")

	due := surveyDue(t, env.SiteActor(t, fixtures.OutsiderOscarEmail))
	assert.False(t, due)
}

func TestSigninANewPersonAdmittedThroughAJoinDomainIsNeverAsked(t *testing.T) {
	env, fake := surveySigninEnv(t)
	enableAcmeJoin(t, env)
	colleague := testhelper.SigninIdentity{Subject: "google-subject-of-colleague", Email: "colleague@acme.com", EmailVerified: true, HostedDomain: "acme.com"}

	signInWith(t, fake, env.NewRedirectBrowser(t), colleague, "")

	due := surveyDue(t, env.SiteActor(t, colleague.Email))
	assert.False(t, due)
}

func TestAPasswordSignUpAdmittedThroughAJoinDomainIsNeverAsked(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	joiner := signUp(t, env, "newbie@acme.com")

	due := surveyDue(t, joiner.client)
	assert.False(t, due)
}

func TestAPasswordSignUpOnAJoinDomainWithTheSwitchOffStaysDue(t *testing.T) {
	env := testhelper.Setup(t)

	outsider := signUp(t, env, "newbie@acme.com")

	due := surveyDue(t, outsider.client)
	assert.True(t, due)
}

package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A closed sign-up still admits a Sign-in provider's address on a verified Join domain whose
// Workspace has Domain join on, and refuses every other new address (ADR 0237).

func closedGitHubEnv(t *testing.T) (*testhelper.TestEnv, *testhelper.FakeSignin) {
	t.Helper()
	env, fake := githubEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	return env, fake
}

func TestAClosedInstanceAdmitsAProviderAddressOnAJoinDomainIntoThatWorkspace(t *testing.T) {
	env, fake := closedGitHubEnv(t)
	enableAcmeJoin(t, env)

	signInWithGitHub(t, fake, env.NewRedirectBrowser(t), colleague)

	requireDomainJoined(t, env, colleague.Email)
}

func TestAClosedInstanceRefusesAProviderAddressOutsideEveryJoinDomain(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	reason := refusalCode(t, resp, "/login")
	assert.Equal(t, signinprovider.ReasonSignupClosed, reason)
	exists := userExists(t, env, newcomer.Email)
	assert.False(t, exists)
}

func TestAClosedInstanceRefusesAJoinDomainAddressWhileDomainJoinIsOff(t *testing.T) {
	env, fake := closedGitHubEnv(t)

	resp := signInWithGitHub(t, fake, env.NewRedirectBrowser(t), colleague)

	reason := refusalCode(t, resp, "/login")
	assert.Equal(t, signinprovider.ReasonSignupClosed, reason)
	exists := userExists(t, env, colleague.Email)
	assert.False(t, exists)
}

func TestAnOpenInstanceStillCreatesAProviderUserOutsideEveryJoinDomain(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	setSignUpSwitch(t, env, true)

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	exists := userExists(t, env, newcomer.Email)
	assert.True(t, exists)
}

func TestAClosedInstanceStillSignsInAndLinksExistingUsers(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	b := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, b, samIdentity, "")

	require.Equal(t, http.StatusFound, resp.StatusCode)
	assert.Contains(t, resp.Header.Get("Location"), "/login/second-factor", "the Linked identity of an existing User signs in")
}

func TestAPendingSignUpCompletedAfterTheSwitchClosedIsRefusedUnlessAJoinDomainAdmitsIt(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	setSignUpSwitch(t, env, true)
	withSignupItems(t, env)
	b := env.NewRedirectBrowser(t)
	token := pendingToken(t, signInWith(t, fake, b, newcomer, ""))
	setSignUpSwitch(t, env, false)

	resp := submitPending(t, b, token, termsTicked, newsUnticked)

	require.Equal(t, http.StatusForbidden, resp.StatusCode, resp.Body)
	exists := userExists(t, env, newcomer.Email)
	assert.False(t, exists)
}

func TestAPendingSignUpOfAJoinDomainAddressCompletesOnAClosedInstance(t *testing.T) {
	env, fake := githubEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	setSignUpSwitch(t, env, true)
	withSignupItems(t, env)
	enableAcmeJoin(t, env)
	b := env.NewRedirectBrowser(t)
	token := pendingToken(t, signInWithGitHub(t, fake, b, colleague))
	setSignUpSwitch(t, env, false)

	resp := submitPending(t, b, token, termsTicked, newsUnticked)

	require.Equal(t, http.StatusNoContent, resp.StatusCode, resp.Body)
	requireDomainJoined(t, env, colleague.Email)
}

func TestAClosedInstanceRefusesAProviderAddressOnAJoinDomainThatIsNotVerified(t *testing.T) {
	env, fake := closedGitHubEnv(t)
	enableAcmeJoin(t, env)
	euColleague := testhelper.SigninIdentity{Subject: "771205", Login: "eu", Email: "eu@" + fixtures.JoinDomainPendingDomain, EmailVerified: true, Name: "Eu Colleague"}

	resp := signInWithGitHub(t, fake, env.NewRedirectBrowser(t), euColleague)

	reason := refusalCode(t, resp, "/login")
	assert.Equal(t, signinprovider.ReasonSignupClosed, reason)
	exists := userExists(t, env, euColleague.Email)
	assert.False(t, exists)
}

func TestAClosedInstanceCreatesTheUserOfAProviderSigninThatAcceptsAnInvitation(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	token := inviteAdminToAcme(t, env, newcomer.Email)
	b := env.NewRedirectBrowser(t)

	resp := signInToAccept(t, fake, b, newcomer, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
	role := acmeRoleOf(t, env, newcomer.Email)
	assert.Equal(t, "admin", role)
}

package site_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// signUpFromNoLink signs email up from the plain form.
func signUpFromNoLink(t *testing.T, env *testhelper.TestEnv, email string) {
	t.Helper()
	// test writes: the sign-up is the operation under test: every caller asserts who is a member afterwards
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Link Joiner", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
}

// resetPasswordOf asks for a reset link for email and returns what setting a password by it answers.
func resetPasswordOf(t *testing.T, env *testhelper.TestEnv, email string) error {
	t.Helper()
	pub := env.SiteAnonymous(t)
	// test writes: asking for the reset is part of the operation under test
	require.NoError(t, pub.SiteAuthPasswordResetsCreate(t.Context(), &siteapi.SiteForgotPasswordInput{Email: siteapi.EmailAddress(email)}))
	_, body := lastSystemEmail(t, env)
	// test writes: following the reset link is the operation under test
	return pub.SiteAuthPasswordUpdate(t.Context(), &siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "reset-password-1", SignupItems: testhelper.RequiredSignupAnswers()}, siteapi.SiteAuthPasswordUpdateParams{})
}

func closedWithVerification(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = true }))
}

func TestARepeatedSignUpWithoutAJoinLinkReplacesTheLinkAnEarlierOneCameFrom(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	const email = "newbie@example.com"
	err := joinSignUp(t, env, fixtures.JoinLinkAcmeToken, email)
	require.NoError(t, err)
	clock.Advance(time.Hour)
	signUpFromNoLink(t, env, email)

	joiner := verifyJoiner(t, env)

	members := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), email)
	assert.Empty(t, members)
	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
}

func TestAPasswordResetThatCompletesASignUpJoinsByNoJoinLink(t *testing.T) {
	env := testhelper.Setup(t)
	const email = "newbie@example.com"
	err := joinSignUp(t, env, fixtures.JoinLinkAcmeToken, email)
	require.NoError(t, err)

	err = resetPasswordOf(t, env, email)
	require.NoError(t, err)

	members := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), email)
	assert.Empty(t, members)
	names := workspaceNamesOf(t, env, email)
	assert.Equal(t, []string{"Personal"}, names)
}

func TestOnAClosedInstanceAPasswordResetDoesNotCompleteASignUpOnlyAJoinLinkLetIn(t *testing.T) {
	env := closedWithVerification(t)
	const email = "newbie@example.com"
	err := joinSignUp(t, env, fixtures.JoinLinkAcmeToken, email)
	require.NoError(t, err)

	err = resetPasswordOf(t, env, email)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	verified, err := env.Unscoped.User.Query().Where(entuser.Email(email), entuser.EmailVerifiedAtNotNil()).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, verified)
}

func TestAProviderTakeOverWithoutAJoinLinkDropsTheOneTheSignUpCameFrom(t *testing.T) {
	env, fake := signinEnv(t)
	err := joinSignUp(t, env, fixtures.JoinLinkAcmeToken, newcomer.Email)
	require.NoError(t, err)

	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	members := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email)
	assert.Empty(t, members)
	names := workspaceNamesOf(t, env, newcomer.Email)
	assert.Equal(t, []string{"Personal"}, names)
}

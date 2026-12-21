package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

const signinGitHubStartPath = "/site/sign-in-providers/github/authorization"

// octo is a GitHub account whose primary email GitHub verified.
var octo = testhelper.SigninIdentity{Subject: "583231", Login: "octo", Name: "Octo Cat", Email: "octo@corp.test", EmailVerified: true}

func githubEnv(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.FakeSignin) {
	t.Helper()
	fake := testhelper.NewFakeSignin(t)
	return testhelper.Setup(t, append([]testhelper.Option{testhelper.WithSigninGitHub(fake)}, opts...)...), fake
}

// signInGitHubHolding is the round trip through GitHub, answered by the callback itself: for a new
// person of the fixture Instance the redirect to the pending sign-up.
func signInGitHubHolding(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity) testhelper.Reply {
	t.Helper()
	resp := b.Get(t, signinGitHubStartPath)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return b.Get(t, fake.Authorize(t, resp.Header.Get("Location"), who))
}

// signInWithGitHub is signInGitHubHolding for a person who answers the pending sign-up.
func signInWithGitHub(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity) testhelper.Reply {
	t.Helper()
	return b.AnswerPending(t, signInGitHubHolding(t, fake, b, who))
}

func TestSigninGitHubANewPersonIsSignedUpFromTheirPrimaryVerifiedEmail(t *testing.T) {
	env, fake := githubEnv(t)
	b := env.NewRedirectBrowser(t)
	before := env.SystemMail.Messages()

	resp := signInWithGitHub(t, fake, b, octo)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(octo.Email))).Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, u.EmailVerifiedAt)
	assert.Equal(t, "Octo Cat", u.Name)
	assert.Empty(t, u.PasswordHash)
	after := env.SystemMail.Messages()
	assert.Equal(t, before, after, "no mail is sent")
	identity, err := env.DB.UserIdentity.Query().Where(useridentity.Provider("github"), useridentity.Subject(octo.Subject)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, u.ID, identity.UserID)
}

func TestSigninGitHubAnAccountWithoutANameUsesItsLogin(t *testing.T) {
	env, fake := githubEnv(t)
	who := octo
	who.Name = ""

	signInWithGitHub(t, fake, env.NewRedirectBrowser(t), who)

	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(octo.Email))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "octo", u.Name)
}

func TestSigninGitHubTheSamePersonSignsInAgainBySubject(t *testing.T) {
	env, fake := githubEnv(t)
	signInWithGitHub(t, fake, env.NewRedirectBrowser(t), octo)
	moved := octo
	moved.Email = "octo.new@corp.test"
	again := env.NewRedirectBrowser(t)

	resp := signInWithGitHub(t, fake, again, moved)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, again)
	assert.Equal(t, http.StatusOK, status)
	exists, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(moved.Email))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "no second account was made for the new address")
}

func TestSigninGitHubRefusesWhenThereIsNoVerifiedPrimaryEmail(t *testing.T) {
	cases := map[string]testhelper.SigninIdentity{
		"an unverified primary email": {Subject: "1", Login: "a", Email: "a@corp.test", EmailVerified: false},
		"only a verified secondary email": {
			Subject: "2", Login: "b", Email: "b@corp.test", EmailVerified: false,
			OtherEmails: []testhelper.SigninEmail{{Email: "b2@corp.test", Verified: true}},
		},
		"no email at all": {Subject: "3", Login: "c"},
	}
	for name, who := range cases {
		t.Run(name, func(t *testing.T) {
			env, fake := githubEnv(t)
			b := env.NewRedirectBrowser(t)

			resp := signInWithGitHub(t, fake, b, who)

			code := refusalCode(t, resp, loginErrorPath)
			assert.Equal(t, signinreason.EmailUnverified, code)
			status := meStatus(t, b)
			assert.Equal(t, http.StatusUnauthorized, status)
		})
	}
}

// GitHub pages an account's emails: the primary one is found past the first page.
func TestSigninGitHubFindsThePrimaryEmailOnALaterPage(t *testing.T) {
	env, fake := githubEnv(t)
	who := octo
	for i := range 40 {
		who.OtherEmails = append(who.OtherEmails, testhelper.SigninEmail{Email: fmt.Sprintf("octo%d@corp.test", i), Verified: true})
	}

	signInWithGitHub(t, fake, env.NewRedirectBrowser(t), who)

	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(octo.Email))).Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, u.EmailVerifiedAt)
}

func TestSigninGitHubTrustsAnyDomainUnlikeGoogle(t *testing.T) {
	env, fake := githubEnv(t)

	resp := signInWithGitHub(t, fake, env.NewRedirectBrowser(t), octo)

	assert.Equal(t, "/", resp.Header.Get("Location"), "a verified non-Gmail address with no hd is accepted from GitHub")
}

func TestSigninGitHubADeniedConsentLandsOnLoginWithAnError(t *testing.T) {
	env, fake := githubEnv(t)
	b := env.NewRedirectBrowser(t)
	resp := b.Get(t, signinGitHubStartPath)

	denied := b.Get(t, fake.Deny(t, resp.Header.Get("Location")))

	code := refusalCode(t, denied, loginErrorPath)
	assert.Equal(t, signinreason.Denied, code)
}

func TestSigninGitHubANewPersonGetsAnAccountOnASelfHostedInstanceWhoseSignUpIsOpen(t *testing.T) {
	env, fake := githubEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())

	resp := signInWithGitHub(t, fake, env.NewRedirectBrowser(t), octo)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	spaces, err := env.SiteActor(t, octo.Email).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	assert.Equal(t, []string{users.FirstWorkspaceName}, names)
}

func TestSigninProvidersListsBothWhenBothAreConfigured(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env := testhelper.Setup(t, testhelper.WithSignin(fake), testhelper.WithSigninGitHub(fake))

	listed := env.NewRedirectBrowser(t).Get(t, "/site/sign-in-providers")

	assert.JSONEq(t, `{"items":[{"name":"google","displayName":"Google"},{"name":"github","displayName":"GitHub"}],"signUpOpen":true}`, listed.Body)
}

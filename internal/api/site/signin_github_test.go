package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/testhelper"
)

const signinGitHubStartPath = "/ui/sign-in-providers/github/authorization"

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

// octo is a GitHub account whose primary email GitHub verified: a verified address of any domain is taken
// from GitHub, with none of the hosted domains Google's must have.
var octo = testhelper.SigninIdentity{Subject: "583231", Login: "octo", Name: "Octo Cat", Email: "octo@corp.test", EmailVerified: true}

func TestSigninGitHubHoldsANewPersonWithTheirPrimaryVerifiedEmail(t *testing.T) {
	paged := octo
	for i := range 40 {
		paged.OtherEmails = append(paged.OtherEmails, testhelper.SigninEmail{Email: fmt.Sprintf("octo%d@corp.test", i), Verified: true})
	}
	for name, who := range map[string]testhelper.SigninIdentity{
		"of one address": octo,
		// GitHub pages an account's emails: the primary one is found past the first page.
		"of more addresses than a page lists": paged,
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := githubEnv(t)
			params := signinReturn(t, env, fake, "github", who)

			held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, held.Location)
			assert.Equal(t, signinPendingPage, landing.Path)
			pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
			require.NoError(t, err)
			assert.Equal(t, "github", pending.Provider)
			assert.Equal(t, octo.Subject, pending.Subject)
			assert.Equal(t, octo.Email, pending.Email.String())
			assert.Equal(t, "Octo Cat", pending.Name)
			assert.Empty(t, env.SystemMail.Messages(), "an address that grants nothing needs no mailed link")
		})
	}
}

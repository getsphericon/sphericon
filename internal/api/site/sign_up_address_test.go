package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/authattempt"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The address check of ADR 0117 guards a password Sign-up (ADR 0237): a disposable address and a
// domain without mail are refused as field errors on the email, in both settings of email
// verification, before the mail budget is taken.

// addressCheckEnv is an Instance whose DNS says: gone.test does not exist, slow.test times out.
func addressCheckEnv(t *testing.T, verification bool) *testhelper.TestEnv {
	t.Helper()
	dns := testhelper.NewMailExchangers(nil)
	dns.Missing("gone.test")
	dns.Fail("slow.test")
	return testhelper.Setup(t, testhelper.WithMailResolver(dns),
		testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = verification }))
}

// Each refusal says its own thing. The refused address has spent no mail: its first valid Sign-up is not
// made to wait.
func TestSignUpRefusesAnAddressWithNoMailboxOfItsOwn(t *testing.T) {
	for _, verification := range []bool{true, false} {
		for name, address := range map[string]struct{ email, message string }{
			"a disposable domain": {"ada@mailinator.com", "disposable email addresses cannot be used to sign up: use an address you keep"},
			"no MX, no address":   {"ada@gone.test", "the domain of this email address does not accept mail; check the address for a typo or use another one"},
		} {
			t.Run(fmt.Sprintf("%s, verification %t", name, verification), func(t *testing.T) {
				env := addressCheckEnv(t, verification)
				form := fakeSignUpForm(gofakeit.New(1))
				form.Email = siteapi.EmailAddress(address.email)

				_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

				refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				assert.Equal(t, siteapi.SiteErrorFields{"email": address.message}, refused.Fields)
				assert.Empty(t, env.SystemMail.Messages(), "a refused address gets no mail")
				made := signupUserIDs(t, env, address.email)
				assert.Empty(t, made)
				attempts, err := env.DB.AuthAttempt.Query().Where(authattempt.Email(address.email)).IDs(t.Context())
				require.NoError(t, err)
				assert.Empty(t, attempts)
			})
		}
	}
}

func TestSignUpTakesAnAddressThatMayHaveAMailbox(t *testing.T) {
	for _, verification := range []bool{true, false} {
		for name, email := range map[string]string{
			"whose lookup times out":     "ada@slow.test",
			"whose local part is a role": "admin@example.com",
		} {
			t.Run(fmt.Sprintf("%s, verification %t", name, verification), func(t *testing.T) {
				env := addressCheckEnv(t, verification)
				form := fakeSignUpForm(gofakeit.New(1))
				form.Email = siteapi.EmailAddress(email)

				_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), form)

				require.NoError(t, err)
				made := userByEmail(t, env, email)
				assert.Equal(t, verification, made.EmailVerifiedAt == nil)
			})
		}
	}
}

// The address check guards a password Sign-up only: a Sign-in provider proved the address (ADR 0237), so
// the person goes on to the Sign-up items like any other.
func TestSignUpThroughAProviderTakesADisposableAddress(t *testing.T) {
	env, fake := signinEnv(t)
	dan := testhelper.SigninIdentity{Subject: "google-subject-of-dan", Email: "dan@mailinator.com", EmailVerified: true, HostedDomain: "mailinator.com", Name: "Dan"}
	params := signinReturn(t, env, fake, "google", dan)

	held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, held.Location)
	assert.Equal(t, signinPendingPage, landing.Path)
	pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
	require.NoError(t, err)
	assert.Equal(t, dan.Email, pending.Email.String())
}

// The answers meet the address check no more than the provider's return does.
func TestSubmittingTheAnswersTakesADisposableAddress(t *testing.T) {
	env := addressCheckEnv(t, true)
	form := &siteapi.SiteSigninPendingSubmitInput{
		Token: signinPendingReference(t, env, fixtures.PendingSignupDisposableID), SignupItems: testhelper.RequiredSignupAnswers(),
	}

	accepted, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	require.NoError(t, err)
	dot := userByEmail(t, env, "dot@mailinator.com")
	assert.NotNil(t, dot.EmailVerifiedAt)
	assert.NotNil(t, dot.EmailProvenAt)
	session := signinSessionOf(t, env, accepted.SetCookie)
	assert.Equal(t, dot.ID, session.UserID)
}

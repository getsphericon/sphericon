package site_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

// The address check of ADR 0117 guards a password Sign-up (ADR 0237): a disposable address and a
// domain without mail are refused as field errors on the email, in both settings of email
// verification, before the mail budget is taken.

// addressCheckEnv is an Instance whose DNS says: gone.test does not exist, slow.test times out.
func addressCheckEnv(t *testing.T, verification bool) (*testhelper.TestEnv, *testhelper.MailExchangers) {
	t.Helper()
	dns := testhelper.NewMailExchangers(nil)
	dns.Missing("gone.test")
	dns.Fail("slow.test")
	env := testhelper.Setup(t, testhelper.WithMailResolver(dns),
		testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = verification }))
	return env, dns
}

func TestSigningUpWithADisposableOrMaillessAddressIsRefusedOnTheEmail(t *testing.T) {
	for _, verification := range []bool{true, false} {
		for name, email := range map[string]string{
			"a disposable domain": "ada@mailinator.com",
			"no MX, no address":   "ada@gone.test",
		} {
			t.Run(fmt.Sprintf("%s, verification %t", name, verification), func(t *testing.T) {
				env, _ := addressCheckEnv(t, verification)

				err := trySignUpWithPassword(t, env, "Ada Lovelace", email, formPassword)

				problem := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
				details := map[string]string(problem.Fields)
				require.Contains(t, details, "email")
				assert.NotContains(t, details, "name")
				assert.Empty(t, env.SystemMail.Messages(), "a refused address gets no mail")
				created := userExists(t, env, email)
				assert.False(t, created)
			})
		}
	}
}

func TestTheTwoRefusalsOfTheAddressCheckSayDifferentThings(t *testing.T) {
	env, _ := addressCheckEnv(t, true)

	disposable := testhelper.SiteRefusal(t, trySignUpWithPassword(t, env, "Ada", "ada@mailinator.com", formPassword), http.StatusBadRequest)
	maillessRefusal := testhelper.SiteRefusal(t, trySignUpWithPassword(t, env, "Ada", "ada@gone.test", formPassword), http.StatusBadRequest)

	assert.NotEqual(t, map[string]string(disposable.Fields)["email"], map[string]string(maillessRefusal.Fields)["email"])
}

func TestAnAddressWhoseLookupTimesOutOrWhoseLocalPartIsARoleSignsUp(t *testing.T) {
	for _, verification := range []bool{true, false} {
		t.Run(fmt.Sprintf("verification %t", verification), func(t *testing.T) {
			env, _ := addressCheckEnv(t, verification)

			signUpWithPassword(t, env, "Ada Lovelace", "ada@slow.test", formPassword)
			signUpWithPassword(t, env, "Admin", "admin@example.com", formPassword)

			adaCreated := userExists(t, env, "ada@slow.test")
			adminCreated := userExists(t, env, "admin@example.com")
			assert.True(t, adaCreated)
			assert.True(t, adminCreated)
		})
	}
}

func TestARefusedAddressSpendsNoVerificationBudget(t *testing.T) {
	env, dns := addressCheckEnv(t, true)
	refusal := trySignUpWithPassword(t, env, "Ada", "ada@gone.test", formPassword)
	testhelper.SiteRefusal(t, refusal, http.StatusBadRequest)

	dns.Serve("gone.test", "mx.gone.test")
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Ada", Email: "ada@gone.test", Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})

	require.NoError(t, err, "the first request of the address is not made to wait")
	assert.Equal(t, []noticeHeader{{"ada@gone.test", "Verify your Sphericon email"}}, noticeHeaders(env.SystemMail.Messages()))
}

// The address check guards a password Sign-up only: a Sign-in provider proved the address (ADR 0237).
func TestAProviderSignUpWithADisposableDomainAddressIsNotRefused(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)
	who := testhelper.SigninIdentity{Subject: "google-subject-of-dan", Email: "dan@mailinator.com", EmailVerified: true, HostedDomain: "mailinator.com", Name: "Dan"}

	resp := signInWith(t, fake, b, who, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	created, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(who.Email))).Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, created.EmailVerifiedAt)
}

package site_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

const signinStartPath = "/ui/sign-in-providers/google/authorization"

// newcomer is a person with a Gmail address Google vouches for, who has no account yet.
var newcomer = testhelper.SigninIdentity{Subject: "google-subject-of-nina", Email: "nina@gmail.com", EmailVerified: true, Name: "Nina"}

func signinEnv(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.FakeSignin) {
	t.Helper()
	fake := testhelper.NewFakeSignin(t)
	return testhelper.Setup(t, append([]testhelper.Option{testhelper.WithSignin(fake)}, opts...)...), fake
}

// signinEnvOnClock is signinEnv on a clock the test owns, for the code a Second factor asks for.
func signinEnvOnClock(t *testing.T, opts ...testhelper.Option) (*testhelper.TestEnv, *testhelper.FakeSignin, *testhelper.Clock) {
	t.Helper()
	c := testhelper.NewClock(time.Now())
	env, fake := signinEnv(t, append([]testhelper.Option{testhelper.WithClock(c.Now)}, opts...)...)
	return env, fake, c
}

// startSignin is the first hop: the browser asks `start` and is sent to the provider.
func startSignin(t *testing.T, b *testhelper.RedirectBrowser, returnTo string) string {
	t.Helper()
	target := signinStartPath
	if returnTo != "" {
		target += "?" + url.Values{"return_to": {returnTo}}.Encode()
	}
	resp := b.Get(t, target)
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return resp.Header.Get("Location")
}

// signInHolding runs the whole round trip for who and returns the callback's own answer: for a new
// person of the fixture Instance, which asks Sign-up items, the redirect to the pending sign-up.
func signInHolding(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity, returnTo string) testhelper.Reply {
	t.Helper()
	authURL := startSignin(t, b, returnTo)
	return b.Get(t, fake.Authorize(t, authURL, who))
}

// signInWith is signInHolding for a person who answers the screen of a pending sign-up, as the
// required acceptance asks: the answer is the redirect the callback gives when nothing is asked.
func signInWith(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity, returnTo string) testhelper.Reply {
	t.Helper()
	return b.AnswerPending(t, signInHolding(t, fake, b, who, returnTo))
}

// refusalCode is the Reason in the `error` of the page (the login page, or the settings page
// for a link flow) a refused callback lands on.
func refusalCode(t *testing.T, resp testhelper.Reply, page string) signinreason.Reason {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, page, u.Path)
	return signinreason.Reason(u.Query().Get("error"))
}

// meStatus is what /ui/me answers the browser: 200 when its session is live.
func meStatus(t *testing.T, b *testhelper.RedirectBrowser) int {
	t.Helper()
	return b.Get(t, "/ui/me").StatusCode
}

// samIdentity is Sam, whose account has a Linked identity and an enrolled Second factor.
var samIdentity = testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject}

// challengeOf is the login challenge the callback put on the second-factor page's address.
func challengeOf(t *testing.T, resp testhelper.Reply) string {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "/sign-in/second-factor", u.Path)
	require.Empty(t, u.Query().Get("error"))
	challenge := u.Query().Get("challenge")
	require.NotEmpty(t, challenge)
	return challenge
}

func secondStepStatus(t *testing.T, env *testhelper.TestEnv, challenge, code string) *httptest.ResponseRecorder {
	t.Helper()
	return sendWithSession(t, env, http.MethodPost, secondStepPath, "",
		testhelper.JSONOf(t, &siteapi.SiteLoginSecondFactorInput{Challenge: challenge, Code: code}))
}

// samTOTP is the authenticator app's current code for SecondFactorSam, on the env's clock.
func samTOTP(t *testing.T, clock *testhelper.Clock) string {
	t.Helper()
	c, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, clock.Now())
	require.NoError(t, err)
	return c
}

// maryElsewhere is Mary's Linked identity, whose email at the provider is another one and not verified.
var maryElsewhere = testhelper.SigninIdentity{Subject: fixtures.MaryGoogleIdentitySubject, Email: "mary@elsewhere.test"}

// The flow lives in a cookie no script reads, sent to the provider routes alone; Lax, since the provider's
// redirect back comes from another site.
func TestSigninStartSendsTheBrowserToTheProviderWithTheFlowInACookie(t *testing.T) {
	env, fake := signinEnv(t)
	params := siteapi.SiteAuthSignInProviderAuthorizationGetParams{
		Provider: "google", ReturnTo: siteapi.NewOptString("/w/abc/contacts?tab=1"),
		Invitation: siteapi.NewOptString("an-invitation"), Join: siteapi.NewOptString("a-join-link"),
	}

	started, err := env.SiteAnonymous(t).SiteAuthSignInProviderAuthorizationGet(t.Context(), params)

	require.NoError(t, err)
	provider, err := url.Parse(started.Location)
	require.NoError(t, err)
	assert.Equal(t, fake.Endpoints().AuthURL, provider.Scheme+"://"+provider.Host+provider.Path)
	cookie := signinCookieOf(t, started.SetCookie)
	assert.Equal(t, "SIGNIN", cookie.Name)
	assert.True(t, cookie.HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	assert.Equal(t, "/ui/sign-in-providers", cookie.Path)
	assert.Equal(t, 10*60, cookie.MaxAge)
	flow, err := testhelper.Module[*signinprovider.Providers](env).OpenFlow(cookie.Value, "google")
	require.NoError(t, err)
	assert.Equal(t, provider.Query().Get("state"), flow.State)
	assert.Equal(t, "/w/abc/contacts?tab=1", flow.ReturnTo)
	assert.Equal(t, "an-invitation", flow.Invitation)
	assert.Equal(t, "a-join-link", flow.JoinLink)
}

func TestSigninStartIgnoresAReturnAddressOutsideTheApp(t *testing.T) {
	env, _ := signinEnv(t)
	for name, target := range map[string]string{
		"another site":                  "https://evil.test/steal",
		"another site without a scheme": "//evil.test",
		"a backslash browsers mend":     `/\evil.test`,
		"a script":                      "javascript:alert(1)",
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteAuthSignInProviderAuthorizationGetParams{Provider: "google", ReturnTo: siteapi.NewOptString(target)}

			started, err := env.SiteAnonymous(t).SiteAuthSignInProviderAuthorizationGet(t.Context(), params)

			require.NoError(t, err)
			flow, err := testhelper.Module[*signinprovider.Providers](env).OpenFlow(signinCookieOf(t, started.SetCookie).Value, "google")
			require.NoError(t, err)
			assert.Empty(t, flow.ReturnTo)
		})
	}
}

func TestSigninStartKnowsOnlyTheProvidersTheInstanceEnabled(t *testing.T) {
	for name, instance := range map[string]struct {
		opts     []testhelper.Option
		provider string
	}{
		"another provider than the one configured": {[]testhelper.Option{testhelper.WithSignin(testhelper.NewFakeSignin(t))}, "gitlab"},
		"no provider configured":                   {nil, "google"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, instance.opts...)

			_, err := env.SiteAnonymous(t).SiteAuthSignInProviderAuthorizationGet(t.Context(), siteapi.SiteAuthSignInProviderAuthorizationGetParams{Provider: instance.provider})

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
	}
}

func TestSigninProvidersAreListedWhenConfigured(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	google, github := siteapi.SiteSigninProvider{Name: "google", DisplayName: "Google"}, siteapi.SiteSigninProvider{Name: "github", DisplayName: "GitHub"}
	for name, instance := range map[string]struct {
		opts   []testhelper.Option
		listed []siteapi.SiteSigninProvider
	}{
		"none": {nil, []siteapi.SiteSigninProvider{}},
		"one":  {[]testhelper.Option{testhelper.WithSignin(fake)}, []siteapi.SiteSigninProvider{google}},
		"both": {[]testhelper.Option{testhelper.WithSignin(fake), testhelper.WithSigninGitHub(fake)}, []siteapi.SiteSigninProvider{google, github}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, instance.opts...)

			providers, err := env.SiteAnonymous(t).SiteAuthSignInProvidersList(t.Context())

			require.NoError(t, err)
			assert.Equal(t, &siteapi.SiteSigninProviders{Items: instance.listed, SignUpOpen: true}, providers)
		})
	}
}

// An Instance with no Sign-up items makes the User at the callback. A visitor sees the same as one whose
// address had an account already (TestSigninLinksTheVerifiedUserOfTheAddress): the page the flow began from
// and a session.
func TestSigninMakesANewPersonAVerifiedUserWithNoMailAndNoPassword(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env, at := signinEnvNow(t, testhelper.WithSignin(fake), testhelper.WithFirstRunKeeping("users.yml"))
	params := signinReturn(t, env, fake, "google", newcomer, func(f *signinprovider.Flow) { f.ReturnTo = "/w/abc/contacts?tab=1" })

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/w/abc/contacts?tab=1", landed.Location)
	nina := userByEmail(t, env, newcomer.Email)
	session := signinSessionOf(t, env, landed.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: nina.ID, Epoch: nina.SessionEpoch, Method: sessions.MethodProvider, ProviderLoginAt: at}, session)
	assert.Equal(t, "Nina", nina.Name)
	assert.NotNil(t, nina.EmailVerifiedAt)
	assert.NotNil(t, nina.EmailProvenAt, "the provider proved it")
	assert.Empty(t, nina.PasswordHash, "no password is made up")
	subjects := signinSubjectsOf(t, env, nina.ID)
	assert.Equal(t, []string{"google " + newcomer.Subject}, subjects)
	memberships := signupMemberships(t, env, nina.ID)
	assert.Empty(t, memberships, "no Workspace before the Organization is named")
	assert.Empty(t, env.SystemMail.Messages())
}

// A third party's name refuses no sign-in: one no User may have is dropped for the local part of the
// address, or the GitHub login.
func TestSigninNamesANewPersonWhoseProviderNameNoUserMayHave(t *testing.T) {
	for name, person := range map[string]struct {
		provider, providerName string
		stored                 string
	}{
		"no name at Google": {"google", "", "nina"},
		"no name at GitHub": {"github", "", "nina-on-github"},
		"a line break":      {"google", "Nina\r\nBcc: all@example.com", "nina"},
		"a bidi control":    {"google", "Nina \u202eetisoppo", "nina"},
		"too long":          {"google", strings.Repeat("n", 101), "nina"},
		"invisible":         {"google", "\u200b", "nina"},
	} {
		t.Run(name, func(t *testing.T) {
			fake := testhelper.NewFakeSignin(t)
			env := testhelper.Setup(t, testhelper.WithSignin(fake), testhelper.WithSigninGitHub(fake), testhelper.WithFirstRunKeeping("users.yml"))
			who := testhelper.SigninIdentity{Subject: "915552", Login: "nina-on-github", Email: newcomer.Email, EmailVerified: true, Name: person.providerName}
			params := signinReturn(t, env, fake, person.provider, who)

			landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, "/", landed.Location)
			made := userByEmail(t, env, newcomer.Email)
			assert.Equal(t, person.stored, made.Name)
		})
	}
}

// The subject is the person, whatever the provider says of the email now: no second account, no Sign-up
// items, no mail.
func TestSigninKnowsALinkedPersonByTheSubjectAlone(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env, at := signinEnvNow(t, testhelper.WithSignin(fake))
	params := signinReturn(t, env, fake, "google", maryElsewhere)

	landed, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, "/", landed.Location)
	session := signinSessionOf(t, env, landed.SetCookie.Value)
	assert.Equal(t, signinSession{UserID: fixtures.MemberMaryID, Method: sessions.MethodProvider, ProviderLoginAt: at}, session)
	mary := env.User(t, fixtures.MemberMaryID)
	assert.Equal(t, fixtures.MemberMaryEmail, mary.Email.String())
	made := signupUserIDs(t, env, maryElsewhere.Email)
	assert.Empty(t, made)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestSigninRefusesAnAddressTheProviderDoesNotProve(t *testing.T) {
	for name, person := range map[string]struct {
		provider string
		who      testhelper.SigninIdentity
		reason   signinreason.Reason
	}{
		"Google, not verified":                      {"google", testhelper.SigninIdentity{Subject: "s1", Email: "a@gmail.com"}, signinreason.EmailUnverified},
		"Google, not verified on a hosted domain":   {"google", testhelper.SigninIdentity{Subject: "s2", Email: "a@corp.test", HostedDomain: "corp.test"}, signinreason.EmailUnverified},
		"Google, neither Gmail nor a hosted domain": {"google", testhelper.SigninIdentity{Subject: "s3", Email: "a@corp.test", EmailVerified: true}, signinreason.EmailNotTrusted},
		"Google, none at all":                       {"google", testhelper.SigninIdentity{Subject: "s4"}, signinreason.EmailUnverified},
		"GitHub, not verified":                      {"github", testhelper.SigninIdentity{Subject: "1", Login: "a", Email: "a@corp.test"}, signinreason.EmailUnverified},
		"GitHub, only a secondary one verified": {
			"github", testhelper.SigninIdentity{Subject: "2", Login: "a", Email: "a@corp.test", OtherEmails: []testhelper.SigninEmail{{Email: "a2@corp.test", Verified: true}}},
			signinreason.EmailUnverified,
		},
		"GitHub, none at all": {"github", testhelper.SigninIdentity{Subject: "3", Login: "a"}, signinreason.EmailUnverified},
	} {
		t.Run(name, func(t *testing.T) {
			fake := testhelper.NewFakeSignin(t)
			env := testhelper.Setup(t, testhelper.WithSignin(fake), testhelper.WithSigninGitHub(fake))
			params := signinReturn(t, env, fake, person.provider, person.who)

			refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, refused.Location)
			assert.Equal(t, signinRefusedOn("/sign-in", person.reason), landing)
			assertSigninNoSession(t, refused.SetCookie)
			made, err := env.DB.User.Query().Where(entuser.EmailIn("a@gmail.com", "a@corp.test", "a2@corp.test")).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, made)
		})
	}
}

// A callback is answered only in the browser that began its flow, and before the provider is asked.
func TestSigninRefusesACallbackThatIsNotTheAnswerToItsFlow(t *testing.T) {
	env, fake := signinEnv(t)
	for name, callback := range map[string]struct {
		edit   func(*siteapi.SiteAuthSignInProviderCallbackParams)
		reason signinreason.Reason
	}{
		"consent denied": {func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.Code, p.Error = siteapi.OptString{}, siteapi.NewOptString("access_denied")
		}, signinreason.Denied},
		"another error of the provider": {func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.Code, p.Error = siteapi.OptString{}, siteapi.NewOptString("server_error")
		}, signinreason.ProviderError},
		"a code the provider did not give": {func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.Code = siteapi.NewOptString("forged-code")
		}, signinreason.ProviderError},
		"another state": {func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.State = siteapi.NewOptString("forged-state")
		}, signinreason.InvalidState},
		"a browser that began no flow": {func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.SIGNIN = siteapi.OptString{}
		}, signinreason.InvalidState},
		"a provider not enabled": {func(p *siteapi.SiteAuthSignInProviderCallbackParams) {
			p.Provider = "gitlab"
		}, signinreason.ProviderUnavailable},
	} {
		t.Run(name, func(t *testing.T) {
			params := signinReturn(t, env, fake, "google", maryElsewhere)
			callback.edit(&params)

			refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, refused.Location)
			assert.Equal(t, signinRefusedOn("/sign-in", callback.reason), landing)
			assertSigninNoSession(t, refused.SetCookie)
		})
	}
}

// Another browser's flow, with a cookie of its own, is the forged request the state guards against.
func TestSigninRefusesACallbackInABrowserThatBeganAnotherFlow(t *testing.T) {
	env, fake := signinEnv(t)
	params, own := signinReturn(t, env, fake, "google", maryElsewhere), signinReturn(t, env, fake, "google", newcomer)
	params.SIGNIN = own.SIGNIN

	refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, refused.Location)
	assert.Equal(t, signinRefusedOn("/sign-in", signinreason.InvalidState), landing)
	assertSigninNoSession(t, refused.SetCookie)
}

func TestSigninACallbackCannotBeReplayed(t *testing.T) {
	env, fake := signinEnv(t)
	params := signinReturn(t, env, fake, "google", maryElsewhere)
	providers := testhelper.Module[*signinprovider.Providers](env)
	flow, err := providers.OpenFlow(params.SIGNIN.Value, "google")
	require.NoError(t, err)
	_, err = providers.Complete(t.Context(), flow, params.Code.Value)
	require.NoError(t, err, "the provider's stub gives the code up once")

	refused, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, refused.Location)
	assert.Equal(t, signinRefusedOn("/sign-in", signinreason.ProviderError), landing)
	assertSigninNoSession(t, refused.SetCookie)
}

// A provider replaces the password step only. The second step is the one of a password login
// (TestSecondStepAfterAProviderLoginKeepsItsTime), and the page the flow began from waits for it.
func TestSigninAUserWithASecondFactorGetsAChallengeAndNoSession(t *testing.T) {
	for name, who := range map[string]testhelper.SigninIdentity{
		"by their Linked identity": samIdentity,
		"by an account linked now": {Subject: "another-google-account-of-sam", Email: fixtures.SecondFactorSamEmail, EmailVerified: true, HostedDomain: "globex.test"},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			params := signinReturn(t, env, fake, "google", who, func(f *signinprovider.Flow) { f.ReturnTo = "/w/abc/contacts" })

			held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, held.Location)
			assert.Equal(t, "/sign-in/second-factor", landing.Path)
			assert.NotEmpty(t, landing.Query.Get("challenge"))
			assert.Equal(t, "/w/abc/contacts", landing.Query.Get("redirect"))
			assertSigninNoSession(t, held.SetCookie)
		})
	}
}

// ADR 0237: a provider's first login goes on to the Sign-up items on a self-hosted Instance that already
// has its Owners, once a Staff member opened its sign-up.
func TestSigninTakesANewPersonOnASelfHostedInstanceWhoseSignUpIsOpen(t *testing.T) {
	for name, provider := range map[string]string{"through Google": "google", "through GitHub": "github"} {
		t.Run(name, func(t *testing.T) {
			fake := testhelper.NewFakeSignin(t)
			env := testhelper.Setup(t, testhelper.WithSignin(fake), testhelper.WithSigninGitHub(fake), testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())
			who := newcomer
			who.Subject = "915552"
			params := signinReturn(t, env, fake, provider, who)

			held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			landing := signinLandingOf(t, held.Location)
			assert.Equal(t, signinPendingPage, landing.Path)
		})
	}
}

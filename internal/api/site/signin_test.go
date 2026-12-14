package site_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	"github.com/getsphericon/sphericon/ent/workspace"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
)

const (
	signinStartPath = "/site/auth/signin/google/start"
	loginErrorPath  = "/login"
)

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
func refusalCode(t *testing.T, resp testhelper.Reply, page string) signinprovider.Reason {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, page, u.Path)
	return signinprovider.Reason(u.Query().Get("error"))
}

// meStatus is what /site/me answers the browser: 200 when its session is live.
func meStatus(t *testing.T, b *testhelper.RedirectBrowser) int {
	t.Helper()
	return b.Get(t, "/site/me").StatusCode
}

func TestSigninANewPersonIsSignedUpVerifiedWithNoMail(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)
	before := env.SystemMail.Messages()

	resp := signInWith(t, fake, b, newcomer, "")

	assert.Equal(t, http.StatusFound, resp.StatusCode)
	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status, "the callback started a session")
	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(newcomer.Email))).Only(t.Context())
	require.NoError(t, err)
	assert.NotNil(t, u.EmailVerifiedAt, "the email is Verified")
	assert.NotNil(t, u.EmailProvenAt, "the provider proved it")
	assert.Empty(t, u.PasswordHash, "no password is made up")
	assert.Equal(t, "Nina", u.Name)
	workspaces, err := u.QueryMemberships().QueryWorkspace().Select(workspace.FieldName).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{users.FirstWorkspaceName}, workspaces, "the usual first Workspace is there to start from")
	after := env.SystemMail.Messages()
	assert.Equal(t, before, after, "no mail is sent")
}

func TestSigninWithoutANameUsesTheLocalPartOfTheEmail(t *testing.T) {
	env, fake := signinEnv(t)
	who := newcomer
	who.Name = ""

	signInWith(t, fake, env.NewRedirectBrowser(t), who, "")

	u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(newcomer.Email))).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "nina", u.Name)
}

func TestSigninANameNoUserMayHaveIsDroppedForTheLocalPartOfTheEmail(t *testing.T) {
	for label, name := range map[string]string{
		"a line break":   "Nina\r\nBcc: all@example.com",
		"a bidi control": "Nina \u202eetisoppo",
		"too long":       strings.Repeat("n", 101),
		"invisible":      "\u200b",
	} {
		t.Run(label, func(t *testing.T) {
			env, fake := signinEnv(t)
			who := newcomer
			who.Name = name
			b := env.NewRedirectBrowser(t)

			resp := signInWith(t, fake, b, who, "")

			assert.Equal(t, "/", resp.Header.Get("Location"), "a third party's name refuses no sign-in")
			u, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(newcomer.Email))).Only(t.Context())
			require.NoError(t, err)
			assert.Equal(t, "nina", u.Name)
		})
	}
}

func TestSigninTheSamePersonSignsInAgainBySubjectAlsoAfterChangingTheEmail(t *testing.T) {
	env, fake := signinEnv(t)
	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")
	first, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(newcomer.Email))).Only(t.Context())
	require.NoError(t, err)
	moved := newcomer
	moved.Email = "nina.new@gmail.com"
	again := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, again, moved, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	status := meStatus(t, again)
	assert.Equal(t, http.StatusOK, status)
	identity, err := env.DB.UserIdentity.Query().Where(useridentity.Provider("google"), useridentity.Subject(newcomer.Subject)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, first.ID, identity.UserID)
	exists, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(moved.Email))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "no second account was made for the new address")
}

func TestSigninALinkedIdentityOfAFixtureUserSignsIn(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)
	maryNow := testhelper.SigninIdentity{Subject: fixtures.MaryGoogleIdentitySubject, Email: "mary@elsewhere.test", EmailVerified: false}

	resp := signInWith(t, fake, b, maryNow, "")

	assert.Equal(t, "/", resp.Header.Get("Location"), "the subject alone is enough, whatever the provider says of the email")
	status := meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
}

func TestSigninRefusesWhatTheProviderDoesNotProve(t *testing.T) {
	cases := map[string]struct {
		who  testhelper.SigninIdentity
		code signinprovider.Reason
	}{
		"an unverified email":               {testhelper.SigninIdentity{Subject: "s1", Email: "a@gmail.com", EmailVerified: false}, signinprovider.ReasonEmailUnverified},
		"a non-Gmail address without hd":    {testhelper.SigninIdentity{Subject: "s2", Email: "a@corp.test", EmailVerified: true}, signinprovider.ReasonEmailNotTrusted},
		"no email at all":                   {testhelper.SigninIdentity{Subject: "s3"}, signinprovider.ReasonEmailUnverified},
		"an unverified hosted-domain email": {testhelper.SigninIdentity{Subject: "s4", Email: "a@corp.test", EmailVerified: false, HostedDomain: "corp.test"}, signinprovider.ReasonEmailUnverified},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t)
			b := env.NewRedirectBrowser(t)

			resp := signInWith(t, fake, b, tc.who, "")

			code := refusalCode(t, resp, loginErrorPath)
			assert.Equal(t, tc.code, code)
			status := meStatus(t, b)
			assert.Equal(t, http.StatusUnauthorized, status, "no session started")
		})
	}
}

func TestSigninAcceptsAVerifiedAddressOfAHostedDomain(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, b, testhelper.SigninIdentity{Subject: "s5", Email: "a@corp.test", EmailVerified: true, HostedDomain: "corp.test"}, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
}

func TestSigninADeniedConsentLandsOnLoginWithAnError(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)
	authURL := startSignin(t, b, "")

	resp := b.Get(t, fake.Deny(t, authURL))

	code := refusalCode(t, resp, loginErrorPath)
	assert.Equal(t, signinprovider.ReasonDenied, code)
	status := meStatus(t, b)
	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestSigninABadStateIsRefused(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)
	authURL := startSignin(t, b, "")
	callback, err := url.Parse(fake.Authorize(t, authURL, newcomer))
	require.NoError(t, err)
	q := callback.Query()
	q.Set("state", "forged-state")
	callback.RawQuery = q.Encode()

	resp := b.Get(t, callback.RequestURI())

	code := refusalCode(t, resp, loginErrorPath)
	assert.Equal(t, signinprovider.ReasonInvalidState, code)
	exists, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(newcomer.Email))).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists, "nothing was created")
}

func TestSigninACallbackFromAnotherBrowserIsRefused(t *testing.T) {
	env, fake := signinEnv(t)
	authURL := startSignin(t, env.NewRedirectBrowser(t), "")
	elsewhere := env.NewRedirectBrowser(t)

	resp := elsewhere.Get(t, fake.Authorize(t, authURL, newcomer))

	code := refusalCode(t, resp, loginErrorPath)
	assert.Equal(t, signinprovider.ReasonInvalidState, code)
}

func TestSigninACallbackCannotBeReplayed(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)
	authURL := startSignin(t, b, "")
	maryNow := testhelper.SigninIdentity{Subject: fixtures.MaryGoogleIdentitySubject, Email: "mary@elsewhere.test", EmailVerified: false}
	callback := fake.Authorize(t, authURL, maryNow)
	b.Get(t, callback)

	resp := b.Get(t, callback)

	code := refusalCode(t, resp, loginErrorPath)
	assert.Equal(t, signinprovider.ReasonProviderError, code, "the provider's code works once")
}

func TestSigninStartKeepsTheFlowInAHttpOnlyLaxCookieScopedToTheSigninPrefix(t *testing.T) {
	env, _ := signinEnv(t)
	b := env.NewRedirectBrowser(t)

	resp := b.Get(t, signinStartPath)

	cookies := resp.Cookies()
	names := lo.Map(cookies, func(c *http.Cookie, _ int) string { return c.Name })
	require.Equal(t, []string{"SIGNIN"}, names)
	assert.True(t, cookies[0].HttpOnly)
	assert.Equal(t, http.SameSiteLaxMode, cookies[0].SameSite)
	assert.Equal(t, "/site/auth/signin", cookies[0].Path)
	assert.Positive(t, cookies[0].MaxAge)
}

func TestSigninReturnToARelativePathIsHonoured(t *testing.T) {
	env, fake := signinEnv(t)

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "/w/abc/contacts?tab=1")

	assert.Equal(t, "/w/abc/contacts?tab=1", resp.Header.Get("Location"))
}

func TestSigninReturnToAnAbsoluteOrForeignUrlIsIgnored(t *testing.T) {
	for _, target := range []string{"https://evil.test/steal", "//evil.test", `/\evil.test`, "javascript:alert(1)"} {
		t.Run(target, func(t *testing.T) {
			env, fake := signinEnv(t)

			resp := signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, target)

			assert.Equal(t, "/", resp.Header.Get("Location"))
		})
	}
}

func TestSigninAnUnknownProviderIsNotFoundAtStart(t *testing.T) {
	env, _ := signinEnv(t)

	resp := env.NewRedirectBrowser(t).Get(t, "/site/auth/signin/gitlab/start")

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

func TestSigninACallbackForAProviderThatIsNotEnabledLandsOnLogin(t *testing.T) {
	env, _ := signinEnv(t)

	resp := env.NewRedirectBrowser(t).Get(t, "/site/auth/signin/gitlab/callback?code=x&state=y")

	code := refusalCode(t, resp, loginErrorPath)
	assert.Equal(t, signinprovider.ReasonProviderUnavailable, code)
}

// ADR 0237: a provider's first login creates a User on a self-hosted Instance that already has
// its Owners once a Staff member opened its sign-up.
func TestSigninANewPersonGetsAnAccountOnASelfHostedInstanceWhoseSignUpIsOpen(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen())

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	assert.Equal(t, "/", resp.Header.Get("Location"))
	spaces, err := env.SiteActor(t, newcomer.Email).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	names := workspaceNames(spaces)
	assert.Equal(t, []string{users.FirstWorkspaceName}, names)
}

// samIdentity is Sam, whose account has a Linked identity and an enrolled Second factor.
var samIdentity = testhelper.SigninIdentity{Subject: fixtures.SamGoogleIdentitySubject}

// challengeOf is the login challenge the callback put on the second-factor page's address.
func challengeOf(t *testing.T, resp testhelper.Reply) string {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, "/login/second-factor", u.Path)
	require.Empty(t, u.Query().Get("error"))
	challenge := u.Query().Get("challenge")
	require.NotEmpty(t, challenge)
	return challenge
}

func secondStepStatus(t *testing.T, env *testhelper.TestEnv, challenge, code string) *httptest.ResponseRecorder {
	t.Helper()
	return sendWithSession(t, env, http.MethodPost, secondStepPath, "",
		fmt.Sprintf(`{"challenge":%q,"code":%q}`, challenge, code))
}

// samTOTP is the authenticator app's current code for SecondFactorSam, on the env's clock.
func samTOTP(t *testing.T, clock *testhelper.Clock) string {
	t.Helper()
	c, err := totp.GenerateCode(fixtures.SamSecondFactorTotpSecret, clock.Now())
	require.NoError(t, err)
	return c
}

func TestSigninAUserWithASecondFactorGetsAChallengeAndNoSession(t *testing.T) {
	env, fake := signinEnv(t)
	b := env.NewRedirectBrowser(t)

	resp := signInWith(t, fake, b, samIdentity, "")

	challengeOf(t, resp)
	assert.Nil(t, sessionCookie(&http.Response{Header: resp.Header}), "no session cookie before the code")
	status := meStatus(t, b)
	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestSigninTheChallengeIsFinishedWithATOTPCode(t *testing.T) {
	env, fake, clock := signinEnvOnClock(t)
	challenge := challengeOf(t, signInWith(t, fake, env.NewRedirectBrowser(t), samIdentity, ""))

	rec := secondStepStatus(t, env, challenge, samTOTP(t, clock))

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	cookie := sessionCookie(rec.Result())
	require.NotNil(t, cookie)
	status := workspacesStatus(t, env, cookie.Value)
	assert.Equal(t, http.StatusOK, status)
}

func TestSigninTheChallengeKeepsTheReturnAddress(t *testing.T) {
	env, fake := signinEnv(t)

	resp := signInWith(t, fake, env.NewRedirectBrowser(t), samIdentity, "/w/abc/contacts")

	challengeOf(t, resp)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	assert.Equal(t, "/w/abc/contacts", u.Query().Get("redirect"))
}

func TestSigninTheChallengeIsFinishedWithARecoveryCode(t *testing.T) {
	env, fake := signinEnv(t)
	challenge := challengeOf(t, signInWith(t, fake, env.NewRedirectBrowser(t), samIdentity, ""))

	rec := secondStepStatus(t, env, challenge, fixtures.SecondFactorSamRecoveryCode)

	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	assert.NotNil(t, sessionCookie(rec.Result()))
}

func TestSigninWrongCodesAfterAProviderLoginAreThrottled(t *testing.T) {
	env, fake, clock := signinEnvOnClock(t, testhelper.WithRateLimits(config.RateLimits{LoginFailures: 3}))
	challenge := challengeOf(t, signInWith(t, fake, env.NewRedirectBrowser(t), samIdentity, ""))
	for range 3 {
		wrong := secondStepStatus(t, env, challenge, "000000")
		require.Equal(t, http.StatusUnauthorized, wrong.Code)
	}

	rec := secondStepStatus(t, env, challenge, samTOTP(t, clock))

	assert.Equal(t, http.StatusTooManyRequests, rec.Code, "while the delay runs even a right code is refused")
}

func TestSigninAPasswordlessUserIsAnsweredLikeAWrongPassword(t *testing.T) {
	env, fake := signinEnv(t)
	signInWith(t, fake, env.NewRedirectBrowser(t), newcomer, "")

	passwordless := postLogin(t, env, newcomer.Email, "any password at all")
	unknown := postLogin(t, env, "nobody@gmail.com", "any password at all")

	assert.Equal(t, http.StatusUnauthorized, passwordless.Code)
	assert.Equal(t, unknown.Code, passwordless.Code)
	assert.Equal(t, unknown.Body.String(), passwordless.Body.String())
}

func TestSigninProvidersAreListedOnlyWhenConfigured(t *testing.T) {
	with, _ := signinEnv(t)
	without := testhelper.Setup(t)

	listed := with.NewRedirectBrowser(t).Get(t, "/site/auth/signin-providers")
	none := without.NewRedirectBrowser(t).Get(t, "/site/auth/signin-providers")

	assert.Equal(t, http.StatusOK, listed.StatusCode)
	assert.JSONEq(t, `{"items":[{"name":"google","displayName":"Google"}],"signUpOpen":true}`, listed.Body)
	assert.JSONEq(t, `{"items":[],"signUpOpen":true}`, none.Body)
}

func TestSigninStartIsNotFoundWhenNoProviderIsConfigured(t *testing.T) {
	env := testhelper.Setup(t)

	resp := env.NewRedirectBrowser(t).Get(t, signinStartPath)

	assert.Equal(t, http.StatusNotFound, resp.StatusCode)
}

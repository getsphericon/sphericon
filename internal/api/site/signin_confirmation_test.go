package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	entuser "github.com/getsphericon/sphericon/ent/user"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	apiauth "github.com/getsphericon/sphericon/internal/api/auth"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// GitHub says an address was verified once, not that the person still reads its mailbox. Where the
// address grants something (a Verified User holds it, or it is on a Join domain), a link mailed to it
// comes first, and only the browser the sign-in began in can follow it (ADR 0048).

const confirmationPage = "/sign-in/confirm"

// mailedToken is the token of the confirmation link mailed last.
func mailedToken(t *testing.T, env *testhelper.TestEnv) string {
	t.Helper()
	_, body := lastSystemEmail(t, env)
	require.Contains(t, body, confirmationPage+"?token=")
	return tokenFromEmail(t, body)
}

func postConfirmation(t *testing.T, b *testhelper.RedirectBrowser, token string) testhelper.Reply {
	t.Helper()
	body, err := json.Marshal(siteapi.SiteSigninConfirmationInput{Token: token})
	require.NoError(t, err)
	return b.PostJSON(t, "/ui/sign-in-confirmations", string(body))
}

// confirmationLanding is the followed link as the redirect its page goes on with.
func confirmationLanding(t *testing.T, resp testhelper.Reply) testhelper.Reply {
	t.Helper()
	require.Equal(t, http.StatusOK, resp.StatusCode, resp.Body)
	var answer siteapi.SiteSigninConfirmationResult
	require.NoError(t, json.Unmarshal([]byte(resp.Body), &answer))
	return testhelper.Reply{StatusCode: http.StatusFound, Header: http.Header{"Location": {answer.Location}}, Body: resp.Body}
}

// followMailedLink is the link mailed last followed in the browser b.
func followMailedLink(t *testing.T, env *testhelper.TestEnv, b *testhelper.RedirectBrowser) testhelper.Reply {
	t.Helper()
	token := mailedToken(t, env)
	resp := postConfirmation(t, b, token)
	return confirmationLanding(t, resp)
}

// signInWithGitHubByMail is the whole sign-in of a person whose address needs the mailed link: the
// callback, the link followed in the same browser and, when asked, the Sign-up items.
func signInWithGitHubByMail(t *testing.T, env *testhelper.TestEnv, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity) {
	t.Helper()
	held := signInGitHubHolding(t, fake, b, who)
	require.Equal(t, confirmationPage, held.Header.Get("Location"))
	b.AnswerPending(t, followMailedLink(t, env, b))
}

// signinConfirmationToken is the token of the link mailed for the sign-in that waits under id.
func signinConfirmationToken(t *testing.T, env *testhelper.TestEnv, id int64) string {
	t.Helper()
	mail, err := signinLinks(env).SigninConfirmationMail(t.Context(), id)
	require.NoError(t, err)
	require.NotNil(t, mail)
	return mail.Token
}

// signinConfirmationIn are the parameters of a browser in which the sign-in that waits under id began, with
// the flow it began from.
func signinConfirmationIn(t *testing.T, env *testhelper.TestEnv, id int64, edits ...func(*signinprovider.Flow)) siteapi.SiteAuthSignInConfirmationsCreateParams {
	t.Helper()
	flow := signinprovider.Flow{Provider: "github"}
	for _, edit := range edits {
		edit(&flow)
	}
	value, err := testhelper.Module[*signinprovider.Providers](env).SealConfirmation(flow, id, users.SigninConfirmationTTL)
	require.NoError(t, err)
	return siteapi.SiteAuthSignInConfirmationsCreateParams{SIGNINCONFIRM: siteapi.NewOptString(value)}
}

// Nothing is linked, made or ended before the link is followed. The answer is one page, whatever the address
// grants, and the cookie binds the link to this browser: no script and no other site's request reads it.
func TestAGitHubSigninOfAnAddressThatGrantsSomethingOnlyMailsALink(t *testing.T) {
	selfHosted := testhelper.WithMode(config.ModeSelfHosted)
	for name, signin := range map[string]struct {
		opts       []testhelper.Option
		email      string
		invitation string
		held       []int64
	}{
		"held by a Verified User":                           {nil, fixtures.MemberMaryEmail, "", []int64{fixtures.MemberMaryID}},
		"on a Join domain":                                  {nil, "colleague@handed-over.test", "", nil},
		"on a Join domain, self-hosted with open sign-up":   {[]testhelper.Option{selfHosted, testhelper.WithSignUpOpen()}, "colleague@handed-over.test", "", nil},
		"on a Join domain, self-hosted with closed sign-up": {[]testhelper.Option{selfHosted}, "colleague@handed-over.test", "", nil},
		"held by a Verified User who follows an Invitation": {nil, fixtures.OutsiderOscarEmail, fixtures.InvitationAcmeOscarToken, []int64{fixtures.OutsiderOscarID}},
		"on a Join domain, following an Invitation":         {nil, "invitee@handed-over.test", fixtures.InvitationSignetInviteeToken, nil},
	} {
		t.Run(name, func(t *testing.T) {
			fake := testhelper.NewFakeSignin(t)
			env, at := signinEnvNow(t, append(signin.opts, testhelper.WithSigninGitHub(fake))...)
			who := testhelper.SigninIdentity{Subject: "915550", Login: "a-stranger", Name: "A Stranger", Email: signin.email, EmailVerified: true}
			params := signinReturn(t, env, fake, "github", who, func(f *signinprovider.Flow) { f.Invitation = signin.invitation })

			held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, confirmationPage, held.Location)
			cookie := signinCookieOf(t, held.SetCookie.Value)
			assert.Equal(t, apiauth.SigninConfirmationCookie, cookie.Name)
			assert.Equal(t, "/ui/sign-in-confirmations", cookie.Path)
			assert.Equal(t, 60*60, cookie.MaxAge)
			assert.True(t, cookie.HttpOnly)
			assert.Equal(t, http.SameSiteStrictMode, cookie.SameSite)
			messages := env.SystemMail.Messages()
			recipients := testhelper.MailRecipients(messages)
			require.Equal(t, []string{signin.email}, recipients)
			assert.Contains(t, messages[0].Text, confirmationPage+"?token=")
			waiting, err := signinLinks(env).SigninConfirmation(t.Context(), tokenFromEmail(t, messages[0].Text))
			require.NoError(t, err)
			assert.Equal(t, at.Add(time.Hour), waiting.ExpiresAt.UTC())
			began, err := testhelper.Module[*signinprovider.Providers](env).OpenConfirmation(cookie.Value)
			require.NoError(t, err)
			assert.Equal(t, signinprovider.Flow{Provider: "github", Invitation: signin.invitation, PendingID: waiting.ID}, began)
			linked, err := env.DB.UserIdentity.Query().Where(useridentity.Subject(who.Subject)).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, linked)
			holders := signupUserIDs(t, env, signin.email)
			assert.Equal(t, signin.held, holders)
			ended, err := env.DB.User.Query().Where(entuser.Email(emailaddress.Address(signin.email)), entuser.SessionEpochGT(0)).IDs(t.Context())
			require.NoError(t, err)
			assert.Empty(t, ended, "the other sessions stand")
		})
	}
}

// Past the address's mail budget (ADR 0025), which Steve's has spent, the answer is the same page. The cookie
// of an earlier link stays in the browser, and the link good.
func TestASpentMailBudgetMailsNoSecondLinkAndKeepsTheFirst(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env := testhelper.Setup(t, testhelper.WithSigninGitHub(fake), testhelper.WithRateLimits(config.RateLimits{ForgotAddress: 3}))
	who := testhelper.SigninIdentity{Subject: "3800005", Login: "steve", Name: "Steve", Email: fixtures.SignetSpentSteveEmail, EmailVerified: true}
	params := signinReturn(t, env, fake, "github", who)

	held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, confirmationPage, held.Location)
	assertSigninNoSession(t, held.SetCookie)
	assert.Empty(t, env.SystemMail.Messages())
	first, err := signinLinks(env).SigninConfirmation(t.Context(), signinConfirmationToken(t, env, fixtures.SigninConfirmationOfSteveID))
	require.NoError(t, err)
	assert.Equal(t, int64(fixtures.SigninConfirmationOfSteveID), first.ID)
}

// The link signs in as the provider login of the time GitHub answered, and works once.
func TestTheMailedLinkLinksTheAccountAndSignsIn(t *testing.T) {
	env, _ := githubEnv(t)
	waiting, err := env.DB.PendingSignup.Get(t.Context(), fixtures.SigninConfirmationOfSiaID)
	require.NoError(t, err)
	token := signinConfirmationToken(t, env, fixtures.SigninConfirmationOfSiaID)
	params := signinConfirmationIn(t, env, fixtures.SigninConfirmationOfSiaID, func(f *signinprovider.Flow) { f.ReturnTo = "/w/next" })

	confirmed, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), &siteapi.SiteSigninConfirmationInput{Token: token}, params)

	require.NoError(t, err)
	assert.Equal(t, "/w/next", confirmed.Response.Location)
	session := signinSessionOf(t, env, confirmed.SetCookie.Value)
	assert.Equal(t, signinSession{
		UserID: fixtures.SignetOwnerSiaID, Epoch: 1, Method: sessions.MethodProvider, ProviderLoginAt: waiting.CreatedAt.UTC().Truncate(time.Second),
	}, session)
	subjects := signinSubjectsOf(t, env, fixtures.SignetOwnerSiaID)
	assert.Equal(t, []string{"github 3800004"}, subjects)
	sia := env.User(t, fixtures.SignetOwnerSiaID)
	assert.Equal(t, int64(1), sia.SessionEpoch, "a link ends the other sessions")
	_, err = signinLinks(env).SigninConfirmation(t.Context(), token)
	assert.ErrorIs(t, err, users.ErrPendingSignupGone)
}

// The attack the binding stops: a stranger begins the sign-in, and the address's holder opens the mail.
func TestTheMailedLinkFollowedInAnotherBrowserChangesNothingAndStaysGood(t *testing.T) {
	env, _ := githubEnv(t)
	for name, browser := range map[string]siteapi.SiteAuthSignInConfirmationsCreateParams{
		"one that began no sign-in":      {},
		"one that began another sign-in": signinConfirmationIn(t, env, fixtures.SigninConfirmationOfSteveID),
	} {
		t.Run(name, func(t *testing.T) {
			token := signinConfirmationToken(t, env, fixtures.SigninConfirmationOfSiaID)

			_, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), &siteapi.SiteSigninConfirmationInput{Token: token}, browser)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			subjects := signinSubjectsOf(t, env, fixtures.SignetOwnerSiaID)
			assert.Empty(t, subjects)
			sia := env.User(t, fixtures.SignetOwnerSiaID)
			assert.Equal(t, int64(0), sia.SessionEpoch)
			_, err = signinLinks(env).SigninConfirmation(t.Context(), token)
			assert.NoError(t, err)
		})
	}
}

func TestTheMailedLinkExpires(t *testing.T) {
	fake, clock := testhelper.NewFakeSignin(t), testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithSigninGitHub(fake), testhelper.WithClock(clock.Now))
	token := signinConfirmationToken(t, env, fixtures.SigninConfirmationOfSiaID)
	clock.Advance(time.Hour + time.Second)
	params := signinConfirmationIn(t, env, fixtures.SigninConfirmationOfSiaID)

	_, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), &siteapi.SiteSigninConfirmationInput{Token: token}, params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	subjects := signinSubjectsOf(t, env, fixtures.SignetOwnerSiaID)
	assert.Empty(t, subjects)
}

func TestAHolderWithASecondFactorIsStillAskedForItAfterTheMailedLink(t *testing.T) {
	env, _ := githubEnv(t)
	form := &siteapi.SiteSigninConfirmationInput{Token: signinConfirmationToken(t, env, fixtures.SigninConfirmationOfSteveID)}
	params := signinConfirmationIn(t, env, fixtures.SigninConfirmationOfSteveID)

	confirmed, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	landing := signinLandingOf(t, confirmed.Response.Location)
	assert.Equal(t, "/sign-in/second-factor", landing.Path)
	assert.NotEmpty(t, landing.Query.Get("challenge"))
	assert.False(t, confirmed.SetCookie.Set, "no session before the code")
}

// The mailbox is proven from here on, so the answers make the User a member (TestSigninJoinsByTheDomain),
// on a closed Instance too.
func TestTheMailedLinkOfANewPersonOnAJoinDomainGoesOnToTheItems(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"sign-up open":   {testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen()},
		"sign-up closed": {testhelper.WithMode(config.ModeSelfHosted)},
	} {
		t.Run(name, func(t *testing.T) {
			env, _ := githubEnv(t, opts...)
			form := &siteapi.SiteSigninConfirmationInput{Token: signinConfirmationToken(t, env, fixtures.SigninConfirmationJoinerID)}
			params := signinConfirmationIn(t, env, fixtures.SigninConfirmationJoinerID)

			confirmed, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			landing := signinLandingOf(t, confirmed.Response.Location)
			assert.Equal(t, signinPendingPage, landing.Path)
			assert.False(t, confirmed.SetCookie.Set)
			pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
			require.NoError(t, err)
			assert.Equal(t, "newjoiner@handed-over.test", pending.Email.String())
			assert.True(t, pending.MailboxProven)
			made := signupUserIDs(t, env, "newjoiner@handed-over.test")
			assert.Empty(t, made)
		})
	}
}

// What holds when the link is followed decides, not what held at the callback: Acme's Domain join is off by
// now.
func TestAJoinDomainSwitchedOffBeforeTheLinkIsFollowedAdmitsNobodyToAClosedInstance(t *testing.T) {
	env, _ := githubEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	form := &siteapi.SiteSigninConfirmationInput{Token: signinConfirmationToken(t, env, fixtures.SigninConfirmationNotAdmittedID)}
	params := signinConfirmationIn(t, env, fixtures.SigninConfirmationNotAdmittedID)

	confirmed, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	landing := signinLandingOf(t, confirmed.Response.Location)
	assert.Equal(t, signinRefusedOn("/sign-in", signinreason.SignupClosed), landing)
	assert.False(t, confirmed.SetCookie.Set)
	made := signupUserIDs(t, env, "casey@acme.com")
	assert.Empty(t, made)
}

// A Deactivation stands (ADR 0318): the link proves the mailbox, and the Join link still refuses.
func TestADeactivatedMemberIsNotAdmittedByTheJoinLinkOfAConfirmedSignin(t *testing.T) {
	env, _ := githubEnv(t)
	form := &siteapi.SiteSigninConfirmationInput{Token: signinConfirmationToken(t, env, fixtures.SigninConfirmationOfDanaID)}
	params := signinConfirmationIn(t, env, fixtures.SigninConfirmationOfDanaID, func(f *signinprovider.Flow) { f.JoinLink = fixtures.JoinLinkAcmeToken })

	confirmed, err := env.SiteAnonymous(t).SiteAuthSignInConfirmationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	landing := signinLandingOf(t, confirmed.Response.Location)
	assert.Equal(t, signinRefusedOn(pagelinks.JoinToken(fixtures.JoinLinkAcmeToken).String(), signinreason.AccessRemoved), landing)
	assert.False(t, confirmed.SetCookie.Set)
}

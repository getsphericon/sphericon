package site_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/useridentity"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

// GitHub says an address was verified once, not that the person still reads its mailbox. Where the
// address grants something (a Verified User holds it, or it is on a Join domain), a link mailed to it
// comes first, and only the browser the sign-in began in can follow it (ADR 0048).

const confirmationPage = "/sign-in/confirm"

// maryOnGitHub is a GitHub account that claims the address of Acme's member Mary.
var maryOnGitHub = testhelper.SigninIdentity{Subject: "915550", Login: "not-mary", Name: "Not Mary", Email: fixtures.MemberMaryEmail, EmailVerified: true}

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

// requireNothingLinked asserts that Mary's account is as the fixtures left it: no GitHub identity
// and the session epoch where it was.
func requireNothingLinked(t *testing.T, env *testhelper.TestEnv, epoch int64) {
	t.Helper()
	linked, err := env.DB.UserIdentity.Query().Where(useridentity.Provider("github"), useridentity.Subject(maryOnGitHub.Subject)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, linked, "no identity is linked")
	mary := userByEmail(t, env, fixtures.MemberMaryEmail)
	assert.Equal(t, epoch, mary.SessionEpoch, "the other sessions stand")
}

func TestAGitHubSigninOfAHeldAddressDoesNothingUntilTheMailedLinkIsFollowed(t *testing.T) {
	env, fake := githubEnv(t)
	before := userByEmail(t, env, fixtures.MemberMaryEmail)
	b := env.NewRedirectBrowser(t)

	held := signInGitHubHolding(t, fake, b, maryOnGitHub)

	assert.Equal(t, confirmationPage, held.Header.Get("Location"))
	status := meStatus(t, b)
	assert.Equal(t, http.StatusUnauthorized, status)
	requireNothingLinked(t, env, before.SessionEpoch)

	landed := followMailedLink(t, env, b)

	assert.Equal(t, "/", landed.Header.Get("Location"))
	status = meStatus(t, b)
	assert.Equal(t, http.StatusOK, status)
	identity, err := env.DB.UserIdentity.Query().Where(useridentity.Provider("github"), useridentity.Subject(maryOnGitHub.Subject)).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, before.ID, identity.UserID)
}

// The attack the binding stops: a stranger begins the sign-in, and the address's holder opens the
// mail.
func TestTheMailedLinkFollowedInAnotherBrowserChangesNothingAndStaysGood(t *testing.T) {
	env, fake := githubEnv(t)
	before := userByEmail(t, env, fixtures.MemberMaryEmail)
	stranger := env.NewRedirectBrowser(t)
	signInGitHubHolding(t, fake, stranger, maryOnGitHub)
	token := mailedToken(t, env)

	// The holder's browser, empty or with a confirmation of its own under way.
	holder := env.NewRedirectBrowser(t)
	refused := postConfirmation(t, holder, token)
	assert.Equal(t, http.StatusConflict, refused.StatusCode, refused.Body)
	own := maryOnGitHub
	own.Subject, own.Login = "915551", "mary"
	signInGitHubHolding(t, fake, holder, own)
	refused = postConfirmation(t, holder, token)
	assert.Equal(t, http.StatusConflict, refused.StatusCode, refused.Body)

	holderStatus, strangerStatus := meStatus(t, holder), meStatus(t, stranger)
	assert.Equal(t, http.StatusUnauthorized, holderStatus)
	assert.Equal(t, http.StatusUnauthorized, strangerStatus)
	requireNothingLinked(t, env, before.SessionEpoch)
	began := postConfirmation(t, stranger, token)
	assert.Equal(t, http.StatusOK, began.StatusCode, "the link is not used up")
}

func TestTheMailedLinkWorksOnce(t *testing.T) {
	env, fake := githubEnv(t)
	b := env.NewRedirectBrowser(t)
	signInGitHubHolding(t, fake, b, maryOnGitHub)
	token := mailedToken(t, env)
	confirmationLanding(t, postConfirmation(t, b, token))

	again := postConfirmation(t, b, token)

	assert.Equal(t, http.StatusBadRequest, again.StatusCode, again.Body)
}

func TestTheMailedLinkExpires(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env, fake := githubEnv(t, testhelper.WithClock(clock.Now))
	before := userByEmail(t, env, fixtures.MemberMaryEmail)
	b := env.NewRedirectBrowser(t)
	signInGitHubHolding(t, fake, b, maryOnGitHub)
	token := mailedToken(t, env)

	clock.Advance(time.Hour + time.Second)

	late := postConfirmation(t, b, token)
	assert.Equal(t, http.StatusBadRequest, late.StatusCode, late.Body)
	requireNothingLinked(t, env, before.SessionEpoch)
}

func TestAHolderWithASecondFactorIsStillAskedForItAfterTheMailedLink(t *testing.T) {
	env, fake := githubEnv(t)
	sam := maryOnGitHub
	sam.Email = fixtures.SecondFactorSamEmail
	b := env.NewRedirectBrowser(t)
	signInGitHubHolding(t, fake, b, sam)

	landed := followMailedLink(t, env, b)

	assert.Contains(t, landed.Header.Get("Location"), "/sign-in/second-factor?challenge=")
	status := meStatus(t, b)
	assert.Equal(t, http.StatusUnauthorized, status)
}

func TestAGitHubSigninOnAJoinDomainCreatesNobodyUntilTheMailedLinkIsFollowed(t *testing.T) {
	for name, opts := range map[string][]testhelper.Option{
		"sign-up open":   {testhelper.WithMode(config.ModeSelfHosted), testhelper.WithSignUpOpen()},
		"sign-up closed": {testhelper.WithMode(config.ModeSelfHosted)},
	} {
		t.Run(name, func(t *testing.T) {
			env, fake := githubEnv(t, opts...)
			enableAcmeJoin(t, env)
			b := env.NewRedirectBrowser(t)

			held := signInGitHubHolding(t, fake, b, colleague)

			assert.Equal(t, confirmationPage, held.Header.Get("Location"))
			early := userExists(t, env, colleague.Email)
			assert.False(t, early)
			requireNotInAcme(t, env, colleague.Email)

			token := mailedToken(t, env)
			other := env.NewRedirectBrowser(t)
			elsewhere := postConfirmation(t, other, token)
			assert.Equal(t, http.StatusConflict, elsewhere.StatusCode)
			made := userExists(t, env, colleague.Email)
			assert.False(t, made)

			done := b.AnswerPending(t, confirmationLanding(t, postConfirmation(t, b, token)))

			assert.Equal(t, "/", done.Header.Get("Location"))
			requireDomainJoined(t, env, colleague.Email)
		})
	}
}

// What holds when the link is followed decides, not what held at the callback.
func TestAJoinDomainSwitchedOffBeforeTheLinkIsFollowedAdmitsNobodyToAClosedInstance(t *testing.T) {
	env, fake := githubEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	enableAcmeJoin(t, env)
	b := env.NewRedirectBrowser(t)
	signInGitHubHolding(t, fake, b, colleague)
	token := mailedToken(t, env)
	_, err := setDomainJoin(env.SiteActor(t, fixtures.OwnerJohnEmail), false)
	require.NoError(t, err)

	landed := confirmationLanding(t, postConfirmation(t, b, token))

	reason := refusalCode(t, landed, "/sign-in")
	assert.Equal(t, signinreason.SignupClosed, reason)
	exists := userExists(t, env, colleague.Email)
	assert.False(t, exists)
}

func TestAnInvitationFlowOnAJoinDomainWaitsForTheMailedLinkToo(t *testing.T) {
	env, fake := githubEnv(t)
	enableAcmeJoin(t, env)
	b := env.NewRedirectBrowser(t)
	start := b.Get(t, signinGitHubStartPath+"?"+url.Values{"invitation": {fixtures.InvitationGlobexColleagueToken}}.Encode())
	held := b.Get(t, fake.Authorize(t, start.Header.Get("Location"), colleague))
	require.Equal(t, confirmationPage, held.Header.Get("Location"))
	exists := userExists(t, env, colleague.Email)
	assert.False(t, exists)

	b.AnswerPending(t, followMailedLink(t, env, b))

	requireDomainJoined(t, env, colleague.Email)
}

// A Deactivation stands (ADR 0318): the link proves the mailbox, and the Join link still refuses.
func TestADeactivatedMemberIsNotAdmittedByTheJoinLinkOfAConfirmedSignin(t *testing.T) {
	env, fake := githubEnv(t)
	dana := maryOnGitHub
	dana.Email = fixtures.AcmeDomainJoinerDeactivatedEmail
	b := env.NewRedirectBrowser(t)
	start := b.Get(t, signinGitHubStartPath+"?"+url.Values{"join": {fixtures.JoinLinkAcmeToken}}.Encode())
	held := b.Get(t, fake.Authorize(t, start.Header.Get("Location"), dana))
	require.Equal(t, confirmationPage, held.Header.Get("Location"))

	landed := followMailedLink(t, env, b)

	reason := refusalCode(t, landed, pagelinks.JoinToken(fixtures.JoinLinkAcmeToken).String())
	assert.Equal(t, signinreason.AccessRemoved, reason)
}

// Past the address's mail budget (ADR 0025) the answer is the same, nothing is mailed, and the link
// mailed before still works in the browser it was for.
func TestASpentMailBudgetMailsNoSecondLinkAndKeepsTheFirst(t *testing.T) {
	env, fake := githubEnv(t, testhelper.WithConfig(func(c *config.Config) { c.RateLimits.ForgotAddress = 1 }))
	b := env.NewRedirectBrowser(t)
	signInGitHubHolding(t, fake, b, maryOnGitHub)
	token := mailedToken(t, env)
	sent := env.SystemMail.Messages()

	again := signInGitHubHolding(t, fake, b, maryOnGitHub)

	assert.Equal(t, confirmationPage, again.Header.Get("Location"))
	after := env.SystemMail.Messages()
	assert.Equal(t, sent, after, "no mail is sent")
	followed := postConfirmation(t, b, token)
	assert.Equal(t, http.StatusOK, followed.StatusCode, followed.Body)
}

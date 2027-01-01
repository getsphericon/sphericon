package site_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	"github.com/getsphericon/sphericon/ent/workspace"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/sessions"
	"github.com/getsphericon/sphericon/internal/domain/identity/signinprovider"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/consentdecision"
)

// A Sign-in provider's sign-up waits for the Sign-up items (ADR 0062): with items in effect the
// callback keeps a pending sign-up and sends the browser to the screen that asks them.

const (
	signinPendingPage = "/sign-up/pending"
	signinPendingAPI  = "/ui/pending-sign-up"
)

// pendingToken is the signed reference of the screen a callback held pending landed on.
func pendingToken(t *testing.T, resp testhelper.Reply) string {
	t.Helper()
	require.Equal(t, http.StatusFound, resp.StatusCode)
	u, err := url.Parse(resp.Header.Get("Location"))
	require.NoError(t, err)
	require.Equal(t, signinPendingPage, u.Path)
	token := u.Query().Get("token")
	require.NotEmpty(t, token)
	return token
}

// submitPending posts the answers of the screen, as the browser that landed on it.
func submitPending(t *testing.T, b *testhelper.RedirectBrowser, token string, answers ...siteapi.SiteSignupItemAnswer) testhelper.Reply {
	t.Helper()
	body, err := json.Marshal(siteapi.SiteSigninPendingSubmitInput{Token: token, SignupItems: answers})
	require.NoError(t, err)
	return b.PostJSON(t, applink.At(signinPendingAPI, "accept").String(), string(body))
}

// signinPendingReference is the signed reference the screen of the pending sign-up carries.
func signinPendingReference(t *testing.T, env *testhelper.TestEnv, id int64) string {
	t.Helper()
	pending, err := env.DB.PendingSignup.Get(t.Context(), id)
	require.NoError(t, err)
	reference, err := signinLinks(env).PendingSignupReference(pending)
	require.NoError(t, err)
	return reference
}

// screenAnswers are the answers of the provider's screen with the optional consent unticked, as recorded.
var screenAnswers = []string{
	fixtures.ServiceTermsKey + ": accepted (" + string(consentdecision.ProviderScreen) + ")",
	fixtures.OperatorNewsKey + ": declined (" + string(consentdecision.ProviderScreen) + ")",
	fixtures.DataNoticeKey + ": shown (" + string(consentdecision.ProviderScreen) + ")",
}

// victimWithGoogle is the owner of the address VictimGmailSquatter, an Unverified User with a pending
// password, signed up with.
var victimWithGoogle = testhelper.SigninIdentity{Subject: "google-subject-of-victim", Email: fixtures.VictimGmailSquatterEmail, EmailVerified: true, Name: "Victim"}

func TestSigninHoldsANewPersonForTheItemsAndMakesNoUser(t *testing.T) {
	fake := testhelper.NewFakeSignin(t)
	env, at := signinEnvNow(t, testhelper.WithSignin(fake))
	params := signinReturn(t, env, fake, "google", newcomer, func(f *signinprovider.Flow) { f.ReturnTo = "/w/next" })

	held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, held.Location)
	assert.Equal(t, signinPendingPage, landing.Path)
	assert.Equal(t, "/w/next", landing.Query.Get("redirect"))
	assertSigninNoSession(t, held.SetCookie)
	pending, err := signinLinks(env).PendingSignup(t.Context(), landing.Query.Get("token"))
	require.NoError(t, err)
	assert.Equal(t, newcomer.Subject, pending.Subject)
	assert.Equal(t, newcomer.Email, pending.Email.String())
	assert.Equal(t, "Nina", pending.Name)
	assert.True(t, pending.MailboxProven)
	assert.Equal(t, at.Add(10*time.Minute), pending.ExpiresAt.UTC())
	made := signupUserIDs(t, env, newcomer.Email)
	assert.Empty(t, made)
	assert.Empty(t, env.SystemMail.Messages())
}

func TestATakeoverWaitsForTheItemsAndLeavesTheUnverifiedUserAsItWas(t *testing.T) {
	env, fake := signinEnv(t)
	params := signinReturn(t, env, fake, "google", victimWithGoogle)

	held, err := env.SiteAnonymous(t).SiteAuthSignInProviderCallback(t.Context(), params)

	require.NoError(t, err)
	landing := signinLandingOf(t, held.Location)
	assert.Equal(t, signinPendingPage, landing.Path)
	assertSigninNoSession(t, held.SetCookie)
	squatter := env.User(t, fixtures.VictimGmailSquatterID)
	assert.Nil(t, squatter.EmailVerifiedAt)
	assert.Equal(t, fixtures.VictimGmailSquatterName, squatter.Name)
	assertSigninPassword(t, env, fixtures.VictimGmailSquatterID, fixtures.VictimGmailSquatterPassword)
	subjects := signinSubjectsOf(t, env, fixtures.VictimGmailSquatterID)
	assert.Empty(t, subjects)
}

func TestThePendingScreenShowsWhoTheProviderProved(t *testing.T) {
	env, _ := signinEnv(t)
	params := siteapi.SiteAuthPendingSignUpGetParams{Reference: signinPendingReference(t, env, fixtures.PendingSignupInvitedIvyID)}

	shown, err := env.SiteAnonymous(t).SiteAuthPendingSignUpGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SitePendingSignup{Provider: "Google", Email: "ivy@gmail.com", Name: "Ivy"}, shown)
}

// The session is a provider login of the time the provider answered, not of the answers. Next time the
// Linked identity signs in without the items (TestSigninKnowsALinkedPersonByTheSubjectAlone).
func TestSubmittingTheAnswersMakesTheUserAndSignsThemIn(t *testing.T) {
	env, _ := signinEnv(t)
	reference := signinPendingReference(t, env, fixtures.PendingSignupOpenID)
	pending, err := env.DB.PendingSignup.Get(t.Context(), fixtures.PendingSignupOpenID)
	require.NoError(t, err)
	form := &siteapi.SiteSigninPendingSubmitInput{Token: reference, SignupItems: []siteapi.SiteSignupItemAnswer{termsTicked, newsUnticked}}

	accepted, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	require.NoError(t, err)
	visitor := userByEmail(t, env, fixtures.PendingSignupOpenEmail)
	session := signinSessionOf(t, env, accepted.SetCookie)
	assert.Equal(t, signinSession{
		UserID: visitor.ID, Epoch: visitor.SessionEpoch, Method: sessions.MethodProvider, ProviderLoginAt: pending.CreatedAt.UTC().Truncate(time.Second),
	}, session)
	assert.Equal(t, pending.Name, visitor.Name)
	assert.NotNil(t, visitor.EmailVerifiedAt)
	assert.NotNil(t, visitor.EmailProvenAt)
	assert.NotNil(t, visitor.SignupSurveyDueAt, "the Sign-up survey is owed")
	assert.Empty(t, visitor.PasswordHash)
	subjects := signinSubjectsOf(t, env, visitor.ID)
	assert.Equal(t, []string{pending.Provider + " " + pending.Subject}, subjects)
	memberships := signupMemberships(t, env, visitor.ID)
	assert.Empty(t, memberships, "no Workspace before the Organization is named")
	decided := decidedBy(t, env, visitor.ID)
	assert.Equal(t, screenAnswers, decided)
	assert.Empty(t, env.SystemMail.Messages())
	_, err = signinLinks(env).PendingSignup(t.Context(), reference)
	assert.ErrorIs(t, err, users.ErrPendingSignupGone, "the answers are given once")
}

// The provider's proof wins over a Sign-up nobody proved: the stranger's pending password goes, and
// everything before it. The Invitation to the address waits on.
func TestSubmittingTheAnswersTakesTheUnverifiedUserOver(t *testing.T) {
	env, _ := signinEnv(t)
	form := &siteapi.SiteSigninPendingSubmitInput{
		Token:       signinPendingReference(t, env, fixtures.PendingSignupOfUllaID),
		SignupItems: []siteapi.SiteSignupItemAnswer{termsTicked, newsUnticked},
	}

	accepted, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	require.NoError(t, err)
	session := signinSessionOf(t, env, accepted.SetCookie)
	assert.Equal(t, int64(fixtures.SignetUnverifiedUllaID), session.UserID)
	assert.Equal(t, int64(1), session.Epoch)
	same := signupUserIDs(t, env, fixtures.SignetUnverifiedUllaEmail)
	assert.Equal(t, []int64{fixtures.SignetUnverifiedUllaID}, same, "the same row, no duplicate")
	ulla := env.User(t, fixtures.SignetUnverifiedUllaID)
	assert.NotNil(t, ulla.EmailVerifiedAt)
	assert.NotNil(t, ulla.EmailProvenAt)
	assert.Empty(t, ulla.PasswordHash)
	assert.Equal(t, "Ulla at Google", ulla.Name)
	assert.Equal(t, int64(1), ulla.SessionEpoch)
	memberships := signupMemberships(t, env, fixtures.SignetUnverifiedUllaID)
	assert.Empty(t, memberships, "no Workspace, as after a verify link")
	decided := decidedBy(t, env, fixtures.SignetUnverifiedUllaID)
	assert.Equal(t, screenAnswers, decided)
	invited := signinPendingInvitations(t, env, fixtures.SignetUnverifiedUllaEmail)
	assert.Equal(t, []int64{fixtures.InvitationSignetUllaID}, invited)
	assert.Empty(t, env.SystemMail.Messages(), "the address's owner is the one signing in")
}

func TestSubmittingTheAnswersAcceptsTheInvitationTheSignInBeganFrom(t *testing.T) {
	env, _ := signinEnv(t)
	form := &siteapi.SiteSigninPendingSubmitInput{
		Token: signinPendingReference(t, env, fixtures.PendingSignupInvitedIvyID), SignupItems: testhelper.RequiredSignupAnswers(),
	}

	accepted, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	require.NoError(t, err)
	ivy := userByEmail(t, env, "ivy@gmail.com")
	session := signinSessionOf(t, env, accepted.SetCookie)
	assert.Equal(t, ivy.ID, session.UserID)
	roles := signinRolesIn(t, env, ivy.ID, fixtures.SignetID)
	assert.Equal(t, []string{"admin"}, roles, "the Membership has the invited Role")
	joined, err := env.Unscoped.Membership.Query().Where(membership.UserID(ivy.ID)).QueryWorkspace().Select(workspace.FieldName).Strings(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []string{fixtures.SignetName}, joined, "the invited Workspace, and none of their own")
	invited := signinPendingInvitations(t, env, "ivy@gmail.com")
	assert.Empty(t, invited)
	assert.Nil(t, ivy.SignupSurveyDueAt, "the Sign-up survey is never asked of an invited User")
}

// The answers can be corrected: the pending sign-up stays open.
func TestSubmittingWithoutTheRequiredAcceptanceMakesNobody(t *testing.T) {
	env, _ := signinEnv(t)
	reference := signinPendingReference(t, env, fixtures.PendingSignupOpenID)
	form := &siteapi.SiteSigninPendingSubmitInput{Token: reference, SignupItems: []siteapi.SiteSignupItemAnswer{newsUnticked, termsUnticked}}

	_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, siteapi.SiteErrorFields{"signupItems[1].accepted": "tick this box to sign up"}, refused.Fields)
	made := signupUserIDs(t, env, fixtures.PendingSignupOpenEmail)
	assert.Empty(t, made)
	_, err = signinLinks(env).PendingSignup(t.Context(), reference)
	assert.NoError(t, err)
}

func TestSubmittingAPendingSignUpThatNoLongerStandsMakesNobody(t *testing.T) {
	env, _ := signinEnv(t)
	for name, reference := range map[string]string{
		"expired": signinPendingReference(t, env, fixtures.PendingSignupExpiredID),
		"forged":  "not-a-reference",
	} {
		t.Run(name, func(t *testing.T) {
			form := &siteapi.SiteSigninPendingSubmitInput{Token: reference, SignupItems: testhelper.RequiredSignupAnswers()}

			_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			made := signupUserIDs(t, env, fixtures.PendingSignupExpiredEmail)
			assert.Empty(t, made)
		})
	}
}

// Whoever verified the address while the screen waited keeps the account as it is.
func TestATakeoverIsGoneOnceThePersonWhoSignedUpVerifiesTheAddress(t *testing.T) {
	env, _ := signinEnv(t)
	form := &siteapi.SiteSigninPendingSubmitInput{
		Token: signinPendingReference(t, env, fixtures.PendingSignupOfSiaID), SignupItems: testhelper.RequiredSignupAnswers(),
	}

	_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpAccept(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	sia := env.User(t, fixtures.SignetOwnerSiaID)
	assert.Equal(t, fixtures.SignetOwnerSiaName, sia.Name)
	assert.Equal(t, int64(0), sia.SessionEpoch)
	assertSigninPassword(t, env, fixtures.SignetOwnerSiaID, fixtures.SignetOwnerSiaPassword)
	subjects := signinSubjectsOf(t, env, fixtures.SignetOwnerSiaID)
	assert.Empty(t, subjects)
}

func TestThePendingScreenOfAnExpiredSignUpIsRefused(t *testing.T) {
	env, _ := signinEnv(t)
	params := siteapi.SiteAuthPendingSignUpGetParams{Reference: signinPendingReference(t, env, fixtures.PendingSignupExpiredID)}

	_, err := env.SiteAnonymous(t).SiteAuthPendingSignUpGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestDecliningLeavesNoUserAndNoPendingSignup(t *testing.T) {
	env, _ := signinEnv(t)
	reference := signinPendingReference(t, env, fixtures.PendingSignupOpenID)

	err := env.SiteAnonymous(t).SiteAuthPendingSignUpDecline(t.Context(), &siteapi.SiteSigninPendingDeclineInput{Token: reference})

	require.NoError(t, err)
	made := signupUserIDs(t, env, fixtures.PendingSignupOpenEmail)
	assert.Empty(t, made)
	_, err = signinLinks(env).PendingSignup(t.Context(), reference)
	assert.ErrorIs(t, err, users.ErrPendingSignupGone)
}

// Declining again, or once it expired, changes nothing.
func TestDecliningASignUpThatIsGoneIsNoError(t *testing.T) {
	env, _ := signinEnv(t)
	form := &siteapi.SiteSigninPendingDeclineInput{Token: signinPendingReference(t, env, fixtures.PendingSignupExpiredID)}

	err := env.SiteAnonymous(t).SiteAuthPendingSignUpDecline(t.Context(), form)

	assert.NoError(t, err)
}

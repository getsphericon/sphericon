package site_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	entmembership "github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

var acmeID = testhelper.EID[siteapi.EntityID](fixtures.AcmeID)

// makeJoinLink has c create the Join link of the Workspace, ticking "Tell me when someone joins" as
// asked, and returns it with its raw token. A test that only needs a standing link uses a fixture's
// (fixtures.JoinLinkAcmeToken); this is for the tests whose subject is making a link.
func makeJoinLink(t *testing.T, c *siteapi.Client, workspace siteapi.EntityID, notifyMe bool) (link *siteapi.SiteJoinLinkResource, token string) {
	t.Helper()
	// test writes: creating the link is the operation under test of every caller
	link, err := c.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: notifyMe}, siteapi.SiteJoinLinkCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	linkURL, ok := link.URL.Get()
	require.True(t, ok, "the created link carries its URL")
	return link, linkURL[strings.LastIndex(linkURL, "/")+1:]
}

func ownerClient(t *testing.T, env *testhelper.TestEnv) *siteapi.Client {
	t.Helper()
	return env.SiteActor(t, fixtures.OwnerJohnEmail)
}

// joinSignUp signs a new person up from a Join link, from a browser that is not kept, and returns
// the token of the verification mail, "" when none was sent.
func joinSignUp(t *testing.T, env *testhelper.TestEnv, token, email string) error {
	t.Helper()
	// test writes: the sign-up from a link is the operation under test: every caller asserts who is a member afterwards
	_, err := env.SiteAnonymous(t).SiteAuthSignUpsCreate(t.Context(), &siteapi.SiteSignUpInput{
		Name: "Link Joiner", Email: siteapi.EmailAddress(email), Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(), JoinLink: siteapi.NewOptString(token),
	})
	return err
}

// verifyJoiner follows the last verification mail's link and returns the person's session.
func verifyJoiner(t *testing.T, env *testhelper.TestEnv) signedUp {
	t.Helper()
	_, body := lastSystemEmail(t, env)
	// test writes: the verify link is when the Membership of a join by link is made, the operation under test
	ok, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), &siteapi.SiteVerifyEmailInput{
		Token: tokenFromEmail(t, body), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers(),
	}, siteapi.SiteAuthEmailVerificationsCreateParams{})
	require.NoError(t, err)
	cookie, err := http.ParseSetCookie(ok.SetCookie)
	require.NoError(t, err)
	return signedUp{client: env.SiteWithToken(t, cookie.Value), landing: ok.Response.LandingWorkspaceID}
}

func linkJoiner(email string) memberFacts {
	return memberFacts{Email: email, Role: siteapi.SiteMembershipRoleMember, Source: siteapi.SiteMembershipSourceLink}
}

func TestAWorkspaceHasNoJoinLinkUntilAManagerMakesOneAndANewOneEndsTheOld(t *testing.T) {
	env := testhelper.Setup(t)
	// Pied Piper is a fixture Workspace with no Join link.
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	piperID := testhelper.EID[siteapi.EntityID](fixtures.PiedPiperID)

	none, err := dora.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceID: piperID})
	require.NoError(t, err)
	assert.False(t, none.URL.IsSet())

	first, firstToken := makeJoinLink(t, dora, piperID, true)
	read, err := dora.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceID: piperID})
	require.NoError(t, err)
	assert.Equal(t, first.URL, read.URL, "the link is shown again to copy")
	assert.True(t, read.NotifyMe.Value)
	expires := read.ExpiresAt.Value
	assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), time.Time(expires), time.Minute)

	second, secondToken := makeJoinLink(t, dora, piperID, false)
	assert.NotEqual(t, firstToken, secondToken)
	assert.False(t, second.NotifyMe.Value)
	_, err = env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: firstToken})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	found, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: secondToken})
	require.NoError(t, err)
	assert.Equal(t, fixtures.PiedPiperName, found.WorkspaceName)

	creates := entriesNamed(t, env, fixtures.SoleOwnerDoraEmail, piperID, events.ActionJoinLinkCreate)
	assert.Equal(t, []string{events.ActionJoinLinkCreate, events.ActionJoinLinkCreate}, actionsOf(creates), "making and replacing the link are audited")
}

func TestRevokingTheJoinLinkEndsItAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	token := fixtures.JoinLinkAcmeToken

	// test writes: revoking is the operation under test
	require.NoError(t, owner.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceID: acmeID}))

	_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	testhelper.SiteRefusal(t, owner.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceID: acmeID}), http.StatusNotFound)
	revokes := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionJoinLinkRevoke)
	assert.Equal(t, []string{events.ActionJoinLinkRevoke}, actionsOf(revokes), "only the revoke that ended a link is audited")
}

func TestAMemberWithoutMembersManageCannotMakeReadOrRevokeTheJoinLink(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := mary.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceID: acmeID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = mary.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: true}, siteapi.SiteJoinLinkCreateParams{WorkspaceID: acmeID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	testhelper.SiteRefusal(t, mary.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceID: acmeID}), http.StatusForbidden)
}

func TestASignedInVerifiedUserJoinsAtOnceAsAMemberAndAnExistingMemberJoinsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.JoinLinkAcmeToken
	newbie := signUp(t, env, "newbie@example.com")

	// test writes: following the link while signed in is the operation under test
	joined, err := newbie.client.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, acmeID, joined.WorkspaceID)
	again, err := newbie.client.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, acmeID, again.WorkspaceID)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionMembershipLinkJoin)
	require.Equal(t, []string{events.ActionMembershipLinkJoin}, actionsOf(got), "the second follow joins nobody and records nothing")
	assert.Equal(t, "New Colleague", got[0].Actor.Name.Value, "the joiner is the actor")
	assert.Equal(t, "user", string(got[0].Actor.Kind))
	diff := jsonOf(t, got[0].Diff.Value)
	assert.Contains(t, diff, fmt.Sprintf(`"created_by":{"to":%d}`, fixtures.AdminAliceID), "the link's creator is in the diff")
}

func TestFollowingTheJoinLinkNeedsASession(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.JoinLinkAcmeToken

	_, err := env.SiteAnonymous(t).SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

func TestAPersonSignsUpFromTheLinkJoinsWhenTheAddressIsVerifiedAndMakesNoWorkspaceOfTheirOwn(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.JoinLinkAcmeToken

	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)
	before := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com")
	assert.Empty(t, before, "nobody is a member before the address is verified")
	joiner := verifyJoiner(t, env)

	assert.Equal(t, acmeID, joiner.landing)
	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{fixtures.AcmeName}, names, "no Workspace of their own")
	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
}

func TestAPersonWhoSignsUpFromTheLinkOnAnInstanceWithVerificationOffJoinsAtSignUp(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(verificationOff))
	token := fixtures.JoinLinkAcmeToken

	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
}

func TestTheLinkOpensAClosedSignUpAndNothingElseDoes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
	token := fixtures.JoinLinkAcmeToken

	err := joinSignUp(t, env, "", "stranger@example.com")
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
}

func TestAClosedSignUpFromTheLinkStillPassesTheBotCheck(t *testing.T) {
	env, fake := guardedEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
	token := fixtures.JoinLinkAcmeToken
	signUpFromLink := func(botToken string) *httptest.ResponseRecorder {
		body := map[string]any{"name": "Link Joiner", "email": "bot@example.com", "password": formPassword, "joinLink": token, "signupItems": testhelper.RequiredSignupAnswers()}
		if botToken != "" {
			body["turnstileToken"] = botToken
		}
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/sign-ups", strings.NewReader(string(raw)))
		req.Header.Set("Content-Type", "application/json")
		return env.Serve(req)
	}

	refused := signUpFromLink("")
	require.Equal(t, http.StatusBadRequest, refused.Code, refused.Body.String())
	nobodyHolds(t, env, "bot@example.com")
	accepted := signUpFromLink(fake.Pass("sign_up"))
	require.Less(t, accepted.Code, 300, accepted.Body.String())
	botMembers := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "bot@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("bot@example.com")}, botMembers)
}

// endingsOfALink are the ways Acme's standing Join link ends before a person verifies the address
// they signed up from it with: the operations whose effect on the pending verification is under test.
func endingsOfALink() map[string]func(t *testing.T, env *testhelper.TestEnv) {
	return map[string]func(t *testing.T, env *testhelper.TestEnv){
		"revoked": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the revocation is what ends the link, the operation whose effect on the pending verification every caller asserts
			revokeErr := ownerClient(t, env).SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceID: acmeID})
			require.NoError(t, revokeErr)
		},
		"replaced": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			// test writes: the replacement is what ends the link, the operation whose effect on the pending verification every caller asserts
			makeJoinLink(t, ownerClient(t, env), acmeID, false)
		},
	}
}

func TestALinkRevokedOrReplacedBeforeTheAddressIsVerifiedAdmitsNobody(t *testing.T) {
	for name, endIt := range endingsOfALink() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			token := fixtures.JoinLinkAcmeToken
			signUpErr := joinSignUp(t, env, token, "newbie@example.com")
			require.NoError(t, signUpErr)
			endIt(t, env)

			joiner := verifyJoiner(t, env)

			members := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com")
			assert.Empty(t, members)
			names := joiner.workspaceNames(t)
			assert.Equal(t, []string{"Personal"}, names, "the verification stands, with a Workspace of their own")
		})
	}
}

func TestALinkRevokedOrReplacedBeforeTheAddressIsVerifiedLeavesAClosedInstanceNoAccountItWouldHaveRefused(t *testing.T) {
	for name, endIt := range endingsOfALink() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = true }))
			signUpErr := joinSignUp(t, env, fixtures.JoinLinkAcmeToken, "newbie@example.com")
			require.NoError(t, signUpErr)
			endIt(t, env)
			_, body := lastSystemEmail(t, env)

			// test writes: following the verify link is the operation under test
			_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), &siteapi.SiteVerifyEmailInput{
				Token: tokenFromEmail(t, body), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers(),
			}, siteapi.SiteAuthEmailVerificationsCreateParams{})

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			verified, err := env.Unscoped.User.Query().Where(entuser.Email("newbie@example.com"), entuser.EmailVerifiedAtNotNil()).Exist(t.Context())
			require.NoError(t, err)
			assert.False(t, verified, "the verification was refused: they are not a User of the Instance")
			members := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com")
			assert.Empty(t, members)
		})
	}
}

// resendLena asks for a fresh verification mail for LinkedUnverifiedLena, who signed up from Soylent's
// Join link, which ended before she verified.
func resendLena(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	// test writes: the resend is how she gets a verification mail, whose link is the operation under test
	_, err := env.SiteAnonymous(t).SiteAuthVerificationEmailsCreate(t.Context(),
		&siteapi.SiteResendVerificationInput{Email: fixtures.LinkedUnverifiedLenaEmail})
	require.NoError(t, err)
}

func TestALinkThatEndedBeforeTheAddressIsVerifiedAdmitsNobodyAndOnAnOpenInstanceTheVerificationStands(t *testing.T) {
	env := testhelper.Setup(t)
	resendLena(t, env)

	joiner := verifyJoiner(t, env)

	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names, "an ordinary new User, admitted to no Workspace by the ended link")
}

func TestALinkThatEndedBeforeTheAddressIsVerifiedLeavesAClosedInstanceNoAccountItWouldHaveRefused(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = true }))
	resendLena(t, env)
	_, body := lastSystemEmail(t, env)

	// test writes: following the verify link is the operation under test
	_, err := env.SiteAnonymous(t).SiteAuthEmailVerificationsCreate(t.Context(), &siteapi.SiteVerifyEmailInput{
		Token: tokenFromEmail(t, body), Password: siteapi.NewOptString(formPassword), SignupItems: testhelper.RequiredSignupAnswers(),
	}, siteapi.SiteAuthEmailVerificationsCreateParams{})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	lena, err := env.Unscoped.User.Query().Where(entuser.ID(fixtures.LinkedUnverifiedLenaID)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, lena.EmailVerifiedAt, "the verification was refused: she is not a User of the Instance")
	held := workspaceNamesOf(t, env, fixtures.LinkedUnverifiedLenaEmail)
	assert.Empty(t, held, "and holds no Workspace, Soylent's or her own")
}

func TestASuspendedWorkspaceOrOneInItsDeletionWindowAdmitsNobodyByLink(t *testing.T) {
	t.Run("suspended", func(t *testing.T) {
		env := testhelper.Setup(t)
		token := fixtures.JoinLinkFrozenToken

		_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})

		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		testhelper.SiteRefusal(t, joinSignUp(t, env, token, "newbie@example.com"), http.StatusNotFound)
	})
	t.Run("in its deletion window", func(t *testing.T) {
		env := testhelper.Setup(t)
		token := fixtures.JoinLinkDoomedToken

		_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})

		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		testhelper.SiteRefusal(t, joinSignUp(t, env, token, "newbie@example.com"), http.StatusNotFound)
	})
}

func TestADeactivatedMemberFollowingTheLinkIsNotAdmittedAndToldWhy(t *testing.T) {
	env := testhelper.Setup(t)
	lou := env.SiteActor(t, fixtures.InitechLapsedLouEmail)

	_, err := lou.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: fixtures.JoinLinkInitechToken})

	problem := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, "Your access to this Workspace was removed. Ask an Owner or Admin.", testhelper.SiteMessage(problem))
	ids := workspaceIDs(t, lou)
	assert.NotContains(t, ids, testhelper.EID[siteapi.EntityID](fixtures.InitechID))
}

func TestAJoinByLinkSendsTheNoticeToTheCreatorWhoTickedItAndNobodyElse(t *testing.T) {
	env := testhelper.Setup(t)
	token := fixtures.JoinLinkAcmeToken
	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)
	verifyJoiner(t, env)

	notices := joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail)
	assert.Equal(t, []string{"Link Joiner joined " + fixtures.AcmeName}, notices[fixtures.AdminAliceEmail])
	assert.Empty(t, notices[fixtures.OwnerJohnEmail], "another manager is not told")
	assert.Contains(t, env.SystemMail.To(fixtures.AdminAliceEmail)[0].Text, "the join link")
	for _, m := range env.SystemMail.To("newbie@example.com") {
		assert.NotContains(t, m.Text, "joined", "the joiner is told nothing of their own join")
	}
}

func TestNobodyIsToldOfAJoinByLinkWhenTheBoxWasUnticked(t *testing.T) {
	env := testhelper.Setup(t)
	signUpErr := joinSignUp(t, env, fixtures.JoinLinkGlobexToken, "newbie@example.com")
	require.NoError(t, signUpErr)
	verifyJoiner(t, env)

	assert.Empty(t, joinNotices(env, fixtures.OwnerJaneEmail))
}

func TestTheNoticeOfAJoinByLinkGoesToTheCreatorOfTheLinkTheyJoinedByNotOfTheCurrentOne(t *testing.T) {
	env := testhelper.Setup(t)
	early := signUp(t, env, "early@example.com")
	// test writes: following the link while signed in is the join the Notice is about
	_, err := early.client.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: fixtures.JoinLinkAcmeToken})
	require.NoError(t, err)
	// John replaces Alice's link before the Notice of that join is worked.
	makeJoinLink(t, ownerClient(t, env), acmeID, true)

	notices := joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail)

	assert.Equal(t, []string{"New Colleague joined " + fixtures.AcmeName}, notices[fixtures.AdminAliceEmail], "Alice made the link they joined by")
	assert.Empty(t, notices[fixtures.OwnerJohnEmail], "John made the link standing now, not the one they joined by")
}

func TestNobodyIsToldOfAJoinByLinkWhenItsCreatorHasLostAccess(t *testing.T) {
	env := testhelper.Setup(t)
	signUpErr := joinSignUp(t, env, fixtures.JoinLinkInitechToken, "newbie@example.com")
	require.NoError(t, signUpErr)
	verifyJoiner(t, env)

	assert.Empty(t, joinNotices(env, fixtures.InitechOwnerOlgaEmail, fixtures.InitechCoOwnerOwenEmail, fixtures.InitechAdminAdaEmail, fixtures.InitechLapsedLouEmail))
}

// signInFromJoinLink is the round trip of a person who follows a Join link and chooses the provider
// (`start` carries the link's token), answered by the callback itself.
func signInFromJoinLink(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity, token string) testhelper.Reply {
	t.Helper()
	resp := b.Get(t, signinStartPath+"?"+url.Values{"join": {token}}.Encode())
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return b.AnswerPending(t, b.Get(t, fake.Authorize(t, resp.Header.Get("Location"), who)))
}

func TestANewPersonJoinsByLinkThroughASignInProviderOnAClosedInstanceAndMakesNoWorkspaceOfTheirOwn(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	token := fixtures.JoinLinkAcmeToken
	b := env.NewRedirectBrowser(t)

	resp := signInFromJoinLink(t, fake, b, newcomer, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email))
	assert.Equal(t, []memberFacts{linkJoiner(newcomer.Email)}, members)
	names := workspaceNamesOf(t, env, newcomer.Email)
	assert.Equal(t, []string{fixtures.AcmeName}, names, "only the Workspace they joined")
}

func TestAnExistingUserJoinsByLinkThroughASignInProvider(t *testing.T) {
	env, fake := signinEnv(t)
	token := fixtures.JoinLinkAcmeToken
	b := env.NewRedirectBrowser(t)
	signInWith(t, fake, b, newcomer, "")
	before := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email)
	require.Empty(t, before)

	signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email))
	assert.Equal(t, []memberFacts{linkJoiner(newcomer.Email)}, members)
}

func TestAProviderSignInFromAnEndedLinkIsRefusedAndCreatesNothing(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	token := fixtures.JoinLinkSoylentEndedToken

	resp := signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	code := refusalCode(t, resp, "/join/"+token)
	assert.Equal(t, signinreason.JoinLinkInvalid, code)
	exists := userExists(t, env, newcomer.Email)
	assert.False(t, exists)
}

func TestAProviderSignInFromTheLinkOfADeactivatedMemberIsRefused(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	owner := ownerClient(t, env)
	token := fixtures.JoinLinkAcmeToken
	signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)
	joined := acmeMembersNamed(acmeMembers(t, owner), newcomer.Email)
	require.Equal(t, []memberFacts{linkJoiner(newcomer.Email)}, membershipFacts(joined))
	// test writes: the Deactivation is the state under test
	_, err := owner.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acmeID, MembershipID: joined[0].ID})
	require.NoError(t, err)

	resp := signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	code := refusalCode(t, resp, "/join/"+token)
	assert.Equal(t, signinreason.AccessRemoved, code)
}

// actionsOf is the actions of Audit entries, in order.
func actionsOf(entries []siteapi.AuditEntryResource) []string {
	return lo.Map(entries, func(e siteapi.AuditEntryResource, _ int) string { return string(e.Action) })
}

// jsonOf is the JSON of an Audit entry's diff.
func jsonOf(t *testing.T, v any) string {
	t.Helper()
	raw, err := json.Marshal(v)
	require.NoError(t, err)
	return string(raw)
}

// workspaceNamesOf is the names of the Workspaces the person with the address holds a Membership in.
func workspaceNamesOf(t *testing.T, env *testhelper.TestEnv, email string) []string {
	t.Helper()
	members, err := env.Unscoped.Membership.Query().
		Where(entmembership.HasUserWith(entuser.Email(emailaddress.Address(email)))).
		WithWorkspace().
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(members, func(m *ent.Membership, _ int) string { return m.Edges.Workspace.Name })
}

// Leaving deletes the Membership (ADR 0318), so the person is a stranger again and the link that is
// still valid admits them like anyone, with source `link`.
func TestAMemberWhoLeftRejoinsByTheLinkThatIsStillValid(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	// test writes: leaving and following the link are the operations under test
	require.NoError(t, mary.SiteWorkspacesDeleteMembership(t.Context(), siteapi.SiteWorkspacesDeleteMembershipParams{WorkspaceID: acmeID}))
	before := workspaceIDs(t, mary)
	require.NotContains(t, before, acmeID)

	joined, err := mary.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: fixtures.JoinLinkAcmeToken})

	require.NoError(t, err)
	assert.Equal(t, acmeID, joined.WorkspaceID)
	after := workspaceIDs(t, mary)
	assert.Contains(t, after, acmeID)
	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), fixtures.MemberMaryEmail))
	assert.Equal(t, []memberFacts{linkJoiner(fixtures.MemberMaryEmail)}, members)
}

// Delete for good ends a Deactivation too: the person may join again like anyone (ADR 0318), by a
// link someone else made. The Join link the removed member had made ends with the removal, by the
// system, and a person following it is told it has ended (ADR 0325).
func TestADeactivatedMemberDeletedForGoodRejoinsByAnotherLinkAndTheirOwnEnded(t *testing.T) {
	env := testhelper.Setup(t)
	lou := env.SiteActor(t, fixtures.InitechLapsedLouEmail)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	initech := testhelper.EID[siteapi.EntityID](fixtures.InitechID)
	// test writes: Delete for good and following the link are the operations under test
	require.NoError(t, olga.SiteMembershipsDelete(t.Context(), siteapi.SiteMembershipsDeleteParams(deactivateParams(fixtures.InitechID, fixtures.InitechLapsedLouMembershipID))))

	_, err := lou.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: fixtures.JoinLinkInitechToken})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	revokes := entriesNamed(t, env, fixtures.InitechOwnerOlgaEmail, initech, events.ActionJoinLinkRevoke)
	assert.Equal(t, []string{events.ActorSystem}, actorKindsOf(revokes), "the system ends the link")

	_, token := makeJoinLink(t, olga, initech, false)
	joined, err := lou.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, initech, joined.WorkspaceID)
	louWorkspaces := workspaceIDs(t, lou)
	assert.Contains(t, louWorkspaces, initech)
}

func membershipOf(t *testing.T, c *siteapi.Client, userEmail string) siteapi.SiteMembershipResource {
	t.Helper()
	members, err := c.SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceID: acmeID})
	require.NoError(t, err)
	found, ok := lo.Find(members, func(m siteapi.SiteMembershipResource) bool { return string(m.Email) == userEmail })
	require.True(t, ok, "the member %s is listed", userEmail)
	return found
}

func deactivate(t *testing.T, c *siteapi.Client, m siteapi.SiteMembershipResource) {
	t.Helper()
	// test writes: the Deactivation is the operation under test of every caller
	_, err := c.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acmeID, MembershipID: m.ID})
	require.NoError(t, err)
}

func TestDeactivatingTheCreatorEndsTheirJoinLinkByTheSystemAndOnlyTheirs(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	_, token := makeJoinLink(t, alice, acmeID, false)

	before := membershipOf(t, owner, fixtures.AdminAliceEmail)
	assert.True(t, before.HasJoinLink, "the list says Alice has a live link")
	john := membershipOf(t, owner, fixtures.OwnerJohnEmail)
	assert.False(t, john.HasJoinLink)

	deactivate(t, owner, before)

	_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	revokes := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionJoinLinkRevoke)
	assert.Equal(t, []string{events.ActorSystem}, actorKindsOf(revokes), "the system ends the link")
	after := membershipOf(t, owner, fixtures.AdminAliceEmail)
	assert.False(t, after.HasJoinLink)
}

func TestDeactivatingAMemberWhoDidNotMakeTheLinkLeavesIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, owner, acmeID, false)

	deactivate(t, owner, membershipOf(t, owner, fixtures.AdminAliceEmail))

	_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})
	require.NoError(t, err)
	revokes := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionJoinLinkRevoke)
	assert.Empty(t, revokes)
	john := membershipOf(t, owner, fixtures.OwnerJohnEmail)
	assert.True(t, john.HasJoinLink)
}

func actorKindsOf(entries []siteapi.AuditEntryResource) []string {
	return lo.Map(entries, func(e siteapi.AuditEntryResource, _ int) string { return string(e.Actor.Kind) })
}

func TestTwoManagersMakingTheJoinLinkAtOnceBothSucceedAndTheLastLinkStands(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := ownerClient(t, env)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	var (
		ownersLink, adminsLink *siteapi.SiteJoinLinkResource
		ownersToken            string
		adminsToken            string
	)
	outcomes := env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.AcmeID),
		testhelper.Writer{Name: "owner", Run: func() error {
			var err error
			// test writes: the concurrent create is the operation under test
			ownersLink, err = owner.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: true}, siteapi.SiteJoinLinkCreateParams{WorkspaceID: acmeID})
			return err
		}},
		testhelper.Writer{Name: "admin", Run: func() error {
			var err error
			// test writes: as above
			adminsLink, err = admin.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: true}, siteapi.SiteJoinLinkCreateParams{WorkspaceID: acmeID})
			return err
		}},
	)
	require.NoError(t, outcomes["owner"])
	require.NoError(t, outcomes["admin"])
	ownersURL, _ := ownersLink.URL.Get()
	ownersToken = ownersURL[strings.LastIndex(ownersURL, "/")+1:]
	adminsURL, _ := adminsLink.URL.Get()
	adminsToken = adminsURL[strings.LastIndex(adminsURL, "/")+1:]

	standing, err := owner.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceID: acmeID})
	require.NoError(t, err)
	assert.Equal(t, adminsLink.URL, standing.URL, "the link made last stands")
	_, err = env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: ownersToken})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	found, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: adminsToken})
	require.NoError(t, err)
	assert.Equal(t, "Acme", found.WorkspaceName)
}

func TestTwoJoinsByOnePersonThroughTheLinkAtOnceBothAnswerAndOneMembershipExists(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	token := fixtures.JoinLinkAcmeToken
	newbie := signUp(t, env, "newbie@example.com")
	person, err := env.DB.User.Query().Where(entuser.Email("newbie@example.com")).Only(t.Context())
	require.NoError(t, err)
	join := func() error {
		// test writes: the concurrent join is the operation under test
		joined, err := newbie.client.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})
		if err == nil {
			assert.Equal(t, acmeID, joined.WorkspaceID)
		}
		return err
	}
	// The first join's Membership is in flight (written, not committed) as the two requests have read
	// that the person has none: both then meet it at the insert.
	release := env.HoldOpen(t, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the first join's Membership in flight is the hold the two requests meet at
		return ts.Membership().Create().SetUserID(person.ID).SetRole(memberrole.Member).SetSource(membershipsource.Link).Exec(t.Context())
	})
	outcomes := env.QueueBehind(t, release,
		testhelper.Writer{Name: "first", Run: join},
		testhelper.Writer{Name: "second", Run: join})
	require.NoError(t, outcomes["first"])
	require.NoError(t, outcomes["second"])

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
}

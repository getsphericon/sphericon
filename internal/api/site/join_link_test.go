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
	entmembership "github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

var acmeID = testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

// makeJoinLink has c create Acme's Join link, ticking "Tell me when someone joins" as asked, and
// returns it with its raw token.
func makeJoinLink(t *testing.T, c *siteapi.Client, notifyMe bool) (link *siteapi.SiteJoinLinkResource, token string) {
	t.Helper()
	// test writes: creating the link is the operation under test of the Join link tests, and every test needs a standing link of its own
	link, err := c.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: notifyMe}, siteapi.SiteJoinLinkCreateParams{WorkspaceId: acmeID})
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
	_, err := env.SiteAnonymous(t).SiteAuthSignUp(t.Context(), &siteapi.SiteSignUpInput{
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
	ok, err := env.SiteAnonymous(t).SiteAuthVerifyEmail(t.Context(), &siteapi.SiteVerifyEmailInput{
		Token: tokenFromEmail(t, body), Password: siteapi.NewOptString(formPassword),
	}, siteapi.SiteAuthVerifyEmailParams{})
	require.NoError(t, err)
	cookie, err := http.ParseSetCookie(ok.SetCookie)
	require.NoError(t, err)
	return signedUp{client: env.SiteWithToken(t, cookie.Value), landing: ok.Response.LandingWorkspaceId}
}

func linkJoiner(email string) memberFacts {
	return memberFacts{Email: email, Role: siteapi.SiteMembershipRoleMember, Source: siteapi.SiteMembershipSourceLink}
}

func TestAWorkspaceHasNoJoinLinkUntilAManagerMakesOneAndANewOneEndsTheOld(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)

	none, err := owner.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceId: acmeID})
	require.NoError(t, err)
	assert.False(t, none.URL.IsSet())

	first, firstToken := makeJoinLink(t, owner, true)
	read, err := owner.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceId: acmeID})
	require.NoError(t, err)
	assert.Equal(t, first.URL, read.URL, "the link is shown again to copy")
	assert.True(t, read.NotifyMe.Value)
	expires := read.ExpiresAt.Value
	assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), time.Time(expires), time.Minute)

	second, secondToken := makeJoinLink(t, env.SiteActor(t, fixtures.AdminAliceEmail), false)
	assert.NotEqual(t, firstToken, secondToken)
	assert.False(t, second.NotifyMe.Value)
	_, err = env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: firstToken})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	found, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: secondToken})
	require.NoError(t, err)
	assert.Equal(t, fixtures.AcmeName, found.WorkspaceName)

	creates := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionJoinLinkCreate)
	assert.Equal(t, []string{events.ActionJoinLinkCreate, events.ActionJoinLinkCreate}, actionsOf(creates), "making and replacing the link are audited")
}

func TestRevokingTheJoinLinkEndsItAndIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, owner, true)

	// test writes: revoking is the operation under test
	require.NoError(t, owner.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceId: acmeID}))

	_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	testhelper.SiteRefusal(t, owner.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceId: acmeID}), http.StatusNotFound)
	revokes := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionJoinLinkRevoke)
	assert.Equal(t, []string{events.ActionJoinLinkRevoke}, actionsOf(revokes), "only the revoke that ended a link is audited")
}

func TestAMemberWithoutMembersManageCannotMakeReadOrRevokeTheJoinLink(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := mary.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceId: acmeID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = mary.SiteJoinLinkCreate(t.Context(), &siteapi.SiteCreateJoinLinkInput{NotifyMe: true}, siteapi.SiteJoinLinkCreateParams{WorkspaceId: acmeID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	testhelper.SiteRefusal(t, mary.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceId: acmeID}), http.StatusForbidden)
}

func TestASignedInVerifiedUserJoinsAtOnceAsAMemberAndAnExistingMemberJoinsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := makeJoinLink(t, ownerClient(t, env), false)
	newbie := signUp(t, env, "newbie@example.com")

	// test writes: following the link while signed in is the operation under test
	joined, err := newbie.client.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, acmeID, joined.WorkspaceId)
	again, err := newbie.client.SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})
	require.NoError(t, err)
	assert.Equal(t, acmeID, again.WorkspaceId)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, acmeID, events.ActionMembershipLinkJoin)
	require.Equal(t, []string{events.ActionMembershipLinkJoin}, actionsOf(got), "the second follow joins nobody and records nothing")
	assert.Equal(t, "New Colleague", got[0].Actor.Name.Value, "the joiner is the actor")
	assert.Equal(t, "user", string(got[0].Actor.Kind))
	diff := jsonOf(t, got[0].Diff.Value)
	assert.Contains(t, diff, fmt.Sprintf(`"created_by":{"to":%d}`, fixtures.OwnerJohnID), "the link's creator is in the diff")
}

func TestFollowingTheJoinLinkNeedsASession(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := makeJoinLink(t, ownerClient(t, env), false)

	_, err := env.SiteAnonymous(t).SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

func TestAPersonSignsUpFromTheLinkJoinsWhenTheAddressIsVerifiedAndMakesNoWorkspaceOfTheirOwn(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := makeJoinLink(t, ownerClient(t, env), false)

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
	_, token := makeJoinLink(t, ownerClient(t, env), false)

	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
}

func TestTheLinkOpensAClosedSignUpAndNothingElseDoes(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
	_, token := makeJoinLink(t, ownerClient(t, env), false)

	err := joinSignUp(t, env, "", "stranger@example.com")
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), "newbie@example.com"))
	assert.Equal(t, []memberFacts{linkJoiner("newbie@example.com")}, members)
}

func TestAClosedSignUpFromTheLinkStillPassesTheBotCheck(t *testing.T) {
	env, fake := guardedEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = false }))
	_, token := makeJoinLink(t, ownerClient(t, env), false)
	signUpFromLink := func(botToken string) *httptest.ResponseRecorder {
		body := map[string]any{"name": "Link Joiner", "email": "bot@example.com", "password": formPassword, "joinLink": token, "signupItems": testhelper.RequiredSignupAnswers()}
		if botToken != "" {
			body["turnstileToken"] = botToken
		}
		raw, err := json.Marshal(body)
		require.NoError(t, err)
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/site/auth/sign-up", strings.NewReader(string(raw)))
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

func TestALinkRevokedOrReplacedBeforeTheAddressIsVerifiedAdmitsNobody(t *testing.T) {
	for name, endIt := range map[string]func(t *testing.T, env *testhelper.TestEnv){
		"revoked": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			revokeErr := ownerClient(t, env).SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceId: acmeID})
			require.NoError(t, revokeErr)
		},
		"replaced": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			makeJoinLink(t, ownerClient(t, env), false)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			_, token := makeJoinLink(t, ownerClient(t, env), false)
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

func TestALinkThatEndedBeforeTheAddressIsVerifiedAdmitsNobodyAndIsNoLinkAtAll(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, owner, false)
	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)

	// test writes: the link's 30 days passing between the sign-up and the verify link (whose own life is shorter) is the state under test
	env.EndJoinLinks(t)
	_, err := env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	joiner := verifyJoiner(t, env)

	members := acmeMembersNamed(acmeMembers(t, owner), "newbie@example.com")
	assert.Empty(t, members)
	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
	current, err := owner.SiteJoinLinkGet(t.Context(), siteapi.SiteJoinLinkGetParams{WorkspaceId: acmeID})
	require.NoError(t, err)
	assert.False(t, current.URL.Set, "an ended link is no link at all")
}

func TestASuspendedWorkspaceOrOneInItsDeletionWindowAdmitsNobodyByLink(t *testing.T) {
	t.Run("suspended", func(t *testing.T) {
		env := testhelper.Setup(t)
		_, token := makeJoinLink(t, ownerClient(t, env), false)
		// test writes: the suspension is the state under test
		_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "abuse report"})
		require.NoError(t, err)

		_, err = env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})

		testhelper.SiteRefusal(t, err, http.StatusNotFound)
		testhelper.SiteRefusal(t, joinSignUp(t, env, token, "newbie@example.com"), http.StatusNotFound)
	})
	t.Run("in its deletion window", func(t *testing.T) {
		env := testhelper.Setup(t)
		owner := ownerClient(t, env)
		_, token := makeJoinLink(t, owner, false)
		_, err := owner.SiteWorkspacesDelete(t.Context(), &siteapi.SiteDeleteWorkspaceInput{Name: fixtures.AcmeName}, siteapi.SiteWorkspacesDeleteParams{WorkspaceId: acmeID})
		require.NoError(t, err)

		_, err = env.SiteAnonymous(t).SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})

		testhelper.SiteRefusal(t, err, http.StatusNotFound)
	})
}

func TestADeactivatedMemberFollowingTheLinkIsNotAdmittedAndToldWhy(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, owner, false)
	// test writes: the Deactivation is the state under test
	_, err := owner.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID))
	require.NoError(t, err)

	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SitePublicJoinLinksAccept(t.Context(), siteapi.SitePublicJoinLinksAcceptParams{Token: token})

	problem := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	assert.Equal(t, "Your access to this Workspace was removed. Ask an Owner or Admin.", problem.Detail.Value)
	ids := workspaceIDs(t, env.SiteActor(t, fixtures.MemberMaryEmail))
	assert.NotContains(t, ids, acmeID)
}

func TestAJoinByLinkSendsTheNoticeToTheCreatorWhoTickedItAndNobodyElse(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := makeJoinLink(t, env.SiteActor(t, fixtures.AdminAliceEmail), true)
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
	_, token := makeJoinLink(t, ownerClient(t, env), false)
	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)
	verifyJoiner(t, env)

	assert.Empty(t, joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail))
}

func TestNobodyIsToldOfAJoinByLinkWhenItsCreatorHasLostAccess(t *testing.T) {
	env := testhelper.Setup(t)
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, env.SiteActor(t, fixtures.AdminAliceEmail), true)
	// test writes: the creator losing access is the state under test: the Notice is decided when the event is handled
	_, err := owner.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.AcmeID, fixtures.AcmeAdminMembershipID))
	require.NoError(t, err)
	signUpErr := joinSignUp(t, env, token, "newbie@example.com")
	require.NoError(t, signUpErr)
	verifyJoiner(t, env)

	assert.Empty(t, joinNotices(env, fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail))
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
	_, token := makeJoinLink(t, ownerClient(t, env), false)
	b := env.NewRedirectBrowser(t)

	resp := signInFromJoinLink(t, fake, b, newcomer, token)

	assert.Equal(t, "/", resp.Header.Get("Location"))
	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email))
	assert.Equal(t, []memberFacts{linkJoiner(newcomer.Email)}, members)
	count := workspaceCountOf(t, env, newcomer.Email)
	assert.Equal(t, 1, count, "only the Workspace they joined")
}

func TestAnExistingUserJoinsByLinkThroughASignInProvider(t *testing.T) {
	env, fake := signinEnv(t)
	_, token := makeJoinLink(t, ownerClient(t, env), false)
	b := env.NewRedirectBrowser(t)
	signInWith(t, fake, b, newcomer, "")
	before := acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email)
	require.Empty(t, before)

	signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	members := membershipFacts(acmeMembersNamed(acmeMembers(t, ownerClient(t, env)), newcomer.Email))
	assert.Equal(t, []memberFacts{linkJoiner(newcomer.Email)}, members)
}

func TestAProviderSignInFromARevokedLinkIsRefusedAndCreatesNothing(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, owner, false)
	require.NoError(t, owner.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceId: acmeID}))

	resp := signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)

	code := refusalCode(t, resp, "/join/"+token)
	assert.Equal(t, signinreason.JoinLinkInvalid, code)
	exists := userExists(t, env, newcomer.Email)
	assert.False(t, exists)
}

func TestAProviderSignInFromTheLinkOfADeactivatedMemberIsRefused(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	owner := ownerClient(t, env)
	_, token := makeJoinLink(t, owner, false)
	signInFromJoinLink(t, fake, env.NewRedirectBrowser(t), newcomer, token)
	joined := acmeMembersNamed(acmeMembers(t, owner), newcomer.Email)
	require.Equal(t, []memberFacts{linkJoiner(newcomer.Email)}, membershipFacts(joined))
	// test writes: the Deactivation is the state under test
	_, err := owner.SiteMembershipsDeactivate(t.Context(), siteapi.SiteMembershipsDeactivateParams{WorkspaceId: acmeID, ID: joined[0].ID})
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

// workspaceCountOf is how many Workspaces the person with the address holds a Membership in.
func workspaceCountOf(t *testing.T, env *testhelper.TestEnv, email string) int {
	t.Helper()
	n, err := env.Unscoped.Membership.Query().Where(entmembership.HasUserWith(entuser.Email(emailaddress.Address(email)))).Count(t.Context())
	require.NoError(t, err)
	return n
}

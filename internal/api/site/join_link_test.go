package site_test

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joinlink"
	"github.com/getsphericon/sphericon/ent/membership"
	entuser "github.com/getsphericon/sphericon/ent/user"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/joinlinks"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/kernel/pagelinks"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/signinreason"
)

var acmeID = eid(fixtures.AcmeID)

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

// joinSignUp signs a new person up from a Join link, from a browser that is not kept.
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

// signInFromJoinLink is the round trip of a person who follows a Join link and chooses the provider
// (`start` carries the link's token), answered by the callback itself.
func signInFromJoinLink(t *testing.T, fake *testhelper.FakeSignin, b *testhelper.RedirectBrowser, who testhelper.SigninIdentity, token string) testhelper.Reply {
	t.Helper()
	resp := b.Get(t, signinStartPath+"?"+url.Values{"join": {token}}.Encode())
	require.Equal(t, http.StatusFound, resp.StatusCode)
	return b.AnswerPending(t, b.Get(t, fake.Authorize(t, resp.Header.Get("Location"), who)))
}

// workspaceNamesOf is the names of the Workspaces the person with the address holds a Membership in.
func workspaceNamesOf(t *testing.T, env *testhelper.TestEnv, email string) []string {
	t.Helper()
	members, err := env.Unscoped.Membership.Query().
		Where(membership.HasUserWith(entuser.Email(emailaddress.Address(email)))).
		WithWorkspace().
		All(t.Context())
	require.NoError(t, err)
	return lo.Map(members, func(m *ent.Membership, _ int) string { return m.Edges.Workspace.Name })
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

func actorKindsOf(entries []*events.AuditEntry) []string {
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Actor.Kind })
}

// joinLinkOf is the Workspace's stored Join link, nil when it has none.
func joinLinkOf(t *testing.T, env *testhelper.TestEnv, workspaceID int64) *ent.JoinLink {
	t.Helper()
	found, err := env.Unscoped.JoinLink.Query().Where(joinlink.WorkspaceID(workspaceID)).Only(t.Context())
	require.NoError(t, ent.MaskNotFound(err))
	return found
}

// joinedBy is how the person with the address got into each Workspace they hold a Membership in.
func joinedBy(t *testing.T, env *testhelper.TestEnv, email string) map[int64]membershipsource.Source {
	t.Helper()
	held, err := env.Unscoped.Membership.Query().Where(membership.HasUserWith(entuser.Email(emailaddress.Address(email)))).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(held, func(m *ent.Membership) (int64, membershipsource.Source) { return m.WorkspaceID, m.Source })
}

// followLink joins the Workspace of the Join link with token, as c.
func followLink(ctx context.Context, c *siteapi.Client, token string) (*siteapi.SiteJoinedWorkspace, error) {
	// test writes: following the link is the operation under test: every caller asserts who joined or the refusal
	return c.SitePublicJoinLinksAccept(ctx, siteapi.SitePublicJoinLinksAcceptParams{Token: token})
}

// verificationLinkOf is the token of the verification link the User would be mailed.
func verificationLinkOf(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	unverified := env.DB.User.GetX(t.Context(), userID)
	token, err := testhelper.Module[*users.Links](env).VerificationLink(unverified)
	require.NoError(t, err)
	return token
}

// closedWithVerification is an Instance whose sign-up is closed and which verifies addresses.
func closedWithVerification(t *testing.T) *testhelper.TestEnv {
	t.Helper()
	return testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(func(c *config.Config) { c.RequireEmailVerification = true }))
}

func TestSiteJoinLinkGetShowsTheStandingLinkAgain(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinLinkGetParams{WorkspaceID: acmeID}

	link, err := john.SiteJoinLinkGet(t.Context(), params)

	require.NoError(t, err)
	token := path.Base(link.URL.Value)
	assert.Equal(t, fixtures.JoinLinkAcmeToken, token)
	assert.True(t, link.NotifyMe.Value)
}

func TestSiteJoinLinkGetOfAWorkspaceWithoutOneIsEmpty(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	params := siteapi.SiteJoinLinkGetParams{WorkspaceID: eid(fixtures.PiedPiperID)}

	link, err := dora.SiteJoinLinkGet(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, link.URL.Set)
}

// Globex has a link already, which the new one replaces: a Workspace has one Join link.
func TestSiteJoinLinkCreateMakesTheOneLinkOfTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		notify      bool
	}{
		"the first":       {fixtures.SoleOwnerDoraEmail, fixtures.PiedPiperID, true},
		"in place of one": {fixtures.OwnerJaneEmail, fixtures.GlobexID, false},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.email)
			params := siteapi.SiteJoinLinkCreateParams{WorkspaceID: eid(tc.workspaceID)}
			form := &siteapi.SiteCreateJoinLinkInput{NotifyMe: tc.notify}

			link, err := owner.SiteJoinLinkCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, tc.notify, link.NotifyMe.Value)
			ends := time.Time(link.ExpiresAt.Value)
			assert.WithinDuration(t, time.Now().Add(30*24*time.Hour), ends, time.Minute)
			stored := joinLinkOf(t, env, tc.workspaceID)
			assert.Equal(t, credentials.HashSecret(path.Base(link.URL.Value)), stored.TokenHash)
			creates := env.AuditEntries(t, tc.workspaceID, auditaction.JoinLinkCreate)
			createdBy := actorKindsOf(creates)
			assert.Equal(t, []string{events.ActorUser}, createdBy)
		})
	}
}

func TestSiteJoinLinkRevokeEndsTheLink(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteJoinLinkRevokeParams{WorkspaceID: acmeID}

	err := john.SiteJoinLinkRevoke(t.Context(), params)

	require.NoError(t, err)
	link := joinLinkOf(t, env, fixtures.AcmeID)
	assert.Nil(t, link)
	revokes := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinLinkRevoke)
	revokedBy := actorKindsOf(revokes)
	assert.Equal(t, []string{events.ActorUser}, revokedBy)
}

func TestSiteJoinLinkRevokeWithNoLinkRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	dora := env.SiteActor(t, fixtures.SoleOwnerDoraEmail)
	params := siteapi.SiteJoinLinkRevokeParams{WorkspaceID: eid(fixtures.PiedPiperID)}

	err := dora.SiteJoinLinkRevoke(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	revokes := env.AuditEntries(t, fixtures.PiedPiperID, auditaction.JoinLinkRevoke)
	assert.Empty(t, revokes)
}

func TestAMemberDoesNotManageTheJoinLink(t *testing.T) {
	env := testhelper.Setup(t)

	for name, call := range map[string]func(ctx context.Context, mary *siteapi.Client) error{
		"by reading it": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteJoinLinkGet(ctx, siteapi.SiteJoinLinkGetParams{WorkspaceID: acmeID})
			return err
		},
		"by making one": func(ctx context.Context, mary *siteapi.Client) error {
			_, err := mary.SiteJoinLinkCreate(ctx, &siteapi.SiteCreateJoinLinkInput{NotifyMe: true}, siteapi.SiteJoinLinkCreateParams{WorkspaceID: acmeID})
			return err
		},
		"by revoking it": func(ctx context.Context, mary *siteapi.Client) error {
			return mary.SiteJoinLinkRevoke(ctx, siteapi.SiteJoinLinkRevokeParams{WorkspaceID: acmeID})
		},
	} {
		t.Run(name, func(t *testing.T) {
			mary := env.SiteActor(t, fixtures.MemberMaryEmail)

			err := call(t.Context(), mary)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			link := joinLinkOf(t, env, fixtures.AcmeID)
			require.NotNil(t, link)
			assert.Equal(t, int64(fixtures.JoinLinkAcmeID), link.ID)
		})
	}
}

func TestSitePublicJoinLinksLookupNamesTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicJoinLinksLookupParams{Token: fixtures.JoinLinkTidewaterMillToken}

	found, err := visitor.SitePublicJoinLinksLookup(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, fixtures.TidewaterMillName, found.WorkspaceName)
}

// The joiner is the actor of the entry. The diff names the link's creator and their choice to be told, which
// the Notice reads there: the Workspace's link may be another one by then.
func TestAVerifiedUserJoinsByTheLinkAtOnceAsAMember(t *testing.T) {
	env := testhelper.Setup(t)
	nell := env.SiteActor(t, fixtures.TidewaterInviteeNellEmail)

	joined, err := followLink(t.Context(), nell, fixtures.JoinLinkTidewaterMillToken)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.TidewaterMillID), joined.WorkspaceID)
	roles := activeRolesOf(t, env, fixtures.TidewaterInviteeNellID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.TidewaterMillID: memberrole.Member}, roles)
	sources := joinedBy(t, env, fixtures.TidewaterInviteeNellEmail)
	assert.Equal(t, map[int64]membershipsource.Source{fixtures.TidewaterMillID: membershipsource.Link}, sources)
	joins := env.AuditEntries(t, fixtures.TidewaterMillID, auditaction.MembershipLinkJoin)
	targets := auditTargetIDs(joins)
	require.Equal(t, []string{testhelper.ID(fixtures.TidewaterInviteeNellID)}, targets)
	assert.Equal(t, events.ActorUser, joins[0].Actor.Kind)
	assert.Equal(t, fixtures.TidewaterInviteeNellName, joins[0].Actor.Name)
	diff := diffOf(t, joins[0])
	assert.Contains(t, diff, fmt.Sprintf(`"created_by":{"to":%d}`, fixtures.TidewaterManagerAbeID))
}

func TestAMemberWhoFollowsTheLinkJoinsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.TidewaterAdminGusEmail)

	joined, err := followLink(t.Context(), gus, fixtures.JoinLinkTidewaterMillToken)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.TidewaterMillID), joined.WorkspaceID)
	roles := activeRolesOf(t, env, fixtures.TidewaterAdminGusID)
	assert.Equal(t, memberrole.Admin, roles[fixtures.TidewaterMillID])
	joins := env.AuditEntries(t, fixtures.TidewaterMillID, auditaction.MembershipLinkJoin)
	assert.Empty(t, joins)
}

func TestFollowingTheJoinLinkNeedsASession(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)

	_, err := followLink(t.Context(), visitor, fixtures.JoinLinkTidewaterMillToken)

	testhelper.SiteRefusal(t, err, http.StatusUnauthorized)
}

// Only a Reactivation brings Lou back (ADR 0318).
func TestADeactivatedMemberIsNotAdmittedByTheLinkAndToldWhy(t *testing.T) {
	env := testhelper.Setup(t)
	lou := env.SiteActor(t, fixtures.InitechLapsedLouEmail)

	_, err := followLink(t.Context(), lou, fixtures.JoinLinkInitechToken)

	problem := testhelper.SiteRefusal(t, err, http.StatusForbidden)
	message := testhelper.SiteMessage(problem)
	assert.Equal(t, "Your access to this Workspace was removed. Ask an Owner or Admin.", message)
	stored := standingOfMember(t, env, fixtures.InitechLapsedLouMembershipID)
	assert.Contains(t, stored, "deactivated")
}

// Neither a suspended Workspace, nor one in its deletion window, nor a link that ended admits anyone.
func TestALinkThatAdmitsNobodyIsNotFound(t *testing.T) {
	env := testhelper.Setup(t)

	for name, token := range map[string]string{
		"of a suspended Workspace":      fixtures.JoinLinkFrozenToken,
		"of one in its deletion window": fixtures.JoinLinkDoomedToken,
		"which ended":                   fixtures.JoinLinkSoylentEndedToken,
	} {
		t.Run(name+", looked up", func(t *testing.T) {
			visitor := env.SiteAnonymous(t)

			_, err := visitor.SitePublicJoinLinksLookup(t.Context(), siteapi.SitePublicJoinLinksLookupParams{Token: token})

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
		})
		t.Run(name+", signed up from", func(t *testing.T) {
			visitor := env.SiteAnonymous(t)
			form := fakeJoinLinkSignUpForm(gofakeit.New(1), token)

			_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			exists := userExists(t, env, string(form.Email))
			assert.False(t, exists)
		})
	}
}

// Nobody is a member before the address is verified.
func TestSiteAuthSignUpsCreateFromALinkKeepsItUntilTheAddressIsVerified(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), fixtures.JoinLinkTidewaterMillToken)

	_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	joiner := userByEmail(t, env, string(form.Email))
	assert.Equal(t, new(int64(fixtures.JoinLinkTidewaterMillID)), joiner.PendingJoinLinkID)
	held := joinedBy(t, env, string(form.Email))
	assert.Empty(t, held)
}

// The link opens a sign-up the Instance has closed.
func TestSiteAuthSignUpsCreateFromALinkJoinsAtOnceWithVerificationOff(t *testing.T) {
	for name, mode := range map[string]config.Mode{"on an open Instance": config.ModeSaaS, "on a closed one": config.ModeSelfHosted} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t, testhelper.WithMode(mode), testhelper.WithConfig(verificationOff))
			visitor := env.SiteAnonymous(t)
			form := fakeJoinLinkSignUpForm(gofakeit.New(1), fixtures.JoinLinkTidewaterMillToken)

			_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

			require.NoError(t, err)
			held := joinedBy(t, env, string(form.Email))
			assert.Equal(t, map[int64]membershipsource.Source{fixtures.TidewaterMillID: membershipsource.Link}, held)
		})
	}
}

func TestSiteAuthSignUpsCreateOnAClosedInstanceNeedsALink(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(verificationOff))
	visitor := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), "")

	_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	exists := userExists(t, env, string(form.Email))
	assert.False(t, exists)
}

func TestAClosedSignUpFromTheLinkStillAsksTheBotCheck(t *testing.T) {
	env, _ := guardedEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(verificationOff))
	visitor := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), fixtures.JoinLinkTidewaterMillToken)

	_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	nobodyHolds(t, env, string(form.Email))
}

func TestAClosedSignUpFromTheLinkPassesTheBotCheck(t *testing.T) {
	env, fake := guardedEnv(t, testhelper.WithMode(config.ModeSelfHosted), testhelper.WithConfig(verificationOff))
	visitor := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), fixtures.JoinLinkTidewaterMillToken)
	form.TurnstileToken = siteapi.NewOptString(fake.Pass("sign_up"))

	_, err := visitor.SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	held := joinedBy(t, env, string(form.Email))
	assert.Equal(t, map[int64]membershipsource.Source{fixtures.TidewaterMillID: membershipsource.Link}, held)
}

// Kit gets no Workspace of his own.
func TestVerifyingTheAddressJoinsTheWorkspaceOfTheLinkTheSignUpCameFrom(t *testing.T) {
	env := testhelper.Setup(t)
	kit := env.SiteAnonymous(t)
	form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, fixtures.TidewaterPendingKitID))

	verified, err := kit.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.TidewaterMillID)), verified.Response.LandingWorkspaceID)
	held := joinedBy(t, env, fixtures.TidewaterPendingKitEmail)
	assert.Equal(t, map[int64]membershipsource.Source{fixtures.TidewaterMillID: membershipsource.Link}, held)
}

// Lena's link ran out, and Wes's was replaced: a revoked or a replaced link has no row any more. On an open
// Instance the verification stands, and they join no Workspace.
func TestALinkThatEndedBeforeTheAddressIsVerifiedAdmitsNobody(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		email  string
		userID int64
	}{
		"having run out":        {fixtures.LinkedUnverifiedLenaEmail, fixtures.LinkedUnverifiedLenaID},
		"replaced by a new one": {fixtures.TidewaterPendingWesEmail, fixtures.TidewaterPendingWesID},
	} {
		t.Run(name, func(t *testing.T) {
			joiner := env.SiteAnonymous(t)
			form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, tc.userID))

			verified, err := joiner.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

			require.NoError(t, err)
			assert.True(t, verified.Response.LandingWorkspaceID.Null)
			held := joinedBy(t, env, tc.email)
			assert.Empty(t, held)
		})
	}
}

// Such an Instance would have refused their sign-up: the link is what opened it.
func TestALinkThatEndedBeforeTheAddressIsVerifiedLeavesAClosedInstanceNoAccount(t *testing.T) {
	env := closedWithVerification(t)

	for name, tc := range map[string]struct {
		email  string
		userID int64
	}{
		"having run out":        {fixtures.LinkedUnverifiedLenaEmail, fixtures.LinkedUnverifiedLenaID},
		"replaced by a new one": {fixtures.TidewaterPendingWesEmail, fixtures.TidewaterPendingWesID},
	} {
		t.Run(name, func(t *testing.T) {
			joiner := env.SiteAnonymous(t)
			form := fakeJoinerVerificationForm(gofakeit.New(1), verificationLinkOf(t, env, tc.userID))

			_, err := joiner.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			refused := env.DB.User.GetX(t.Context(), tc.userID)
			assert.Nil(t, refused.EmailVerifiedAt)
			held := joinedBy(t, env, tc.email)
			assert.Empty(t, held)
		})
	}
}

func TestARepeatedSignUpWithoutALinkDropsTheOneAnEarlierSignUpCameFrom(t *testing.T) {
	env := testhelper.Setup(t)
	kit := env.SiteAnonymous(t)
	form := fakeJoinLinkSignUpForm(gofakeit.New(1), "")
	form.Email = fixtures.TidewaterPendingKitEmail

	_, err := kit.SiteAuthSignUpsCreate(t.Context(), form)

	require.NoError(t, err)
	unverified := env.DB.User.GetX(t.Context(), fixtures.TidewaterPendingKitID)
	assert.Nil(t, unverified.PendingJoinLinkID)
}

// resetLinkOf is the token of the password reset link the User would be mailed.
func resetLinkOf(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	holder := env.DB.User.GetX(t.Context(), userID)
	token, err := testhelper.Module[*users.Links](env).PasswordResetLink(holder)
	require.NoError(t, err)
	return token
}

func TestAPasswordResetThatCompletesASignUpJoinsByNoLink(t *testing.T) {
	env := testhelper.Setup(t)
	kit := env.SiteAnonymous(t)
	form := fakeJoinerResetForm(gofakeit.New(1), resetLinkOf(t, env, fixtures.TidewaterPendingKitID))

	err := kit.SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	verified := env.DB.User.GetX(t.Context(), fixtures.TidewaterPendingKitID)
	assert.NotNil(t, verified.EmailVerifiedAt)
	held := joinedBy(t, env, fixtures.TidewaterPendingKitEmail)
	assert.Empty(t, held)
}

func TestOnAClosedInstanceAPasswordResetDoesNotCompleteASignUpOnlyALinkLetIn(t *testing.T) {
	env := closedWithVerification(t)
	kit := env.SiteAnonymous(t)
	form := fakeJoinerResetForm(gofakeit.New(1), resetLinkOf(t, env, fixtures.TidewaterPendingKitID))

	err := kit.SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	unverified := env.DB.User.GetX(t.Context(), fixtures.TidewaterPendingKitID)
	assert.Nil(t, unverified.EmailVerifiedAt)
	assert.Equal(t, new(int64(fixtures.JoinLinkTidewaterMillID)), unverified.PendingJoinLinkID)
}

// Abe made Mill's link and asked to be told. Gus, another manager, and Nell herself are told nothing.
func TestAJoinByLinkSendsTheNoticeToTheCreatorWhoTickedIt(t *testing.T) {
	env := testhelper.Setup(t)
	nell := env.SiteActor(t, fixtures.TidewaterInviteeNellEmail)

	_, err := followLink(t.Context(), nell, fixtures.JoinLinkTidewaterMillToken)

	require.NoError(t, err)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	require.Equal(t, []string{fixtures.TidewaterManagerAbeEmail}, recipients)
	assert.Equal(t, fixtures.TidewaterInviteeNellName+" joined "+fixtures.TidewaterMillName, mail[0].Subject)
	assert.Contains(t, mail[0].Text, "the join link")
}

// Jane did not tick the box on Globex's link. Lou did on Initech's, and has lost access since.
func TestNobodyIsToldOfAJoinByLink(t *testing.T) {
	env := testhelper.Setup(t)

	for name, token := range map[string]string{
		"whose creator did not ask to be told": fixtures.JoinLinkGlobexToken,
		"whose creator has lost access":        fixtures.JoinLinkInitechToken,
	} {
		t.Run(name, func(t *testing.T) {
			nell := env.SiteActor(t, fixtures.TidewaterInviteeNellEmail)

			_, err := followLink(t.Context(), nell, token)

			require.NoError(t, err)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

// Gus replaces Abe's link before the Notice of the join is worked: Abe made the link Nell joined by.
func TestTheNoticeOfAJoinGoesToTheCreatorOfTheLinkJoinedByNotOfTheCurrentOne(t *testing.T) {
	env := testhelper.Setup(t)
	nell := env.SiteActor(t, fixtures.TidewaterInviteeNellEmail)

	_, err := followLink(t.Context(), nell, fixtures.JoinLinkTidewaterMillToken)

	require.NoError(t, err)
	gus := events.SessionActor(fixtures.TidewaterAdminGusID, fixtures.TidewaterAdminGusName)
	// test writes: the replacement between the join and its Notice is part of the rule under test
	_, err = testhelper.Module[*joinlinks.Module](env).Create(t.Context(), env.DB.Scoped(fixtures.TidewaterMillID), gus,
		joinlinks.CreateInput{CreatorID: fixtures.TidewaterAdminGusID, Notify: true})
	require.NoError(t, err)
	mail := env.SystemMail.Messages()
	recipients := testhelper.MailRecipients(mail)
	assert.Equal(t, []string{fixtures.TidewaterManagerAbeEmail}, recipients)
}

// nellAtGoogle and livAtGoogle are the Linked identities of the two Users (user_identities.yml), and
// kitAtGoogle is an account at the address Kit has not verified.
var (
	nellAtGoogle = testhelper.SigninIdentity{Subject: fixtures.NellGoogleIdentitySubject, Email: fixtures.TidewaterInviteeNellEmail, EmailVerified: true, Name: fixtures.TidewaterInviteeNellName}
	livAtGoogle  = testhelper.SigninIdentity{Subject: fixtures.LivGoogleIdentitySubject, Email: fixtures.TidewaterFormerLivEmail, EmailVerified: true, Name: fixtures.TidewaterFormerLivName}
	kitAtGoogle  = testhelper.SigninIdentity{Subject: "google-subject-of-kit", Email: fixtures.TidewaterPendingKitEmail, EmailVerified: true, HostedDomain: "lodge.test", Name: fixtures.TidewaterPendingKitName}
)

// The new person joins the link's Workspace only, on an Instance whose sign-up is closed.
func TestAProviderSignInFromALinkJoinsItsWorkspace(t *testing.T) {
	for name, who := range map[string]testhelper.SigninIdentity{"as a new person": newcomer, "as a User": nellAtGoogle} {
		t.Run(name, func(t *testing.T) {
			env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
			browser := env.NewRedirectBrowser(t)

			resp := signInFromJoinLink(t, fake, browser, who, fixtures.JoinLinkTidewaterMillToken)

			assert.Equal(t, "/", resp.Header.Get("Location"))
			held := joinedBy(t, env, who.Email)
			assert.Equal(t, map[int64]membershipsource.Source{fixtures.TidewaterMillID: membershipsource.Link}, held)
		})
	}
}

func TestAProviderSignInFromAnEndedLinkIsRefusedAndCreatesNothing(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	browser := env.NewRedirectBrowser(t)

	resp := signInFromJoinLink(t, fake, browser, newcomer, fixtures.JoinLinkSoylentEndedToken)

	code := refusalCode(t, resp, pagelinks.JoinToken(fixtures.JoinLinkSoylentEndedToken).String())
	assert.Equal(t, signinreason.JoinLinkInvalid, code)
	exists := userExists(t, env, newcomer.Email)
	assert.False(t, exists)
}

func TestAProviderSignInOfADeactivatedMemberFromTheLinkIsRefused(t *testing.T) {
	env, fake := signinEnv(t, testhelper.WithMode(config.ModeSelfHosted))
	browser := env.NewRedirectBrowser(t)

	resp := signInFromJoinLink(t, fake, browser, livAtGoogle, fixtures.JoinLinkTidewaterMillToken)

	code := refusalCode(t, resp, pagelinks.JoinToken(fixtures.JoinLinkTidewaterMillToken).String())
	assert.Equal(t, signinreason.AccessRemoved, code)
	stored := standingOfMember(t, env, fixtures.TidewaterLivMillMembershipID)
	assert.Equal(t, "member, deactivated", stored)
}

// Kit signed up from Mill's link, and the provider's sign-in takes that sign-up over.
func TestAProviderTakeOverWithoutALinkDropsTheOneTheSignUpCameFrom(t *testing.T) {
	env, fake := signinEnv(t)
	browser := env.NewRedirectBrowser(t)

	signInWith(t, fake, browser, kitAtGoogle, "")

	verified := env.DB.User.GetX(t.Context(), fixtures.TidewaterPendingKitID)
	assert.NotNil(t, verified.EmailVerifiedAt)
	assert.Nil(t, verified.PendingJoinLinkID)
	held := joinedBy(t, env, fixtures.TidewaterPendingKitEmail)
	assert.Empty(t, held)
}

// The list names who has a live link: Alice made Acme's.
func TestSiteMembershipsListNamesTheCreatorOfTheJoinLink(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteMembershipsListParams{WorkspaceID: acmeID}

	list, err := john.SiteMembershipsList(t.Context(), params)

	require.NoError(t, err)
	creators := lo.Filter(list, func(m siteapi.SiteMembershipResource, _ int) bool { return m.HasJoinLink })
	emails := lo.Map(creators, func(m siteapi.SiteMembershipResource, _ int) string { return string(m.Email) })
	assert.Equal(t, []string{fixtures.AdminAliceEmail}, emails)
}

func TestDeactivatingTheCreatorEndsTheirJoinLinkByTheSystem(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acmeID, MembershipID: eid(fixtures.AcmeAdminMembershipID)}

	_, err := john.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	link := joinLinkOf(t, env, fixtures.AcmeID)
	assert.Nil(t, link)
	revokes := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinLinkRevoke)
	revokedBy := actorKindsOf(revokes)
	assert.Equal(t, []string{events.ActorSystem}, revokedBy)
}

func TestDeactivatingAMemberWhoDidNotMakeTheLinkLeavesIt(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: acmeID, MembershipID: eid(fixtures.AcmeMemberMembershipID)}

	_, err := john.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	link := joinLinkOf(t, env, fixtures.AcmeID)
	assert.NotNil(t, link)
	revokes := env.AuditEntries(t, fixtures.AcmeID, auditaction.JoinLinkRevoke)
	assert.Empty(t, revokes)
}

// Delete for good ends a Deactivation too: Lou may join again like anyone (ADR 0318), by a link someone else
// makes. The one Lou had made ends with the removal, by the system (ADR 0317).
func TestDeletingAMemberForGoodEndsTheirJoinLinkByTheSystem(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteMembershipsDeleteParams{WorkspaceID: eid(fixtures.InitechID), MembershipID: eid(fixtures.InitechLapsedLouMembershipID)}

	err := olga.SiteMembershipsDelete(t.Context(), params)

	require.NoError(t, err)
	held := joinedBy(t, env, fixtures.InitechLapsedLouEmail)
	assert.NotContains(t, held, int64(fixtures.InitechID))
	link := joinLinkOf(t, env, fixtures.InitechID)
	assert.Nil(t, link)
	revokes := env.AuditEntries(t, fixtures.InitechID, auditaction.JoinLinkRevoke)
	revokedBy := actorKindsOf(revokes)
	assert.Equal(t, []string{events.ActorSystem}, revokedBy)
}

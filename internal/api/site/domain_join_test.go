package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const joinerPassword = "joiner-password-1"

// setDomainJoin switches Acme's domain join as c and returns the answer.
// The switch names the revision it was made on (ADR 0119), so the client reads it first; a caller
// refused the read is refused the switch alike.
func setDomainJoin(c *siteapi.Client, enabled bool) (*siteapi.SiteDomainJoinResource, error) {
	read, err := c.SiteDomainJoinGet(context.Background(), siteapi.SiteDomainJoinGetParams{WorkspaceId: fixtures.AcmePublicID})
	if err != nil {
		return nil, err
	}
	return c.SiteDomainJoinSet(context.Background(), &siteapi.SiteSetDomainJoinInput{Revision: read.Revision, Enabled: enabled},
		siteapi.SiteDomainJoinSetParams{WorkspaceId: fixtures.AcmePublicID})
}

// enableAcmeJoin has Acme's Owner switch domain join on; acme.com is already verified there.
func enableAcmeJoin(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	_, err := setDomainJoin(env.SiteActor(t, fixtures.OwnerJohnEmail), true)
	require.NoError(t, err)
}

// signedUp is a person who signed up and followed the verify link: the client holds their
// session, landing is the Workspace the link answered with.
type signedUp struct {
	client  *siteapi.Client
	landing siteapi.WorkspaceId
}

// signUp takes a new person through Sign-up and the verify link.
func signUp(t *testing.T, env *testhelper.TestEnv, email string) signedUp {
	t.Helper()
	ok, err := env.SiteAnonymous(t).SiteAuthVerifyEmail(t.Context(), &siteapi.SiteVerifyEmailInput{
		Token:    signUpLink(t, env, "New Colleague", email),
		Password: siteapi.NewOptString(joinerPassword),
	}, siteapi.SiteAuthVerifyEmailParams{})
	require.NoError(t, err)
	cookie, err := http.ParseSetCookie(ok.SetCookie)
	require.NoError(t, err)
	return signedUp{client: env.SiteWithToken(t, cookie.Value), landing: ok.Response.LandingWorkspaceId}
}

func (n signedUp) workspaces(t *testing.T) []siteapi.SiteWorkspaceResource {
	t.Helper()
	spaces, err := n.client.SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return spaces
}

func (n signedUp) workspaceNames(t *testing.T) []string {
	t.Helper()
	return lo.Map(n.workspaces(t), func(w siteapi.SiteWorkspaceResource, _ int) string { return w.Name })
}

func acmeMembers(t *testing.T, owner *siteapi.Client) []siteapi.SiteMembershipResource {
	t.Helper()
	list, err := owner.SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	return list
}

func acmeMembersNamed(members []siteapi.SiteMembershipResource, email string) []siteapi.SiteMembershipResource {
	return lo.Filter(members, func(m siteapi.SiteMembershipResource, _ int) bool { return string(m.Email) == email })
}

// memberFacts is who a Membership is for, its role and how it was made.
type memberFacts struct {
	Email  string
	Role   siteapi.SiteMembershipRole
	Source siteapi.SiteMembershipSource
}

func membershipFacts(members []siteapi.SiteMembershipResource) []memberFacts {
	return lo.Map(members, func(m siteapi.SiteMembershipResource, _ int) memberFacts {
		return memberFacts{Email: string(m.Email), Role: m.Role, Source: m.Source}
	})
}

// domainJoiner is the Membership a person who joined through the address domain holds.
func domainJoiner(email string) memberFacts {
	return memberFacts{Email: email, Role: siteapi.SiteMembershipRoleMember, Source: siteapi.SiteMembershipSourceDomain}
}

func TestTheVerifyLinkJoinsTheWorkspaceOfTheAddressDomainAndLandsThere(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	joiner := signUp(t, env, "newbie@acme.com")

	assert.Equal(t, siteapi.WorkspaceId(fixtures.AcmePublicID), joiner.landing)
	members := acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	joined := membershipFacts(acmeMembersNamed(members, "newbie@acme.com"))
	assert.Equal(t, []memberFacts{domainJoiner("newbie@acme.com")}, joined)
}

func TestAJoinerStillGetsAPersonalWorkspaceOfTheirOwn(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	joiner := signUp(t, env, "newbie@acme.com")

	names := joiner.workspaceNames(t)
	assert.ElementsMatch(t, []string{fixtures.AcmeName, "Personal"}, names)
}

func TestTheAddressDomainIsMatchedInAnyCase(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	joiner := signUp(t, env, "Newbie@ACME.com")

	assert.Equal(t, siteapi.WorkspaceId(fixtures.AcmePublicID), joiner.landing)
}

func TestWithoutAJoinAThePersonalWorkspaceIsTheLanding(t *testing.T) {
	env := testhelper.Setup(t)

	outsider := signUp(t, env, "someone@elsewhere.example")

	spaces := outsider.workspaces(t)
	ids := lo.Map(spaces, func(w siteapi.SiteWorkspaceResource, _ int) siteapi.WorkspaceId { return w.ID })
	assert.Equal(t, []siteapi.WorkspaceId{outsider.landing}, ids)
}

func TestDomainJoinIsOffByDefaultSoAVerifiedDomainAdmitsNobody(t *testing.T) {
	env := testhelper.Setup(t)

	joiner := signUp(t, env, "newbie@acme.com")

	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
	members := acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Empty(t, acmeMembersNamed(members, "newbie@acme.com"))
}

func TestSwitchingJoinOffStopsNewJoinsAndRemovesNobody(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	enableAcmeJoin(t, env)
	early := signUp(t, env, "early@acme.com")

	_, err := setDomainJoin(owner, false)
	require.NoError(t, err)
	late := signUp(t, env, "late@acme.com")

	assert.Equal(t, siteapi.WorkspaceId(fixtures.AcmePublicID), early.landing)
	lateNames := late.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, lateNames)
	members := acmeMembers(t, owner)
	assert.Equal(t, []memberFacts{domainJoiner("early@acme.com")}, membershipFacts(acmeMembersNamed(members, "early@acme.com")))
	assert.Empty(t, acmeMembersNamed(members, "late@acme.com"))
}

// A person whose address was proven while the switch was off is not added when it is
// turned on later: only the moment of proof joins.
func TestAnAddressProvenBeforeTheSwitchWasTurnedOnIsNotAdded(t *testing.T) {
	env := testhelper.Setup(t)
	earlier := signUp(t, env, "earlier@acme.com")

	enableAcmeJoin(t, env)

	names := earlier.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
	members := acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Empty(t, acmeMembersNamed(members, "earlier@acme.com"))
}

func TestAPendingJoinDomainAdmitsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	joiner := signUp(t, env, "newbie@"+fixtures.JoinDomainPendingDomain)

	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
}

// A verified domain does not cover its subdomains, nor does a verified subdomain cover its parent.
func TestASubdomainOfAVerifiedJoinDomainDoesNotJoin(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	joiner := signUp(t, env, "newbie@mail.acme.com")

	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
}

func TestARemovedJoinDomainAdmitsNobodyAndKeepsItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	enableAcmeJoin(t, env)
	early := signUp(t, env, "early@acme.com")

	err := owner.SiteJoinDomainsRemove(t.Context(),
		siteapi.SiteJoinDomainsRemoveParams{WorkspaceId: fixtures.AcmePublicID, ID: siteapi.EntityId(fixtures.JoinDomainVerifiedID)})
	require.NoError(t, err)
	late := signUp(t, env, "late@acme.com")

	earlyNames := early.workspaceNames(t)
	assert.Contains(t, earlyNames, fixtures.AcmeName)
	lateNames := late.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, lateNames)
}

// A domain that moved to another Workspace is no longer the old one's: its record was gone,
// the other Workspace proved it, and the next person joins the new holder only.
func TestADomainHandedOverJoinsItsNewHolderOnly(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	setGlobexJoin(t, env.SiteActor(t, fixtures.OwnerJaneEmail))
	// handed-over.test moved to Globex: Acme keeps only a pending claim of it.
	address := "newbie@" + fixtures.JoinDomainGlobexHandedOverDomain

	joiner := signUp(t, env, address)

	assert.Equal(t, siteapi.WorkspaceId(fixtures.GlobexPublicID), joiner.landing)
	members := acmeMembers(t, env.SiteActor(t, fixtures.OwnerJohnEmail))
	assert.Empty(t, acmeMembersNamed(members, address))
}

func setGlobexJoin(t *testing.T, c *siteapi.Client) *siteapi.SiteDomainJoinResource {
	t.Helper()
	read, err := c.SiteDomainJoinGet(t.Context(), siteapi.SiteDomainJoinGetParams{WorkspaceId: fixtures.GlobexPublicID})
	require.NoError(t, err)
	res, err := c.SiteDomainJoinSet(t.Context(), &siteapi.SiteSetDomainJoinInput{Revision: read.Revision, Enabled: true},
		siteapi.SiteDomainJoinSetParams{WorkspaceId: fixtures.GlobexPublicID})
	require.NoError(t, err)
	return res
}

func TestASuspendedWorkspaceAdmitsNobodyEvenWithTheSwitchOnAndTheDomainVerified(t *testing.T) {
	env := testhelper.Setup(t)

	joiner := signUp(t, env, "newbie@"+fixtures.JoinDomainHooliDomain)

	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
}

func TestAWorkspaceInItsDeletionWindowAdmitsNobody(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	enableAcmeJoin(t, env)
	_, err := owner.SiteWorkspacesDelete(t.Context(), &siteapi.SiteDeleteWorkspaceInput{Name: fixtures.AcmeName},
		siteapi.SiteWorkspacesDeleteParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)

	joiner := signUp(t, env, "newbie@acme.com")

	names := joiner.workspaceNames(t)
	assert.Equal(t, []string{"Personal"}, names)
}

func TestTheWorkspacesTwoFactorRequirementAppliesToAJoinerWithTheUsualGrace(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	enableAcmeJoin(t, env)
	requireSecondFactor(t, owner, fixtures.AcmePublicID)

	joiner := signUp(t, env, "newbie@acme.com")

	acme, found := lo.Find(joiner.workspaces(t), func(w siteapi.SiteWorkspaceResource) bool { return w.ID == fixtures.AcmePublicID })
	require.True(t, found, "the joiner is in Acme")
	require.False(t, acme.SecondFactorGraceEndsAt.Null)
	assert.WithinDuration(t, time.Now().Add(7*24*time.Hour), time.Time(acme.SecondFactorGraceEndsAt.Value), time.Minute)
}

func TestAJoinSendsNoMailToTheJoinerOrTheOwnerBeyondTheSignUpAndWelcome(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)
	before := len(env.SystemMail.Messages())

	signUp(t, env, "newbie@acme.com")

	sent := env.SystemMail.Messages()[before:]
	recipients := lo.Map(sent, func(m messaging.EmailMessage, _ int) string { return m.To })
	assert.NotContains(t, recipients, fixtures.OwnerJohnEmail)
	assert.Equal(t, []string{"newbie@acme.com", "newbie@acme.com"}, recipients, "the verification email and the welcome email, nothing about the join")
}

func TestAJoinIsAuditedWithTheSystemAsActorTheJoinerAsTargetAndTheDomain(t *testing.T) {
	env := testhelper.Setup(t)
	enableAcmeJoin(t, env)

	signUp(t, env, "newbie@acme.com")

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, events.ActionMembershipDomainJoin)
	targetNames := lo.Map(got, func(e siteapi.AuditEntryResource, _ int) string { return e.Target.Name.Value })
	require.Equal(t, []string{"New Colleague"}, targetNames)
	assert.Equal(t, "system", string(got[0].Actor.Kind))
	assert.Equal(t, "user", got[0].Target.Type)
	diff, err := json.Marshal(got[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"domain": {"to": "acme.com"}, "role": {"to": "member"}}`, string(diff))
}

func TestSwitchingDomainJoinIsAuditedAsAWorkspaceUpdate(t *testing.T) {
	env := testhelper.Setup(t)

	enableAcmeJoin(t, env)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, fixtures.AcmePublicID, events.ActionWorkspaceUpdate)
	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, targets)
	diff, err := json.Marshal(got[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"domain_join_enabled": {"from": false, "to": true}}`, string(diff))
}

func TestAnAdminReadsAndSwitchesDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)

	set, err := setDomainJoin(admin, true)
	require.NoError(t, err)
	assert.True(t, set.Enabled)
	read, err := admin.SiteDomainJoinGet(t.Context(), siteapi.SiteDomainJoinGetParams{WorkspaceId: fixtures.AcmePublicID})
	require.NoError(t, err)
	assert.True(t, read.Enabled)
}

func TestAMemberCannotReadOrSwitchDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := c.SiteDomainJoinGet(t.Context(), siteapi.SiteDomainJoinGetParams{WorkspaceId: fixtures.AcmePublicID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = setDomainJoin(c, true)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestAnOwnerReadsDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)

	read, err := env.SiteActor(t, fixtures.OwnerJohnEmail).SiteDomainJoinGet(t.Context(), siteapi.SiteDomainJoinGetParams{WorkspaceId: fixtures.AcmePublicID})

	require.NoError(t, err)
	assert.False(t, read.Enabled)
}

func TestTheSwitchIsReadBackAsSet(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	enableAcmeJoin(t, env)

	read, err := owner.SiteDomainJoinGet(t.Context(), siteapi.SiteDomainJoinGetParams{WorkspaceId: fixtures.AcmePublicID})

	require.NoError(t, err)
	assert.True(t, read.Enabled)
}

package site_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/joindomain"
	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/users"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	"github.com/getsphericon/sphericon/internal/vocabulary/membershipsource"
)

const joinerPassword = "joiner-password-1"

// setDomainJoin switches Acme's domain join as c and returns the answer.
func setDomainJoin(c *siteapi.Client, enabled bool) (*siteapi.SiteDomainJoinResource, error) {
	// test writes: Acme holds the verified acme.com that the callers' fixtures and members are bound to, and a fixture switch on Acme would admit every @acme.com sign-up in the suite
	return c.SiteDomainJoinSet(context.Background(), &siteapi.SiteSetDomainJoinInput{Enabled: enabled},
		siteapi.SiteDomainJoinSetParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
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
	landing siteapi.NilEntityID
}

func acmeMembers(t *testing.T, owner *siteapi.Client) []siteapi.SiteMembershipResource {
	t.Helper()
	list, err := owner.SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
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

// joinedPlace is a Workspace a User is in, their Role there and how they came to it.
type joinedPlace struct {
	WorkspaceID int64
	Role        memberrole.Role
	Source      membershipsource.Source
}

// joinedPlaces are the Workspaces the User is an active member of.
func joinedPlaces(t *testing.T, env *testhelper.TestEnv, userID int64) []joinedPlace {
	t.Helper()
	held, err := env.Unscoped.Membership.Query().Where(membership.UserID(userID), membership.DeactivatedAtIsNil()).Order(membership.ByID()).All(t.Context())
	require.NoError(t, err)
	return lo.Map(held, func(m *ent.Membership, _ int) joinedPlace { return joinedPlace{m.WorkspaceID, m.Role, m.Source} })
}

// byDomain is the place of a person who joined the Workspace through the address domain.
func byDomain(workspaceID int64) []joinedPlace {
	return []joinedPlace{{workspaceID, memberrole.Member, membershipsource.Domain}}
}

// joinVerifyToken is the token of the verification link mailed to the User now. The link is signed, so
// no row holds it.
func joinVerifyToken(t *testing.T, env *testhelper.TestEnv, userID int64) string {
	t.Helper()
	user := env.User(t, userID)
	token, err := testhelper.Module[*users.Links](env).VerificationLink(user)
	require.NoError(t, err)
	return token
}

func TestTheVerifyLinkJoinsTheWorkspaceOfTheAddressDomainAndLandsThere(t *testing.T) {
	env := testhelper.Setup(t)
	newcomer := env.SiteAnonymous(t)
	form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, fixtures.NewcomerID))

	verified, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.JoinderID)), verified.Response.LandingWorkspaceID)
	places := joinedPlaces(t, env, fixtures.NewcomerID)
	assert.Equal(t, byDomain(fixtures.JoinderID), places)
}

// A person who joined by domain is not asked to name an Organization of their own.
func TestAJoinerByDomainIsAskedNothing(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.JoinderMemberEmail)

	offer, err := mel.SiteFirstOrganizationGet(t.Context())

	require.NoError(t, err)
	assert.False(t, offer.Due)
}

// Whoever proves an address that no Workspace admits joins none and has nowhere to land.
func TestAnAddressNoWorkspaceAdmitsJoinsNobody(t *testing.T) {
	for name, userID := range map[string]int64{
		"no Workspace holds the domain":                     fixtures.NewcomerElsewhereID,
		"domain join is off, though the domain is verified": fixtures.NewcomerJoinOffID,
		"the claim of the domain is pending":                fixtures.NewcomerPendingID,
		// A verified domain does not cover its subdomains.
		"a subdomain of a verified domain":        fixtures.NewcomerSubdomainID,
		"the Workspace is suspended":              fixtures.NewcomerHooliID,
		"the Workspace is in its deletion window": fixtures.NewcomerDoomedID,
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			newcomer := env.SiteAnonymous(t)
			form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, userID))

			verified, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

			require.NoError(t, err)
			assert.True(t, verified.Response.LandingWorkspaceID.Null)
			places := joinedPlaces(t, env, userID)
			assert.Empty(t, places)
		})
	}
}

// A domain that moved to another Workspace is no longer the old one's: handed-over.test moved to
// Globex, Joinder keeps only a pending claim of it, and the next person joins the new holder only.
func TestADomainHandedOverJoinsItsNewHolderOnly(t *testing.T) {
	env := testhelper.Setup(t)
	newcomer := env.SiteAnonymous(t)
	form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, fixtures.NewcomerHandedOverID))

	verified, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.GlobexID)), verified.Response.LandingWorkspaceID)
	places := joinedPlaces(t, env, fixtures.NewcomerHandedOverID)
	assert.Equal(t, byDomain(fixtures.GlobexID), places)
}

// Umbrella requires a Second factor. A joiner is let in with the usual grace, which counts from the
// Membership made now (TestGraceEndsSevenDaysAfterTheLaterOfTheRequirementAndTheMembership).
func TestTheWorkspacesTwoFactorRequirementAppliesToAJoinerWithTheUsualGrace(t *testing.T) {
	env := testhelper.Setup(t)
	newcomer := env.SiteAnonymous(t)
	form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, fixtures.NewcomerUmbrellaID))

	verified, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewNilEntityID(eid(fixtures.UmbrellaID)), verified.Response.LandingWorkspaceID)
	joined, err := env.Unscoped.Membership.Query().Where(membership.UserID(fixtures.NewcomerUmbrellaID)).Only(t.Context())
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now(), joined.CreatedAt, time.Minute)
}

func TestAJoinIsAuditedWithTheSystemAsActorTheJoinerAsTargetAndTheDomain(t *testing.T) {
	env := testhelper.Setup(t)
	newcomer := env.SiteAnonymous(t)
	form := fakeJoinProofForm(gofakeit.New(1), joinVerifyToken(t, env, fixtures.NewcomerID))

	_, err := newcomer.SiteAuthEmailVerificationsCreate(t.Context(), form, siteapi.SiteAuthEmailVerificationsCreateParams{})

	require.NoError(t, err)
	joins := env.AuditEntries(t, fixtures.JoinderID, auditaction.MembershipDomainJoin)
	targets := auditTargetIDs(joins)
	require.Equal(t, []string{testhelper.ID(fixtures.NewcomerID)}, targets)
	assert.Equal(t, "system", joins[0].Actor.Kind)
	assert.Equal(t, "user", joins[0].TargetType)
	assert.Equal(t, fixtures.NewcomerName, joins[0].TargetName)
	diff, err := json.Marshal(joins[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"domain": {"to": "joinder.test"}, "role": {"to": "member"}}`, string(diff))
}

// Switching domain join off removes nobody who joined by it. That it admits nobody from then on is a
// case of TestAnAddressNoWorkspaceAdmitsJoinsNobody.
func TestSwitchingJoinOffRemovesNobody(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.JoinderOwnerEmail)
	params := siteapi.SiteDomainJoinSetParams{WorkspaceID: eid(fixtures.JoinderID)}
	form := &siteapi.SiteSetDomainJoinInput{Enabled: false}

	switched, err := olga.SiteDomainJoinSet(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, switched.Enabled)
	assert.True(t, switched.NotifyMe, "switching off keeps the choice of who turned it on")
	places := joinedPlaces(t, env, fixtures.JoinderMemberID)
	assert.Equal(t, byDomain(fixtures.JoinderID), places)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.JoinderID)
	require.NoError(t, err)
	assert.False(t, stored.DomainJoinEnabled)
	assert.True(t, stored.DomainJoinNotify)
}

// A person whose address was proven while the switch was off is not added when it is turned on later:
// only the moment of proof joins.
func TestAnAddressProvenBeforeTheSwitchWasTurnedOnIsNotAdded(t *testing.T) {
	env := testhelper.Setup(t)
	omar := env.SiteActor(t, fixtures.JoinOffOwnerEmail)
	params := siteapi.SiteDomainJoinSetParams{WorkspaceID: eid(fixtures.JoinOffID)}
	form := &siteapi.SiteSetDomainJoinInput{Enabled: true}

	switched, err := omar.SiteDomainJoinSet(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, switched.Enabled)
	places := joinedPlaces(t, env, fixtures.JoinOffProvenID)
	assert.Empty(t, places)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.JoinOffID)
	require.NoError(t, err)
	assert.True(t, stored.DomainJoinEnabled)
}

// A removed Join domain keeps the members who joined by it.
func TestARemovedJoinDomainKeepsItsMembers(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.JoinderOwnerEmail)
	params := siteapi.SiteJoinDomainsRemoveParams{WorkspaceID: eid(fixtures.JoinderID), JoinDomainID: eid(fixtures.JoinDomainJoinderID)}

	err := olga.SiteJoinDomainsRemove(t.Context(), params)

	require.NoError(t, err)
	kept, err := env.Unscoped.JoinDomain.Query().Where(joindomain.ID(fixtures.JoinDomainJoinderID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
	places := joinedPlaces(t, env, fixtures.JoinderMemberID)
	assert.Equal(t, byDomain(fixtures.JoinderID), places)
}

// Turning domain join on from off makes the one who did the member told, with their own choice
// (ADR 0317): JoinOff's owner had asked to be told, and its admin, who turns it on now, does not.
func TestTurningDomainJoinOnTakesOverWhoIsToldAndIsAuditedAsAWorkspaceUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	ada := env.SiteActor(t, fixtures.JoinOffAdminEmail)
	params := siteapi.SiteDomainJoinSetParams{WorkspaceID: eid(fixtures.JoinOffID)}
	form := &siteapi.SiteSetDomainJoinInput{Enabled: true, NotifyMe: false}

	switched, err := ada.SiteDomainJoinSet(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, switched.Enabled)
	assert.False(t, switched.NotifyMe)
	updates := env.AuditEntries(t, fixtures.JoinOffID, auditaction.WorkspaceUpdate)
	targets := auditTargetIDs(updates)
	require.Equal(t, []string{testhelper.ID(fixtures.JoinOffID)}, targets)
	diff, err := json.Marshal(updates[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{
		"domain_join_enabled": {"from": false, "to": true},
		"domain_join_opener_id": {"from": 3902500, "to": 3902501},
		"domain_join_notify": {"from": true, "to": false}
	}`, string(diff))
}

// Saving the switch while it is on changes neither the member told nor their choice (ADR 0317).
func TestSavingDomainJoinWhileOnKeepsTheMemberTold(t *testing.T) {
	env := testhelper.Setup(t)
	andy := env.SiteActor(t, fixtures.JoinderAdminEmail)
	params := siteapi.SiteDomainJoinSetParams{WorkspaceID: eid(fixtures.JoinderID)}
	form := &siteapi.SiteSetDomainJoinInput{Enabled: true, NotifyMe: false}

	saved, err := andy.SiteDomainJoinSet(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, saved.Enabled)
	assert.True(t, saved.NotifyMe)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.JoinderID)
	require.NoError(t, err)
	assert.Equal(t, new(int64(fixtures.JoinderOwnerMembershipID)), stored.DomainJoinOpenerID)
}

func TestAnAdminReadsDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	andy := env.SiteActor(t, fixtures.JoinderAdminEmail)
	params := siteapi.SiteDomainJoinGetParams{WorkspaceID: eid(fixtures.JoinderID)}

	join, err := andy.SiteDomainJoinGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, join.Enabled)
	assert.True(t, join.NotifyMe)
}

func TestAMemberCannotReadDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.JoinderMemberEmail)
	params := siteapi.SiteDomainJoinGetParams{WorkspaceID: eid(fixtures.JoinderID)}

	_, err := mel.SiteDomainJoinGet(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
}

func TestAMemberCannotSwitchDomainJoin(t *testing.T) {
	env := testhelper.Setup(t)
	mel := env.SiteActor(t, fixtures.JoinderMemberEmail)
	params := siteapi.SiteDomainJoinSetParams{WorkspaceID: eid(fixtures.JoinderID)}
	form := &siteapi.SiteSetDomainJoinInput{Enabled: false}

	_, err := mel.SiteDomainJoinSet(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored, err := env.DB.Workspace.Get(t.Context(), fixtures.JoinderID)
	require.NoError(t, err)
	assert.True(t, stored.DomainJoinEnabled)
}

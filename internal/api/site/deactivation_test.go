package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

// Deactivating a member (ADR 0318) keeps their Membership and takes the Workspace out of their access and list at
// once; Reactivation returns it with the Role it had. In Larch Rowan, an Owner, and Sage, a member, are Deactivated.

// deactivationTrail is who did action to which Membership of the Workspace, by name.
func deactivationTrail(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) map[string]string {
	t.Helper()
	return lo.SliceToMap(env.AuditEntries(t, workspaceID, action), func(e *events.AuditEntry) (string, string) { return e.TargetID, e.Actor.Name })
}

func TestSiteMembershipsDeactivateIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchMemberMembershipID)}

	neil, err := lea.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	assert.False(t, neil.DeactivatedAt.IsNull())
	stored := standingOfMember(t, env, fixtures.LarchMemberMembershipID)
	assert.Equal(t, "member, deactivated", stored)
	trail := deactivationTrail(t, env, fixtures.LarchID, auditaction.MembershipDeactivate)
	assert.Equal(t, map[string]string{testhelper.ID(fixtures.LarchMemberMembershipID): fixtures.LarchOwnerLeaName}, trail)
}

// The earlier Deactivation comes first.
func TestSiteMembershipsListPutsTheDeactivatedMembersLast(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsListParams{WorkspaceID: eid(fixtures.LarchID)}

	members, err := lea.SiteMembershipsList(t.Context(), params)

	require.NoError(t, err)
	emails := lo.Map(members, func(m siteapi.SiteMembershipResource, _ int) string { return string(m.Email) })
	assert.Equal(t, []string{
		fixtures.LarchOwnerLeaEmail, fixtures.LarchMemberNeilEmail, fixtures.LarchAdminAshEmail,
		fixtures.LarchFormerOwnerRowanEmail, fixtures.LarchFormerSageEmail,
	}, emails)
}

func TestSiteWorkspacesListOfADeactivatedMemberLeavesTheWorkspaceOut(t *testing.T) {
	env := testhelper.Setup(t)
	rowan := env.SiteActor(t, fixtures.LarchFormerOwnerRowanEmail)

	workspaces, err := rowan.SiteWorkspacesList(t.Context())

	require.NoError(t, err)
	assert.Empty(t, workspaces)
}

func TestADeactivatedMemberDoesNotFindTheWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	rowan := env.SiteActor(t, fixtures.LarchFormerOwnerRowanEmail)
	params := siteapi.SiteMembershipsListParams{WorkspaceID: eid(fixtures.LarchID)}

	_, err := rowan.SiteMembershipsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteMembershipsUpdateOfADeactivatedMemberIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchSageMembershipID)}
	form := &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin}

	_, err := lea.SiteMembershipsUpdate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := standingOfMember(t, env, fixtures.LarchSageMembershipID)
	assert.Equal(t, "member, deactivated", stored)
}

func TestSiteMembershipsReactivateReturnsTheRoleTheMemberHad(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsReactivateParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchRowanMembershipID)}

	rowan, err := lea.SiteMembershipsReactivate(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleOwner, rowan.Role)
	assert.True(t, rowan.DeactivatedAt.IsNull())
	stored := standingOfMember(t, env, fixtures.LarchRowanMembershipID)
	assert.Equal(t, "owner", stored)
	trail := deactivationTrail(t, env, fixtures.LarchID, auditaction.MembershipReactivate)
	assert.Equal(t, map[string]string{testhelper.ID(fixtures.LarchRowanMembershipID): fixtures.LarchOwnerLeaName}, trail)
}

// Bringing an Owner back needs owners:manage.
func TestSiteMembershipsReactivateOfAnOwnerIsRefusedToAnAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	ash := env.SiteActor(t, fixtures.LarchAdminAshEmail)
	params := siteapi.SiteMembershipsReactivateParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchRowanMembershipID)}

	_, err := ash.SiteMembershipsReactivate(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored := standingOfMember(t, env, fixtures.LarchRowanMembershipID)
	assert.Equal(t, "owner, deactivated", stored)
}

// A Deactivated Owner counts as no Owner: beside Rowan, Lea is the last one.
func TestSiteMembershipsDeactivateOfTheOnlyOwnerBesideADeactivatedOneIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchOwnerMembershipID)}

	_, err := lea.SiteMembershipsDeactivate(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	stored := standingOfMember(t, env, fixtures.LarchOwnerMembershipID)
	assert.Equal(t, "owner", stored)
}

func TestSiteMembershipsDeactivateOfOneOfTwoOwnersSucceeds(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.InitechID), MembershipID: eid(fixtures.InitechOwnerMembershipID)}

	_, err := olga.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	stored := standingOfMember(t, env, fixtures.InitechOwnerMembershipID)
	assert.Equal(t, "owner, deactivated", stored)
}

// Delete for good deletes the Deactivated Membership, so the person is a stranger again, and is
// recorded as `membership.delete`.
func TestSiteMembershipsDeleteDeletesADeactivatedMemberForGood(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteMembershipsDeleteParams{WorkspaceID: eid(fixtures.LarchID), MembershipID: eid(fixtures.LarchSageMembershipID)}

	err := lea.SiteMembershipsDelete(t.Context(), params)

	require.NoError(t, err)
	kept, err := env.Unscoped.Membership.Query().Where(membership.ID(fixtures.LarchSageMembershipID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
	trail := deactivationTrail(t, env, fixtures.LarchID, auditaction.MembershipDelete)
	assert.Equal(t, map[string]string{testhelper.ID(fixtures.LarchSageMembershipID): fixtures.LarchOwnerLeaName}, trail)
}

// The invite operation never invites a Deactivated member's address: it skips and names it.
func TestSiteInvitationsCreateSkipsADeactivatedMember(t *testing.T) {
	env := testhelper.Setup(t)
	lea := env.SiteActor(t, fixtures.LarchOwnerLeaEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.LarchID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{fixtures.LarchFormerSageEmail}

	res, err := lea.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Empty(t, res.Invitations)
	assert.Equal(t, []siteapi.SiteSkippedInvitation{{Email: fixtures.LarchFormerSageEmail, Reason: siteapi.SiteInvitationSkipReasonDeactivatedMember}}, res.Skipped)
	pending := pendingInvitationsOf(t, env, fixtures.LarchOrganizationID)
	assert.Equal(t, []int64{fixtures.InvitationLarchIrisID}, pending)
}

// User deletion deletes every Membership of the User, a Deactivated one included.
func TestSiteUserDeleteMeDeletesADeactivatedMembership(t *testing.T) {
	env := testhelper.Setup(t)
	sage := env.SiteActorProven(t, fixtures.LarchFormerSageEmail)

	_, err := sage.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	kept, err := env.Unscoped.Membership.Query().Where(membership.ID(fixtures.LarchSageMembershipID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, kept)
}

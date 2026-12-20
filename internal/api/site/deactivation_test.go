package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func deactivateParams(workspace, membership int64) siteapi.SiteMembershipsDeactivateParams {
	return siteapi.SiteMembershipsDeactivateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](workspace), ID: idStr(membership)}
}

// Deactivating a member (ADR 0318) keeps their Membership, lists it after the active ones and takes
// the Workspace out of their access and list at once; Reactivation returns it with the Role it had.
func TestDeactivatingAMemberTakesTheirAccessAndReactivationReturnsIt(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	before := workspaceIDs(t, mary)
	require.Contains(t, before, acme)

	// test writes: the Deactivation and the Reactivation are the operations under test
	deactivated, err := owner.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID))
	require.NoError(t, err)
	assert.False(t, deactivated.DeactivatedAt.IsNull())

	during := workspaceIDs(t, mary)
	assert.NotContains(t, during, acme, "the Workspace left their list")
	_, err = mary.SiteMembershipsList(t.Context(), siteapi.SiteMembershipsListParams{WorkspaceId: acme})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	members := acmeMembers(t, owner)
	listed := lo.Map(members, func(m siteapi.SiteMembershipResource, _ int) siteapi.EmailAddress { return m.Email })
	assert.Equal(t, []siteapi.EmailAddress{fixtures.OwnerJohnEmail, fixtures.AdminAliceEmail, fixtures.MemberMaryEmail}, listed, "a Deactivated member is listed last")

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme, events.ActionMembershipDeactivate)
	assert.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, auditTargetIDs(entries))
	assert.Equal(t, []string{fixtures.OwnerJohnName}, lo.Map(entries, func(e siteapi.AuditEntryResource, _ int) string { return e.Actor.Name.Value }))

	// A Deactivated member's Role cannot be changed.
	_, err = owner.SiteMembershipsUpdate(t.Context(), &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: acme, ID: idStr(fixtures.AcmeMemberMembershipID)})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	reactivated, err := owner.SiteMembershipsReactivate(t.Context(), siteapi.SiteMembershipsReactivateParams(deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID)))
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleMember, reactivated.Role)
	assert.True(t, reactivated.DeactivatedAt.IsNull())
	after := workspaceIDs(t, mary)
	assert.Contains(t, after, acme)
	reactivations := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme, events.ActionMembershipReactivate)
	assert.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, auditTargetIDs(reactivations))
}

// Delete for good deletes the Deactivated Membership, so the person is a stranger again, and is
// recorded as `membership.delete`.
func TestDeleteForGoodDeletesADeactivatedMember(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	// test writes: the Deactivation and Delete for good are the operations under test
	_, err := owner.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID))
	require.NoError(t, err)
	err = owner.SiteMembershipsDelete(t.Context(), siteapi.SiteMembershipsDeleteParams(deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID)))
	require.NoError(t, err)

	emails := lo.Map(acmeMembers(t, owner), func(m siteapi.SiteMembershipResource, _ int) siteapi.EmailAddress { return m.Email })
	assert.NotContains(t, emails, siteapi.EmailAddress(fixtures.MemberMaryEmail))
	deletions := entriesNamed(t, env, fixtures.OwnerJohnEmail, acme, events.ActionMembershipDelete)
	assert.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, auditTargetIDs(deletions))
}

// A Deactivated Owner counts as no Owner: the remaining Owner is the last one, and bringing the
// other back needs owners:manage.
func TestADeactivatedOwnerCountsAsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	admin := env.SiteActor(t, fixtures.InitechAdminAdaEmail)

	// test writes: the Deactivations and the Reactivations are the operations under test
	_, err := olga.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.InitechID, fixtures.InitechCoOwnerMembershipID))
	require.NoError(t, err)

	_, err = olga.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.InitechID, fixtures.InitechOwnerMembershipID))
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = admin.SiteMembershipsReactivate(t.Context(), siteapi.SiteMembershipsReactivateParams(deactivateParams(fixtures.InitechID, fixtures.InitechCoOwnerMembershipID)))
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	_, err = olga.SiteMembershipsReactivate(t.Context(), siteapi.SiteMembershipsReactivateParams(deactivateParams(fixtures.InitechID, fixtures.InitechCoOwnerMembershipID)))
	require.NoError(t, err)
	_, err = olga.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.InitechID, fixtures.InitechOwnerMembershipID))
	require.NoError(t, err, "two Owners again")
}

// The invite operation never invites a Deactivated member's address: it skips and names it.
func TestInvitingADeactivatedMembersAddressIsSkipped(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	acme := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)

	// test writes: the Deactivation is the state the refused invitation is about
	_, err := owner.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID))
	require.NoError(t, err)

	res, err := owner.SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{fixtures.MemberMaryEmail}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	assert.Empty(t, res.Invitations)
	assert.Equal(t, []siteapi.SiteSkippedInvitation{{Email: fixtures.MemberMaryEmail, Reason: siteapi.SiteInvitationSkipReasonDeactivatedMember}}, res.Skipped)
}

// User deletion deletes every Membership of the User, a Deactivated one included.
func TestUserDeletionDeletesADeactivatedMembership(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: the Deactivation is the state the User deletion is asked about
	_, err := owner.SiteMembershipsDeactivate(t.Context(), deactivateParams(fixtures.AcmeID, fixtures.AcmeMemberMembershipID))
	require.NoError(t, err)
	// test writes: the user deletion is the operation under test
	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteUserDeleteUser(t.Context(), &siteapi.SiteDeleteUserInput{
		Email: fixtures.MemberMaryEmail, CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
	})
	require.NoError(t, err)

	emails := lo.Map(acmeMembers(t, owner), func(m siteapi.SiteMembershipResource, _ int) siteapi.EmailAddress { return m.Email })
	assert.NotContains(t, emails, siteapi.EmailAddress(fixtures.MemberMaryEmail))
}

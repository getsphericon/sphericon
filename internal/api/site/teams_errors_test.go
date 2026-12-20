package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/invitation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

func TestSiteMembershipsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	memberID := idStr(fixtures.AcmeMemberMembershipID)
	ownerID := idStr(fixtures.AcmeOwnerMembershipID)
	role := &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin}

	// List: foreign workspaceID is a 404, a plain member may list, anonymous is rejected.
	_, err := owner.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = member.SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceId: acme})
	require.NoError(t, err)
	_, err = env.SiteAnonymous(t).SiteMembershipsList(ctx, siteapi.SiteMembershipsListParams{WorkspaceId: acme})
	require.Error(t, err)

	// Update.
	_, err = owner.SiteMembershipsUpdate(ctx, role, siteapi.SiteMembershipsUpdateParams{WorkspaceId: foreign, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = owner.SiteMembershipsUpdate(ctx, role, siteapi.SiteMembershipsUpdateParams{WorkspaceId: acme, MembershipId: idStr(99999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	// A Globex membership is invisible through Acme.
	_, err = owner.SiteMembershipsUpdate(ctx, role, siteapi.SiteMembershipsUpdateParams{WorkspaceId: acme, MembershipId: idStr(fixtures.GlobexOwnerMembershipID)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// An admin may not grant the owner role.
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	_, err = admin.SiteMembershipsUpdate(ctx, &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleOwner},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: acme, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	stored, err := env.Unscoped.Membership.Get(ctx, fixtures.AcmeMemberMembershipID)
	require.NoError(t, err)
	assert.Equal(t, memberrole.Member, stored.Role)

	// Deactivate.
	_, err = owner.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceId: foreign, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = member.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceId: acme, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = owner.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceId: acme, MembershipId: idStr(99999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = admin.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceId: acme, MembershipId: ownerID})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)

	// Delete for good and Reactivate need a Deactivated member.
	err = owner.SiteMembershipsDelete(ctx, siteapi.SiteMembershipsDeleteParams{WorkspaceId: acme, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	_, err = owner.SiteMembershipsReactivate(ctx, siteapi.SiteMembershipsReactivateParams{WorkspaceId: acme, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	// The owner deactivates the plain member for real: the Membership stays, marked.
	_, err = owner.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceId: acme, MembershipId: memberID})
	require.NoError(t, err)
	stored, err = env.Unscoped.Membership.Get(ctx, fixtures.AcmeMemberMembershipID)
	require.NoError(t, err)
	assert.NotNil(t, stored.DeactivatedAt)
	_, err = owner.SiteMembershipsDeactivate(ctx, siteapi.SiteMembershipsDeactivateParams{WorkspaceId: acme, MembershipId: memberID})
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSiteInvitationsErrorBranches(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	ctx := t.Context()
	acme, foreign := testhelper.EID[siteapi.EntityId](fixtures.AcmeID), testhelper.EID[siteapi.EntityId](fixtures.GlobexID)
	in := func(email string) *siteapi.SiteCreateInvitationInput {
		return &siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(email)}, Role: siteapi.SiteInvitableRoleMember}
	}

	// List: scoped and authenticated; any member may read it.
	_, err := owner.SiteInvitationsList(ctx, siteapi.SiteInvitationsListParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, err = member.SiteInvitationsList(ctx, siteapi.SiteInvitationsListParams{WorkspaceId: acme})
	require.NoError(t, err)

	// Create: foreign workspaceID 404; an existing member is skipped and named.
	_, err = owner.SiteInvitationsCreate(ctx, in("x@acme.test"), siteapi.SiteInvitationsCreateParams{WorkspaceId: foreign})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	skipped, err := owner.SiteInvitationsCreate(ctx, in(fixtures.MemberMaryEmail), siteapi.SiteInvitationsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	assert.Empty(t, skipped.Invitations)
	assert.Equal(t, []siteapi.SiteSkippedInvitation{{Email: fixtures.MemberMaryEmail, Reason: siteapi.SiteInvitationSkipReasonAlreadyMember}}, skipped.Skipped)

	// Re-inviting the same address reissues the invitation instead of duplicating it.
	first, err := owner.SiteInvitationsCreate(ctx, in("twice@acme.test"), siteapi.SiteInvitationsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	second, err := owner.SiteInvitationsCreate(ctx, &siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"twice@acme.test"}, Role: siteapi.SiteInvitableRoleAdmin},
		siteapi.SiteInvitationsCreateParams{WorkspaceId: acme})
	require.NoError(t, err)
	r1, r2 := first.Invitations[0], second.Invitations[0]
	assert.Equal(t, r1.Resource.ID, r2.Resource.ID)
	assert.NotEqual(t, r1.InviteUrl, r2.InviteUrl)
	invited, err := env.Unscoped.Invitation.Query().Where(invitation.Email("twice@acme.test")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, memberrole.InvitedAdmin, invited.Role)

	// Delete: foreign, forbidden, bad id, unknown, success.
	id := r1.Resource.ID
	err = owner.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{WorkspaceId: foreign, InvitationId: id})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = owner.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{WorkspaceId: acme, InvitationId: idStr(99999)})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = owner.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{WorkspaceId: acme, InvitationId: id})
	require.NoError(t, err)
	left, err := env.Unscoped.Invitation.Query().Where(invitation.Email("twice@acme.test")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, left)
}

func TestSitePublicInvitationsRejectBadInput(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteAnonymous(t)
	ctx := t.Context()

	_, err := c.SitePublicInvitationsLookup(ctx, siteapi.SitePublicInvitationsLookupParams{Token: "no-such-token"})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	// A brand-new invitee must supply a name and password.
	err = c.SitePublicInvitationsAccept(ctx, &siteapi.SiteAcceptInvitationInput{}, siteapi.SitePublicInvitationsAcceptParams{Token: "inv_fixture_token_acme"})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	pending, err := env.Unscoped.Invitation.Query().Where(invitation.AcceptedAtIsNil(), invitation.Email("invited@acme.test")).Exist(ctx)
	require.NoError(t, err)
	assert.True(t, pending, "the invitation was not consumed")
}

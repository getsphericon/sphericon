package site_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// idStr does what eid (ids_test.go) does.
func idStr(id int64) siteapi.EntityID {
	return testhelper.EID[siteapi.EntityID](id)
}

// standingOfMember is the Role the Membership id gives, with "deactivated" beside it when it lets nobody in.
func standingOfMember(t *testing.T, env *testhelper.TestEnv, id int64) string {
	t.Helper()
	held, err := env.Unscoped.Membership.Query().Where(membership.ID(id)).Only(t.Context())
	require.NoError(t, err)
	return string(held.Role) + lo.Ternary(held.DeactivatedAt == nil, "", ", deactivated")
}

// Dana joined by domain and is Deactivated: the list keeps her.
func TestSiteMembershipsListAnswersEveryMember(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteMembershipsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	for name, email := range map[string]string{"an Owner": fixtures.OwnerJohnEmail, "a Member": fixtures.MemberMaryEmail} {
		t.Run(name, func(t *testing.T) {
			viewer := env.SiteActor(t, email)

			list, err := viewer.SiteMembershipsList(t.Context(), params)

			require.NoError(t, err)
			roles := lo.SliceToMap(list, func(m siteapi.SiteMembershipResource) (string, siteapi.SiteMembershipRole) {
				return string(m.Email), m.Role
			})
			assert.Equal(t, map[string]siteapi.SiteMembershipRole{
				fixtures.OwnerJohnEmail:                   siteapi.SiteMembershipRoleOwner,
				fixtures.AdminAliceEmail:                  siteapi.SiteMembershipRoleAdmin,
				fixtures.MemberMaryEmail:                  siteapi.SiteMembershipRoleMember,
				fixtures.AcmeDomainJoinerDeactivatedEmail: siteapi.SiteMembershipRoleMember,
			}, roles)
		})
	}
}

func TestSiteMembershipsUpdateRaisesAMember(t *testing.T) {
	for name, email := range map[string]string{"by an Owner": fixtures.TidewaterManagerAbeEmail, "by an Admin": fixtures.TidewaterAdminGusEmail} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			manager := env.SiteActor(t, email)
			params := siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID), MembershipID: eid(fixtures.TidewaterJoyMillMembershipID)}
			form := &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin}

			joy, err := manager.SiteMembershipsUpdate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.SiteMembershipRoleAdmin, joy.Role)
			stored := standingOfMember(t, env, fixtures.TidewaterJoyMillMembershipID)
			assert.Equal(t, "admin", stored)
		})
	}
}

// Giving the Owner Role and changing an Owner need owners:manage, which only an Owner holds (ADR 0061). Abe is
// Mill's only Owner, and Eda's Membership is of a Workspace in another Organization.
func TestSiteMembershipsUpdateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		actor        string
		membershipID int64
		role         siteapi.SiteMembershipRole
		status       int
		stays        string
	}{
		"to a Member":                    {fixtures.TidewaterMemberJoyEmail, fixtures.TidewaterJoyMillMembershipID, siteapi.SiteMembershipRoleAdmin, http.StatusForbidden, "member"},
		"to an Admin who makes an Owner": {fixtures.TidewaterAdminGusEmail, fixtures.TidewaterJoyMillMembershipID, siteapi.SiteMembershipRoleOwner, http.StatusForbidden, "member"},
		"to an Admin who demotes one":    {fixtures.TidewaterAdminGusEmail, fixtures.TidewaterAbeMillMembershipID, siteapi.SiteMembershipRoleMember, http.StatusForbidden, "owner"},
		"to the only Owner":              {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterAbeMillMembershipID, siteapi.SiteMembershipRoleMember, http.StatusConflict, "owner"},
		"of a member of another":         {fixtures.TidewaterManagerAbeEmail, fixtures.GlobexOwnerMembershipID, siteapi.SiteMembershipRoleMember, http.StatusNotFound, "owner"},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.TidewaterMillID), MembershipID: eid(tc.membershipID)}
			form := &siteapi.SiteUpdateMembershipInput{Role: tc.role}

			_, err := actor.SiteMembershipsUpdate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored := standingOfMember(t, env, tc.membershipID)
			assert.Equal(t, tc.stays, stored)
		})
	}
}

// The Membership stays, marked.
func TestSiteMembershipsDeactivateKeepsTheMembership(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.TidewaterMillID), MembershipID: eid(fixtures.TidewaterJoyMillMembershipID)}

	_, err := abe.SiteMembershipsDeactivate(t.Context(), params)

	require.NoError(t, err)
	stored := standingOfMember(t, env, fixtures.TidewaterJoyMillMembershipID)
	assert.Equal(t, "member, deactivated", stored)
}

func TestSiteMembershipsDeactivateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		actor        string
		membershipID int64
		status       int
		stays        string
	}{
		"to a Member":              {fixtures.TidewaterMemberJoyEmail, fixtures.TidewaterCalMillMembershipID, http.StatusForbidden, "member"},
		"to an Admin, of an Owner": {fixtures.TidewaterAdminGusEmail, fixtures.TidewaterAbeMillMembershipID, http.StatusForbidden, "owner"},
		"of the only Owner":        {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterAbeMillMembershipID, http.StatusConflict, "owner"},
		"of a Deactivated member":  {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterLivMillMembershipID, http.StatusConflict, "member, deactivated"},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: eid(fixtures.TidewaterMillID), MembershipID: eid(tc.membershipID)}

			_, err := actor.SiteMembershipsDeactivate(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			stored := standingOfMember(t, env, tc.membershipID)
			assert.Equal(t, tc.stays, stored)
		})
	}
}

func TestOnlyADeactivatedMemberIsReactivatedOrDeletedForGood(t *testing.T) {
	env := testhelper.Setup(t)
	mill, joy := eid(fixtures.TidewaterMillID), eid(fixtures.TidewaterJoyMillMembershipID)

	for name, change := range map[string]func(ctx context.Context, abe *siteapi.Client) error{
		"reactivated": func(ctx context.Context, abe *siteapi.Client) error {
			_, err := abe.SiteMembershipsReactivate(ctx, siteapi.SiteMembershipsReactivateParams{WorkspaceID: mill, MembershipID: joy})
			return err
		},
		"deleted for good": func(ctx context.Context, abe *siteapi.Client) error {
			return abe.SiteMembershipsDelete(ctx, siteapi.SiteMembershipsDeleteParams{WorkspaceID: mill, MembershipID: joy})
		},
	} {
		t.Run(name, func(t *testing.T) {
			abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)

			err := change(t.Context(), abe)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
			stored := standingOfMember(t, env, fixtures.TidewaterJoyMillMembershipID)
			assert.Equal(t, "member", stored)
		})
	}
}

// Any member reads the pending Invitations: Mill's own and the Organization's that name it.
func TestSiteInvitationsListAnswersAMember(t *testing.T) {
	env := testhelper.Setup(t)
	joy := env.SiteActor(t, fixtures.TidewaterMemberJoyEmail)
	params := siteapi.SiteInvitationsListParams{WorkspaceID: eid(fixtures.TidewaterMillID)}

	listed, err := joy.SiteInvitationsList(t.Context(), params)

	require.NoError(t, err)
	byOrganization := lo.SliceToMap(listed, func(i siteapi.SiteInvitationResource) (string, bool) { return string(i.Email), i.ByOrganization })
	assert.Equal(t, map[string]bool{
		fixtures.InvitationTidewaterThreeEmail:         true,
		fixtures.InvitationTidewaterWithSuspendedEmail: true,
		fixtures.InvitationTidewaterWithDeletedEmail:   true,
		fixtures.InvitationTidewaterMillTeamEmail:      false,
	}, byOrganization)
}

// teamInvitation is the stored Invitation Abe sent from Mill's team, nil once it is revoked.
func teamInvitation(t *testing.T, env *testhelper.TestEnv) *ent.Invitation {
	t.Helper()
	found, err := env.Unscoped.Invitation.Get(t.Context(), fixtures.InvitationTidewaterMillTeamID)
	require.NoError(t, ent.MaskNotFound(err))
	return found
}

func TestSiteInvitationsDeleteRevokesTheInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	gus := env.SiteActor(t, fixtures.TidewaterAdminGusEmail)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: eid(fixtures.TidewaterMillID), InvitationID: eid(fixtures.InvitationTidewaterMillTeamID)}

	err := gus.SiteInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	kept := teamInvitation(t, env)
	assert.Nil(t, kept)
}

func TestAMemberDoesNotManageTheInvitations(t *testing.T) {
	env := testhelper.Setup(t)
	mill, invitationID := eid(fixtures.TidewaterMillID), eid(fixtures.InvitationTidewaterMillTeamID)
	before := teamInvitation(t, env)

	for name, change := range map[string]func(ctx context.Context, joy *siteapi.Client) error{
		"by inviting that address again": func(ctx context.Context, joy *siteapi.Client) error {
			form := &siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{fixtures.InvitationTidewaterMillTeamEmail}, Role: siteapi.SiteInvitableRoleAdmin}
			_, err := joy.SiteInvitationsCreate(ctx, form, siteapi.SiteInvitationsCreateParams{WorkspaceID: mill})
			return err
		},
		"by resending one": func(ctx context.Context, joy *siteapi.Client) error {
			_, err := joy.SiteInvitationsResend(ctx, siteapi.SiteInvitationsResendParams{WorkspaceID: mill, InvitationID: invitationID})
			return err
		},
		"by revoking one": func(ctx context.Context, joy *siteapi.Client) error {
			return joy.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{WorkspaceID: mill, InvitationID: invitationID})
		},
	} {
		t.Run(name, func(t *testing.T) {
			joy := env.SiteActor(t, fixtures.TidewaterMemberJoyEmail)

			err := change(t.Context(), joy)

			testhelper.SiteRefusal(t, err, http.StatusForbidden)
			kept := teamInvitation(t, env)
			require.NotNil(t, kept)
			assert.Equal(t, before.TokenHash, kept.TokenHash)
			places := invitedPlaces(t, env, kept.ID)
			assert.Equal(t, map[int64]memberrole.Invited{fixtures.TidewaterMillID: memberrole.InvitedMember}, places)
		})
	}
}

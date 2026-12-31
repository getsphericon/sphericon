package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/joinlink"
	"github.com/getsphericon/sphericon/ent/membership"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

func placeNames(places []siteapi.SiteOrganizationPersonPlace) []string {
	return lo.Map(places, func(p siteapi.SiteOrganizationPersonPlace, _ int) string { return p.Name })
}

// recordedOn is the Memberships' part of the Audit log of a Workspace.
func recordedOn(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID,
		auditaction.MembershipTakeOwnership, auditaction.MembershipDeactivate)
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string {
		return string(e.Action) + " " + e.TargetName + " by " + e.Actor.Name
	})
}

// workingTokensOf are the Workspaces the User has a Personal token or an Agent connection in that is not
// revoked.
func workingTokensOf(t *testing.T, env *testhelper.TestEnv, userID int64) []int64 {
	t.Helper()
	var ids []int64
	err := env.Unscoped.APIToken.Query().
		Where(apitoken.HasMembershipWith(membership.UserID(userID)), apitoken.RevokedAtIsNil()).
		Unique(true).Select(apitoken.FieldWorkspaceID).Scan(t.Context(), &ids)
	require.NoError(t, err)
	return ids
}

// Wes is the only Owner of Bakery, Cycles and the deleted Florist, and one of two of Dental (ADR 0411). Cal
// is a member of one Workspace and a Billing member. Liv has lost her access already.
func TestSiteOrganizationPeoplePreviewDeactivationSaysWhatThePersonLoses(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner                 string
		organization, userID  int64
		loses, becomesOwnerOf []string
		endsBillingRole       bool
	}{
		"an Owner of Workspaces": {
			fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID, fixtures.HarborWorkspaceOwnerWesID,
			[]string{"Harbor Bakery", "Harbor Cycles", "Harbor Dental", "Harbor Florist"},
			[]string{"Harbor Bakery", "Harbor Cycles", "Harbor Florist"}, false,
		},
		"a member who is a Billing member": {
			fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterOrganizationID, fixtures.TidewaterBillingCalID,
			[]string{"Tidewater Mill"}, []string{}, true,
		},
		"a person Deactivated already": {
			fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterOrganizationID, fixtures.TidewaterFormerLivID,
			[]string{}, []string{}, false,
		},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteOrganizationPeoplePreviewDeactivationParams{OrganizationID: eid(tc.organization), UserID: eid(tc.userID)}

			preview, err := owner.SiteOrganizationPeoplePreviewDeactivation(t.Context(), params)

			require.NoError(t, err)
			loses, becomesOwnerOf := placeNames(preview.Loses), placeNames(preview.BecomesOwnerOf)
			assert.Equal(t, tc.loses, loses)
			assert.Equal(t, tc.becomesOwnerOf, becomesOwnerOf)
			assert.Equal(t, tc.endsBillingRole, preview.EndsBillingRole)
		})
	}
}

// The Organization Owner takes the ownership of what would be left with none, the deleted Workspace too, so
// a restore does not let the person back in. Their Personal tokens and Agent connections end in each.
func TestSiteOrganizationPeopleDeactivateEverywhereTakesTheAccessOfAnOwner(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborWorkspaceOwnerWesID)}

	err := nadia.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), params)

	require.NoError(t, err)
	ofWes := activeRolesOf(t, env, fixtures.HarborWorkspaceOwnerWesID)
	assert.Empty(t, ofWes)
	ofNadia := activeRolesOf(t, env, fixtures.HarborOrgOwnerNadiaID)
	assert.Equal(t, map[int64]memberrole.Role{
		fixtures.HarborBakeryID: memberrole.Owner, fixtures.HarborCyclesID: memberrole.Owner, fixtures.HarborFloristID: memberrole.Owner,
	}, ofNadia)
	handedOver := []string{
		"membership.take_ownership Nadia Okafor by Nadia Okafor",
		"membership.deactivate Wes Lindqvist by Nadia Okafor",
	}
	bakery, cycles := recordedOn(t, env, fixtures.HarborBakeryID), recordedOn(t, env, fixtures.HarborCyclesID)
	florist, dental := recordedOn(t, env, fixtures.HarborFloristID), recordedOn(t, env, fixtures.HarborDentalID)
	assert.Equal(t, handedOver, bakery)
	assert.Equal(t, handedOver, cycles)
	assert.Equal(t, handedOver, florist)
	assert.Equal(t, []string{"membership.deactivate Wes Lindqvist by Nadia Okafor"}, dental)
	tokens := workingTokensOf(t, env, fixtures.HarborWorkspaceOwnerWesID)
	assert.Empty(t, tokens)
}

// Tess is in three Workspaces of Harbor and in Tess Studio, of an Organization of her own.
func TestSiteOrganizationPeopleDeactivateEverywhereLeavesAnotherOrganizationsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborTessID)}

	err := nadia.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), params)

	require.NoError(t, err)
	roles := activeRolesOf(t, env, fixtures.HarborTessID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.TessStudioID: memberrole.Owner}, roles)
	tokens := workingTokensOf(t, env, fixtures.HarborTessID)
	assert.Equal(t, []int64{fixtures.TessStudioID}, tokens)
}

// What they made to admit others ends with their access (ADR 0354): Abe made Mill's Join link and sent one
// Invitation from its team.
func TestSiteOrganizationPeopleDeactivateEverywhereEndsTheirJoinLinkAndInvitations(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), UserID: eid(fixtures.TidewaterManagerAbeID)}

	err := ivy.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), params)

	require.NoError(t, err)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, lo.Without(tidewaterInvitations, fixtures.InvitationTidewaterMillTeamID), pending)
	links, err := env.Unscoped.JoinLink.Query().Where(joinlink.WorkspaceID(fixtures.TidewaterMillID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Empty(t, links)
}

// Cal is a member of Mill, invited into Forge, and a Billing member.
func TestSiteOrganizationPeopleDeactivateEverywhereEndsTheirInvitationAndBillingRole(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), UserID: eid(fixtures.TidewaterBillingCalID)}

	err := ivy.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), params)

	require.NoError(t, err)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, lo.Without(tidewaterInvitations, fixtures.InvitationTidewaterCalID), pending)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.Empty(t, holders[orgrole.BillingMember])
	record := organizationActions(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_remove by Ivy Calloway"}, record)
}

func TestSiteOrganizationPeopleDeactivateEverywhereEndsTheRoleOfABillingMemberWithNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborBillingBoID)}

	err := nadia.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Empty(t, holders[orgrole.BillingMember])
}

// keptEverywhere are the people whose access everywhere the caller may not take: Ivy and Ruth both own
// Tidewater, and Abe owns its Workspaces with no role in it.
var keptEverywhere = map[string]struct {
	actor  string
	userID int64
	status int
}{
	"an Organization Owner themself":       {fixtures.TidewaterCoOwnerRuthEmail, fixtures.TidewaterCoOwnerRuthID, http.StatusConflict},
	"another Organization Owner":           {fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterCoOwnerRuthID, http.StatusConflict},
	"a person of another Organization":     {fixtures.TidewaterOwnerIvyEmail, fixtures.OwnerJohnID, http.StatusNotFound},
	"a member, by an Owner of a Workspace": {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterMemberJoyID, http.StatusNotFound},
}

func TestSiteOrganizationPeoplePreviewDeactivationIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range keptEverywhere {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteOrganizationPeoplePreviewDeactivationParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), UserID: eid(tc.userID)}

			_, err := actor.SiteOrganizationPeoplePreviewDeactivation(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

func TestSiteOrganizationPeopleDeactivateEverywhereIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range keptEverywhere {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteOrganizationPeopleDeactivateEverywhereParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), UserID: eid(tc.userID)}
			before := activeRolesOf(t, env, tc.userID)

			err := actor.SiteOrganizationPeopleDeactivateEverywhere(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			after := activeRolesOf(t, env, tc.userID)
			assert.Equal(t, before, after)
			entries := env.AuditEntries(t, fixtures.TidewaterMillID, auditaction.MembershipDeactivate)
			assert.Empty(t, entries)
		})
	}
}

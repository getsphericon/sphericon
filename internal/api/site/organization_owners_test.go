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
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// activeRolesOf are the Roles of the User in the Workspaces that let them in, by Workspace.
func activeRolesOf(t *testing.T, env *testhelper.TestEnv, userID int64) map[int64]memberrole.Role {
	t.Helper()
	active, err := env.Unscoped.Membership.Query().
		Where(membership.UserID(userID), membership.DeactivatedAtIsNil()).All(t.Context())
	require.NoError(t, err)
	return lo.SliceToMap(active, func(m *ent.Membership) (int64, memberrole.Role) { return m.WorkspaceID, m.Role })
}

// Harbor's roles as the fixtures have them: Nadia owns it and Bo pays for it.
var harborRoles = map[orgrole.Role][]int64{
	orgrole.Owner:         {fixtures.HarborOrgOwnerNadiaID},
	orgrole.BillingMember: {fixtures.HarborBillingBoID},
}

// The role is in no Workspace the person was not in, and nobody is mailed.
func TestSiteOrganizationOwnersAppointGivesTheRoleToAMemberOfOneWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationOwnersAppointParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborDevonID)}

	err := nadia.SiteOrganizationOwnersAppoint(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []int64{fixtures.HarborOrgOwnerNadiaID, fixtures.HarborDevonID}, holders[orgrole.Owner])
	roles := activeRolesOf(t, env, fixtures.HarborDevonID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.HarborBakeryID: memberrole.Member}, roles)
	record := organizationRecord(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []organizationChange{{"organization.owner_appoint", "Nadia Okafor", map[string]any{
		organizationaudit.DiffOwner: events.Became(auditedPerson(fixtures.HarborDevonID, "Devon Park")),
	}}}, record)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

func TestSiteOrganizationOwnersAppointOfAnOwnerChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationOwnersAppointParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborOrgOwnerNadiaID)}

	err := nadia.SiteOrganizationOwnersAppoint(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, harborRoles, holders)
	record := organizationRecord(t, env, fixtures.HarborOrganizationID)
	assert.Empty(t, record)
}

// Bo is a Billing member who is only invited into a Workspace, Mary is of another Organization and Liv
// is Deactivated in the one Workspace she was in.
func TestSiteOrganizationOwnersAppointFindsOnlyWhoAWorkspaceLetsIn(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner                string
		organization, userID int64
	}{
		"a Billing member with no Workspace": {fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID, fixtures.HarborBillingBoID},
		"a person of another Organization":   {fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrganizationID, fixtures.MemberMaryID},
		"a Deactivated member":               {fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterOrganizationID, fixtures.TidewaterFormerLivID},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteOrganizationOwnersAppointParams{OrganizationID: eid(tc.organization), UserID: eid(tc.userID)}

			err := owner.SiteOrganizationOwnersAppoint(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			holders := organizationRoleHolders(t, env, tc.organization)
			assert.NotContains(t, holders[orgrole.Owner], tc.userID)
			record := organizationRecord(t, env, tc.organization)
			assert.Empty(t, record)
		})
	}
}

// The refusal says what to do instead.
func TestSiteOrganizationOwnersRemoveKeepsTheLastOwner(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationOwnersRemoveParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborOrgOwnerNadiaID)}

	err := nadia.SiteOrganizationOwnersRemove(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	message := testhelper.SiteMessage(refused)
	assert.Contains(t, message, "hand the organization over")
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, harborRoles, holders)
	record := organizationRecord(t, env, fixtures.HarborOrganizationID)
	assert.Empty(t, record)
}

// Tidewater has two Organization Owners, Ivy and Ruth.
func TestSiteOrganizationOwnersRemoveOfOneselfLeavesTheOther(t *testing.T) {
	env := testhelper.Setup(t)
	ruth := env.SiteActor(t, fixtures.TidewaterCoOwnerRuthEmail)
	params := siteapi.SiteOrganizationOwnersRemoveParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), UserID: eid(fixtures.TidewaterCoOwnerRuthID)}

	err := ruth.SiteOrganizationOwnersRemove(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.TidewaterOwnerIvyID}, holders[orgrole.Owner])
	record := organizationRecord(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []organizationChange{{"organization.owner_remove", "Ruth Amador", map[string]any{
		organizationaudit.DiffOwner: map[string]any{events.DiffFrom: auditedPerson(fixtures.TidewaterCoOwnerRuthID, "Ruth Amador")},
	}}}, record)
}

func TestSiteOrganizationOwnersRemoveOfAnotherChangesNoMembership(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationOwnersRemoveParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), UserID: eid(fixtures.TidewaterCoOwnerRuthID)}

	err := ivy.SiteOrganizationOwnersRemove(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.TidewaterOwnerIvyID}, holders[orgrole.Owner])
	roles := activeRolesOf(t, env, fixtures.TidewaterCoOwnerRuthID)
	assert.Equal(t, map[int64]memberrole.Role{fixtures.TidewaterKilnID: memberrole.Owner, fixtures.TidewaterMillID: memberrole.Member}, roles)
}

func TestSiteOrganizationOwnersRemoveFindsNoPersonWhoIsNoOwner(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationOwnersRemoveParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborDevonID)}

	err := nadia.SiteOrganizationOwnersRemove(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	record := organizationRecord(t, env, fixtures.HarborOrganizationID)
	assert.Empty(t, record)
}

func TestOnlyAnOrganizationOwnerChangesTheOrganizationOwners(t *testing.T) {
	env := testhelper.Setup(t)
	harbor := eid(fixtures.HarborOrganizationID)
	changes := map[string]func(ctx context.Context, c *siteapi.Client) error{
		"appoint": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteOrganizationOwnersAppoint(ctx, siteapi.SiteOrganizationOwnersAppointParams{OrganizationID: harbor, UserID: eid(fixtures.HarborDevonID)})
		},
		"remove": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteOrganizationOwnersRemove(ctx, siteapi.SiteOrganizationOwnersRemoveParams{OrganizationID: harbor, UserID: eid(fixtures.HarborOrgOwnerNadiaID)})
		},
		"hand over": func(ctx context.Context, c *siteapi.Client) error {
			return c.SiteOrganizationOwnersHandOver(ctx, siteapi.SiteOrganizationOwnersHandOverParams{OrganizationID: harbor, UserID: eid(fixtures.HarborTessID)})
		},
	}

	for who, tc := range map[string]struct {
		email  string
		status int
	}{
		"a Billing member":        {fixtures.HarborBillingBoEmail, http.StatusForbidden},
		"an Owner of a Workspace": {fixtures.HarborWorkspaceOwnerWesEmail, http.StatusNotFound},
	} {
		for what, change := range changes {
			t.Run(what+" as "+who, func(t *testing.T) {
				actor := env.SiteActor(t, tc.email)

				err := change(t.Context(), actor)

				testhelper.SiteRefusal(t, err, tc.status)
				holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
				assert.Equal(t, harborRoles, holders)
				record := organizationRecord(t, env, fixtures.HarborOrganizationID)
				assert.Empty(t, record)
			})
		}
	}
}

func TestSiteOrganizationOwnersHandOverMovesTheRoleAndTellsThePerson(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationOwnersHandOverParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborTessID)}

	err := nadia.SiteOrganizationOwnersHandOver(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []int64{fixtures.HarborTessID}, holders[orgrole.Owner])
	record := organizationRecord(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []organizationChange{{"organization.hand_over", "Nadia Okafor", map[string]any{
		organizationaudit.DiffOwner: events.Change(auditedPerson(fixtures.HarborOrgOwnerNadiaID, "Nadia Okafor"), auditedPerson(fixtures.HarborTessID, "Tess Romero")),
	}}}, record)
	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{fixtures.HarborTessEmail}, recipients)
	assert.Contains(t, mail[0].Subject, "Harbor Agency")
	assert.Contains(t, mail[0].Text, "Nadia Okafor")
	assert.Contains(t, mail[0].Text, "/organizations/1330000/general")
}

func TestSiteOrganizationOwnersHandOverIsOnlyToAWorkspaceOwnerWithNoRole(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, tc := range map[string]struct {
		userID int64
		status int
	}{
		"a member who owns no Workspace":   {fixtures.HarborDevonID, http.StatusConflict},
		"oneself":                          {fixtures.HarborOrgOwnerNadiaID, http.StatusConflict},
		"a person of another Organization": {fixtures.OwnerJaneID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteOrganizationOwnersHandOverParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(tc.userID)}

			err := nadia.SiteOrganizationOwnersHandOver(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
			assert.Equal(t, harborRoles, holders)
			record := organizationRecord(t, env, fixtures.HarborOrganizationID)
			assert.Empty(t, record)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

// The refusal names the Organization that would be left without an Owner.
func TestSiteUserDeleteMeIsRefusedToTheLastOrganizationOwner(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActorProven(t, fixtures.HarborOrgOwnerNadiaEmail)

	_, err := nadia.SiteUserDeleteMe(t.Context())

	refused := testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	assert.Equal(t, []siteapi.SiteErrorOrganization{{ID: eid(fixtures.HarborOrganizationID), Name: fixtures.HarborOrganizationName}}, refused.Organizations)
	assert.Empty(t, refused.Workspaces)
	exists := userExists(t, env, fixtures.HarborOrgOwnerNadiaEmail)
	assert.True(t, exists)
	record := organizationRecord(t, env, fixtures.HarborOrganizationID)
	assert.Empty(t, record)
}

// The role goes with the User, and the record of the Organization says so.
func TestSiteUserDeleteMeTakesTheRoleOfAnOrganizationOwnerWhoIsNotTheLast(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActorProven(t, fixtures.TidewaterOwnerIvyEmail)

	_, err := ivy.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	exists := userExists(t, env, fixtures.TidewaterOwnerIvyEmail)
	assert.False(t, exists)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.TidewaterCoOwnerRuthID}, holders[orgrole.Owner])
	record := organizationRecord(t, env, fixtures.TidewaterOrganizationID)
	assert.Contains(t, record, organizationChange{"organization.owner_remove", "Ivy Calloway", map[string]any{
		organizationaudit.DiffOwner: map[string]any{events.DiffFrom: auditedPerson(fixtures.TidewaterOwnerIvyID, "Ivy Calloway")},
	}})
}

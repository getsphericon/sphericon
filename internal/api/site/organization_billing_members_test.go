package site_test

import (
	"net/http"
	"path"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
	orgrole "github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// organizationActions are the entries of the Organization audit log of the Organization id, each as its
// action and who made it.
func organizationActions(t *testing.T, env *testhelper.TestEnv, id int64) []string {
	t.Helper()
	return lo.Map(env.OrganizationAuditEntries(t, id), func(e *ent.OrganizationAuditEntry, _ int) string {
		return e.Action + " by " + lo.FromPtr(e.ActorName)
	})
}

func TestSiteOrganizationBillingMembersCreateInvitesAnAddressOutsideTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.HarborOrganizationID)}
	form := fakeBillingMemberForm(gofakeit.New(1))
	form.Email = "accountant@example.com"

	res, err := nadia.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.EmailAddress("accountant@example.com"), res.Invitation.Value.Email)
	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{"accountant@example.com"}, recipients)
	assert.Contains(t, mail[0].Text, "Billing member")
	assert.Contains(t, mail[0].Text, res.Invitation.Value.InviteURL)
	record := organizationActions(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_invite by Nadia Okafor"}, record)
	stored := storedInvitation(t, env, testhelper.Key(res.Invitation.Value.ID))
	assert.Equal(t, new(int64(fixtures.HarborOrganizationID)), stored.OrganizationID)
}

// Tess is in Workspaces of Harbor, so she is mailed nothing and keeps her Memberships.
func TestSiteOrganizationBillingMembersCreateGivesAMemberTheRoleAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.HarborOrganizationID)}
	form := fakeBillingMemberForm(gofakeit.New(1))
	form.Email = fixtures.HarborTessEmail

	res, err := nadia.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, res.Invitation.Null)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []int64{fixtures.HarborTessID, fixtures.HarborBillingBoID}, holders[orgrole.BillingMember])
	roles := activeRolesOf(t, env, fixtures.HarborTessID)
	assert.Equal(t, map[int64]memberrole.Role{
		fixtures.HarborBakeryID: memberrole.Member, fixtures.HarborCyclesID: memberrole.Admin,
		fixtures.HarborDentalID: memberrole.Owner, fixtures.TessStudioID: memberrole.Owner,
	}, roles)
	record := organizationActions(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_add by Nadia Okafor"}, record)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

func TestSiteOrganizationBillingMembersCreateOfABillingMemberChangesNothing(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.HarborOrganizationID)}
	form := fakeBillingMemberForm(gofakeit.New(1))
	form.Email = fixtures.HarborBillingBoEmail

	res, err := nadia.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.True(t, res.Invitation.Null)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, harborRoles, holders)
	record := organizationActions(t, env, fixtures.HarborOrganizationID)
	assert.Empty(t, record)
}

func TestSiteOrganizationBillingMembersCreateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.HarborOrganizationID)}

	for name, tc := range map[string]struct {
		actor, invited string
		status         int
	}{
		"of an Organization Owner":       {fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrgOwnerNadiaEmail, http.StatusConflict},
		"to a Billing member":            {fixtures.HarborBillingBoEmail, "accountant@example.com", http.StatusForbidden},
		"to the Owner of its Workspaces": {fixtures.HarborWorkspaceOwnerWesEmail, "accountant@example.com", http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			form := fakeBillingMemberForm(gofakeit.New(1))
			form.Email = siteapi.SiteInvitationAddress(tc.invited)

			_, err := actor.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
			assert.Equal(t, harborRoles, holders)
			record := organizationActions(t, env, fixtures.HarborOrganizationID)
			assert.Empty(t, record)
		})
	}
}

func TestSiteOrganizationBillingMembersCreateAgainRenewsTheOneInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeBillingMemberForm(gofakeit.New(1))
	form.Email = fixtures.InvitationTidewaterBillingEmail

	res, err := ivy.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.InvitationTidewaterBillingID), res.Invitation.Value.ID)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, tidewaterInvitations, pending)
}

// Tidewater invited one address in the last 24 hours, which is the limit here.
func TestSiteOrganizationBillingMembersCreateCountsAgainstTheDailyLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 1 }))
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeBillingMemberForm(gofakeit.New(1))

	_, err := ivy.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, tidewaterInvitations, pending)
}

// Somebody in the Organization is mailed nothing, so is counted nowhere.
func TestSiteOrganizationBillingMembersCreateOfAMemberIsNotCounted(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 1 }))
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeBillingMemberForm(gofakeit.New(1))
	form.Email = fixtures.TidewaterMemberJoyEmail

	_, err := ivy.SiteOrganizationBillingMembersCreate(t.Context(), form, params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.TidewaterBillingCalID, fixtures.TidewaterMemberJoyID}, holders[orgrole.BillingMember])
}

func TestSitePublicInvitationsLookupOfABillingInvitationNamesTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsLookupParams{Token: fixtures.InvitationTidewaterBillingToken}

	offer, err := visitor.SitePublicInvitationsLookup(t.Context(), params)

	require.NoError(t, err)
	assert.Empty(t, offer.Workspaces)
	assert.Equal(t, siteapi.NewNilString("Tidewater Group"), offer.BillingOrganizationName)
}

func TestSitePublicInvitationsAcceptSignsUpABillingMemberWithNoWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationTidewaterBillingToken}
	form := fakeAcceptInvitationForm(gofakeit.New(1))
	form.Name = siteapi.NewOptUserName("Ada Lovelace")

	err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	ada := userByEmail(t, env, fixtures.InvitationTidewaterBillingEmail)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.ElementsMatch(t, []int64{fixtures.TidewaterBillingCalID, ada.ID}, holders[orgrole.BillingMember])
	roles := activeRolesOf(t, env, ada.ID)
	assert.Empty(t, roles)
	record := organizationActions(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_add by Ada Lovelace"}, record)
}

func TestSitePublicInvitationsAcceptMakesAUserOfAnotherOrganizationABillingMember(t *testing.T) {
	env := testhelper.Setup(t)
	nell := env.SiteActor(t, fixtures.TidewaterInviteeNellEmail)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationTidewaterBillingNellToken}

	err := nell.SitePublicInvitationsAccept(t.Context(), &siteapi.SiteAcceptInvitationInput{}, params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []int64{fixtures.TidewaterBillingCalID, fixtures.TidewaterInviteeNellID}, holders[orgrole.BillingMember])
}

// Pia has a role in Acme's Organization and no Workspace: she is asked to name no Organization.
func TestSiteFirstOrganizationGetAsksABillingMemberNothing(t *testing.T) {
	env := testhelper.Setup(t)
	pia := env.SiteActor(t, fixtures.ProviderOnlyPiaEmail)

	offer, err := pia.SiteFirstOrganizationGet(t.Context())

	require.NoError(t, err)
	assert.Equal(t, &siteapi.SiteFirstOrganizationResource{}, offer)
}

func TestABillingMemberReachesNoWorkspaceOfTheOrganization(t *testing.T) {
	env := testhelper.Setup(t)
	bo := env.SiteActor(t, fixtures.HarborBillingBoEmail)
	params := siteapi.SiteInvitationsListParams{WorkspaceID: eid(fixtures.HarborBakeryID)}

	_, err := bo.SiteInvitationsList(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Odo was the Billing member of Reed, whose deletion ended his role.
func TestSiteOrganizationsCreateAccountLinkTokenFindsNoDeletedOrganizationForItsBillingMember(t *testing.T) {
	env := accountLinkEnv(t)
	odo := env.SiteActor(t, fixtures.ReedFormerBillingOdoEmail)
	params := siteapi.SiteOrganizationsCreateAccountLinkTokenParams{OrganizationID: eid(fixtures.ReedOrganizationID)}

	_, err := odo.SiteOrganizationsCreateAccountLinkToken(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestSiteOrganizationBillingMembersDeleteTakesTheRole(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationBillingMembersDeleteParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(fixtures.HarborBillingBoID)}

	err := nadia.SiteOrganizationBillingMembersDelete(t.Context(), params)

	require.NoError(t, err)
	holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, map[orgrole.Role][]int64{orgrole.Owner: {fixtures.HarborOrgOwnerNadiaID}}, holders)
	record := organizationActions(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_remove by Nadia Okafor"}, record)
}

// A person of the Organization with another role, or with none, is no Billing member to remove.
func TestSiteOrganizationBillingMembersDeleteFindsBillingMembersAlone(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	for name, userID := range map[string]int64{
		"a member with no role": fixtures.HarborDevonID,
		"an Organization Owner": fixtures.HarborOrgOwnerNadiaID,
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SiteOrganizationBillingMembersDeleteParams{OrganizationID: eid(fixtures.HarborOrganizationID), UserID: eid(userID)}

			err := nadia.SiteOrganizationBillingMembersDelete(t.Context(), params)

			testhelper.SiteRefusal(t, err, http.StatusNotFound)
			holders := organizationRoleHolders(t, env, fixtures.HarborOrganizationID)
			assert.Equal(t, harborRoles, holders)
		})
	}
}

func TestSiteOrganizationPeopleListShowsAPendingBillingInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationPeopleListParams{
		OrganizationID: eid(fixtures.TidewaterOrganizationID), Search: siteapi.NewOptString(fixtures.InvitationTidewaterBillingEmail),
	}

	page, err := ivy.SiteOrganizationPeopleList(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteOrganizationPerson{{
		Email: fixtures.InvitationTidewaterBillingEmail, Name: siteapi.NilString{Null: true}, UserID: siteapi.NilEntityID{Null: true},
		OrganizationRole: siteapi.NilOrganizationRole{Null: true},
		Memberships:      []siteapi.SiteOrganizationPersonMembership{}, Invitations: []siteapi.SiteOrganizationPersonInvitation{},
		BillingInvitationID: siteapi.NewNilEntityID(eid(fixtures.InvitationTidewaterBillingID)),
	}}, page.Items)
}

func TestSiteOrganizationInvitationsResendRenewsABillingInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), InvitationID: eid(fixtures.InvitationTidewaterBillingID)}

	resent, err := ivy.SiteOrganizationInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.InvitationTidewaterBillingID), resent.ID)
	link := path.Base(resent.InviteURL)
	renewed := storedInvitation(t, env, fixtures.InvitationTidewaterBillingID)
	assert.Equal(t, credentials.HashSecret(link), renewed.TokenHash)
	assert.Equal(t, new(orgrole.BillingMember), renewed.OrganizationRole)
	record := organizationActions(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_invite by Ivy Calloway"}, record)
}

func TestSiteOrganizationInvitationsDeleteRevokesABillingInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsDeleteParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), InvitationID: eid(fixtures.InvitationTidewaterBillingID)}

	err := ivy.SiteOrganizationInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, lo.Without(tidewaterInvitations, fixtures.InvitationTidewaterBillingID), pending)
	record := organizationActions(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_invite_revoke by Ivy Calloway"}, record)
}

func TestSiteUserDeleteMeOfABillingMemberIsRecordedAsTheirRemoval(t *testing.T) {
	env := testhelper.Setup(t)
	bo := env.SiteActorProven(t, fixtures.HarborBillingBoEmail)

	_, err := bo.SiteUserDeleteMe(t.Context())

	require.NoError(t, err)
	record := organizationActions(t, env, fixtures.HarborOrganizationID)
	assert.Equal(t, []string{"organization.billing_member_remove by Bo Ledger"}, record)
	exists := userExists(t, env, fixtures.HarborBillingBoEmail)
	assert.False(t, exists)
}

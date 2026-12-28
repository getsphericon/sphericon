package site_test

import (
	"net/http"
	"path"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/infra/postgres"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const accountant = "accountant@example.com"

func inviteBilling(t *testing.T, env *testhelper.TestEnv, as, email string) (*siteapi.SiteCreateOrganizationBillingMemberResponse, error) {
	t.Helper()
	// test writes: inviting a Billing member is the operation under test
	return env.SiteActor(t, as).SiteOrganizationBillingMembersCreate(t.Context(),
		&siteapi.SiteCreateOrganizationBillingMemberInput{Email: siteapi.SiteInvitationAddress(email)},
		siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: harborOrganization})
}

// invitedToBilling invites email as Nadia does and answers the Invitation and its link's token.
func invitedToBilling(t *testing.T, env *testhelper.TestEnv, email string) (id siteapi.EntityID, token string) {
	t.Helper()
	res, err := inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, email)
	require.NoError(t, err)
	issued, ok := res.Invitation.Get()
	require.True(t, ok, "an address outside the Organization is invited")
	return issued.ID, path.Base(issued.InviteURL)
}

func removeBilling(t *testing.T, env *testhelper.TestEnv, userID int64) error {
	t.Helper()
	// test writes: removing a Billing member is the operation under test
	return env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationBillingMembersDelete(t.Context(),
		siteapi.SiteOrganizationBillingMembersDeleteParams{OrganizationID: harborOrganization, UserID: testhelper.EID[siteapi.EntityID](userID)})
}

// billingLog is what the Organization audit log of Harbor holds about Billing members.
func billingLog(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	entries := env.OrganizationAuditEntries(t, fixtures.HarborOrganizationID,
		organizationaudit.ActionBillingMemberInvite, organizationaudit.ActionBillingMemberInviteRevoke,
		organizationaudit.ActionBillingMemberAdd, organizationaudit.ActionBillingMemberRemove)
	return lo.Map(entries, func(e *ent.OrganizationAuditEntry, _ int) string {
		return e.Action + " by " + lo.FromPtr(e.ActorName)
	})
}

// organizationRolesOf is the roles the signed-in person's own answer lists.
func organizationRolesOf(t *testing.T, env *testhelper.TestEnv, email string) []string {
	t.Helper()
	me, err := env.SiteActor(t, email).SiteUserGetMe(t.Context())
	require.NoError(t, err)
	return lo.Map(me.Organizations, func(o siteapi.SiteUserOrganization, _ int) string { return o.Name + ": " + string(o.Role) })
}

func billingPerson(t *testing.T, env *testhelper.TestEnv, email string) (siteapi.SiteOrganizationPerson, bool) {
	t.Helper()
	page, err := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail).SiteOrganizationPeopleList(t.Context(),
		siteapi.SiteOrganizationPeopleListParams{OrganizationID: harborOrganization, Search: siteapi.NewOptString(email)})
	require.NoError(t, err)
	return lo.Find(page.Items, func(p siteapi.SiteOrganizationPerson) bool { return string(p.Email) == email })
}

func billingLookup(t *testing.T, env *testhelper.TestEnv, token string) (*siteapi.SiteInvitationLookupResult, error) {
	t.Helper()
	return env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
}

func TestAnInvitedAddressSignsUpAsABillingMemberAndIsAskedForNoOrganization(t *testing.T) {
	env := testhelper.Setup(t)

	_, token := invitedToBilling(t, env, accountant)

	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{accountant}, recipients)
	assert.Contains(t, mail[0].Text, "Billing member")
	found, err := billingLookup(t, env, token)
	require.NoError(t, err)
	assert.Empty(t, found.Workspaces)
	assert.Equal(t, siteapi.NewNilString("Harbor Agency"), found.BillingOrganizationName)

	setUpFrom(t, env, token)

	roles := organizationRolesOf(t, env, accountant)
	assert.Equal(t, []string{"Harbor Agency: billing_member"}, roles)
	workspaces := rolesOf(t, env, accountant)
	assert.Empty(t, workspaces)
	// Each sign-in is a new session: neither asks for an Organization.
	askedNothing(t, env.SiteActor(t, accountant))
	askedNothing(t, env.SiteActor(t, accountant))
	log := billingLog(t, env)
	assert.Equal(t, []string{
		"organization.billing_member_invite by " + fixtures.HarborOrgOwnerNadiaName,
		"organization.billing_member_add by Ada Lovelace",
	}, log)
}

func TestABillingMemberOpensBillingAndNothingElse(t *testing.T) {
	env := accountLinkEnv(t)
	bo := env.SiteActor(t, fixtures.HarborBillingBoEmail)

	_, err := mintAccountLink(t, env, fixtures.HarborBillingBoEmail, fixtures.HarborOrganizationID)
	require.NoError(t, err)

	_, err = bo.SiteOrganizationsGet(t.Context(), siteapi.SiteOrganizationsGetParams{OrganizationID: harborOrganization})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = bo.SiteOrganizationPeopleList(t.Context(), siteapi.SiteOrganizationPeopleListParams{OrganizationID: harborOrganization})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = bo.SiteOrganizationWorkspacesList(t.Context(), siteapi.SiteOrganizationWorkspacesListParams{OrganizationID: harborOrganization})
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = inviteBilling(t, env, fixtures.HarborBillingBoEmail, accountant)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	_, err = bo.SiteInvitationsList(t.Context(), siteapi.SiteInvitationsListParams{WorkspaceID: harborBakery})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestAMemberOfAWorkspaceGetsTheRoleAtOnceAndKeepsTheirMembership(t *testing.T) {
	env := testhelper.Setup(t)
	before := rolesOf(t, env, fixtures.HarborTessEmail)
	rolesBefore := organizationRolesOf(t, env, fixtures.HarborTessEmail)

	res, err := inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborTessEmail)

	require.NoError(t, err)
	assert.True(t, res.Invitation.Null)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
	after := rolesOf(t, env, fixtures.HarborTessEmail)
	assert.Equal(t, before, after)
	rolesAfter := organizationRolesOf(t, env, fixtures.HarborTessEmail)
	assert.ElementsMatch(t, append(rolesBefore, "Harbor Agency: billing_member"), rolesAfter)

	// Asked again, nothing changes and nothing more is recorded.
	_, err = inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborTessEmail)
	require.NoError(t, err)
	log := billingLog(t, env)
	assert.Equal(t, []string{"organization.billing_member_add by " + fixtures.HarborOrgOwnerNadiaName}, log)
}

func TestAnOrganizationOwnerIsMadeNoBillingMember(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborOrgOwnerNadiaEmail)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	roles := organizationRolesOf(t, env, fixtures.HarborOrgOwnerNadiaEmail)
	assert.Equal(t, []string{"Harbor Agency: owner"}, roles)
	log := billingLog(t, env)
	assert.Empty(t, log)
}

func TestARemovedBillingMemberFindsNoBilling(t *testing.T) {
	env := accountLinkEnv(t)

	err := removeBilling(t, env, fixtures.HarborBillingBoID)
	require.NoError(t, err)

	_, err = mintAccountLink(t, env, fixtures.HarborBillingBoEmail, fixtures.HarborOrganizationID)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	err = removeBilling(t, env, fixtures.HarborBillingBoID)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	log := billingLog(t, env)
	assert.Equal(t, []string{"organization.billing_member_remove by " + fixtures.HarborOrgOwnerNadiaName}, log)
}

func TestAPendingBillingInvitationIsListedRenewedAndRevokedLikeAnyOther(t *testing.T) {
	env := testhelper.Setup(t)
	id, first := invitedToBilling(t, env, accountant)
	person, listed := billingPerson(t, env, accountant)
	require.True(t, listed)
	assert.Equal(t, siteapi.NewNilEntityID(id), person.BillingInvitationID)
	assert.Empty(t, person.Invitations)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	res, err := nadia.SiteOrganizationInvitationsResend(t.Context(), siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: harborOrganization, InvitationID: id})
	require.NoError(t, err)
	_, err = billingLookup(t, env, first)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	second := path.Base(res.InviteURL)
	_, err = billingLookup(t, env, second)
	require.NoError(t, err)

	err = nadia.SiteOrganizationInvitationsDelete(t.Context(), siteapi.SiteOrganizationInvitationsDeleteParams{OrganizationID: harborOrganization, InvitationID: id})
	require.NoError(t, err)
	_, err = billingLookup(t, env, second)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	_, listed = billingPerson(t, env, accountant)
	assert.False(t, listed)
	log := billingLog(t, env)
	by := " by " + fixtures.HarborOrgOwnerNadiaName
	assert.Equal(t, []string{
		"organization.billing_member_invite" + by,
		"organization.billing_member_invite" + by,
		"organization.billing_member_invite_revoke" + by,
	}, log)
}

func TestInvitingTheSameAddressAgainRenewsTheOneInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	id, _ := invitedToBilling(t, env, accountant)

	again, _ := invitedToBilling(t, env, accountant)

	assert.Equal(t, id, again)
}

func TestABillingInvitationCountsAgainstTheDailyLimit(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 1 }))
	invitedToBilling(t, env, accountant)

	_, err := inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, "other@example.com")

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	// Somebody in the Organization is mailed nothing, so is counted nowhere.
	_, err = inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborTessEmail)
	require.NoError(t, err)
}

func TestAVerifiedUserOutsideTheOrganizationAcceptsWithTheirOwnSession(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := invitedToBilling(t, env, fixtures.OwnerJohnEmail)

	err := acceptInvitation(t, env.SiteActor(t, fixtures.OwnerJohnEmail), token, &siteapi.SiteAcceptInvitationInput{})

	require.NoError(t, err)
	roles := organizationRolesOf(t, env, fixtures.OwnerJohnEmail)
	assert.Contains(t, roles, "Harbor Agency: billing_member")
}

func TestTheBillingInvitationEndsWithItsAuthorsOwnership(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := invitedToBilling(t, env, accountant)

	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	err := appoint(t, nadia, fixtures.HarborDevonID)
	require.NoError(t, err)

	err = removeOwner(t, nadia, fixtures.HarborOrgOwnerNadiaID)
	require.NoError(t, err)

	_, err = billingLookup(t, env, token)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	log := billingLog(t, env)
	assert.Contains(t, log, "organization.billing_member_invite_revoke by ")
}

func TestDeactivatingAMemberEverywhereEndsTheirBillingRoleToo(t *testing.T) {
	env := testhelper.Setup(t)
	_, err := inviteBilling(t, env, fixtures.HarborOrgOwnerNadiaEmail, fixtures.HarborTessEmail)
	require.NoError(t, err)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	preview, err := previewDeactivation(t, nadia, harborOrganization, fixtures.HarborTessID)
	require.NoError(t, err)
	assert.True(t, preview.EndsBillingRole)
	assert.NotEmpty(t, preview.Loses)
	err = deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborTessID)
	require.NoError(t, err)

	left := organizationRolesOf(t, env, fixtures.HarborTessEmail)
	assert.NotContains(t, left, "Harbor Agency: billing_member")
	person, listed := billingPerson(t, env, fixtures.HarborTessEmail)
	require.True(t, listed)
	assert.True(t, person.OrganizationRole.Null)
	log := billingLog(t, env)
	by := " by " + fixtures.HarborOrgOwnerNadiaName
	assert.Equal(t, []string{"organization.billing_member_add" + by, "organization.billing_member_remove" + by}, log)
}

func TestDeactivatingABillingMemberWithNoWorkspaceEverywhereEndsTheRole(t *testing.T) {
	env := testhelper.Setup(t)

	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	err := deactivateEverywhere(t, nadia, harborOrganization, fixtures.HarborBillingBoID)
	require.NoError(t, err)

	left := organizationRolesOf(t, env, fixtures.HarborBillingBoEmail)
	assert.Empty(t, left)
}

func TestABillingMemberWhoDeletesThemselfIsRecordedAsRemoved(t *testing.T) {
	env := testhelper.Setup(t)

	_, err := env.SiteActorProven(t, fixtures.HarborBillingBoEmail).SiteUserDeleteMe(t.Context())
	require.NoError(t, err)

	log := billingLog(t, env)
	assert.Equal(t, []string{"organization.billing_member_remove by " + fixtures.HarborBillingBoName}, log)
}

func TestAnAppointmentAndABillingInviteAtOnceLeaveAnOrganizationOwner(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	errs := env.QueueBehindKey(t, postgres.OrganizationOwnersKey(fixtures.HarborOrganizationID),
		testhelper.Writer{Name: "appoint", Run: func() error { return appoint(t, nadia, fixtures.HarborTessID) }},
		testhelper.Writer{Name: "invite", Run: func() error {
			// test writes: inviting a Billing member is the operation under test
			_, err := nadia.SiteOrganizationBillingMembersCreate(t.Context(),
				&siteapi.SiteCreateOrganizationBillingMemberInput{Email: siteapi.SiteInvitationAddress(fixtures.HarborTessEmail)},
				siteapi.SiteOrganizationBillingMembersCreateParams{OrganizationID: harborOrganization})
			return err
		}},
	)

	require.NoError(t, errs["appoint"])
	testhelper.SiteRefusal(t, errs["invite"], http.StatusConflict)
}

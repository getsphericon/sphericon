package site_test

import (
	"net/http"
	"path"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
)

var (
	harborBakery  = testhelper.EID[siteapi.EntityID](fixtures.HarborBakeryID)
	harborCycles  = testhelper.EID[siteapi.EntityID](fixtures.HarborCyclesID)
	harborDental  = testhelper.EID[siteapi.EntityID](fixtures.HarborDentalID)
	harborFlorist = testhelper.EID[siteapi.EntityID](fixtures.HarborFloristID)
)

func into(workspace siteapi.EntityID, role siteapi.SiteInvitableRole) siteapi.SiteOrganizationInvitationWorkspace {
	return siteapi.SiteOrganizationInvitationWorkspace{WorkspaceID: workspace, Role: role}
}

// threeOfHarbor is Bakery as a member, Cycles as an admin and Dental as a member.
func threeOfHarbor() []siteapi.SiteOrganizationInvitationWorkspace {
	return []siteapi.SiteOrganizationInvitationWorkspace{
		into(harborBakery, siteapi.SiteInvitableRoleMember),
		into(harborCycles, siteapi.SiteInvitableRoleAdmin),
		into(harborDental, siteapi.SiteInvitableRoleMember),
	}
}

func inviteFromHarbor(t *testing.T, c *siteapi.Client, places []siteapi.SiteOrganizationInvitationWorkspace, emails ...siteapi.SiteInvitationAddress) (*siteapi.SiteCreateOrganizationInvitationsResponse, error) {
	t.Helper()
	// test writes: inviting from the Organization is the operation under test
	return c.SiteOrganizationInvitationsCreate(t.Context(),
		&siteapi.SiteCreateOrganizationInvitationInput{Emails: emails, Workspaces: places},
		siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: harborOrganization})
}

// invitedByNadia is the accept token of one Invitation Nadia sends email into workspaces.
func invitedByNadia(t *testing.T, env *testhelper.TestEnv, email siteapi.SiteInvitationAddress, places []siteapi.SiteOrganizationInvitationWorkspace) (id siteapi.EntityID, token string) {
	t.Helper()
	res, err := inviteFromHarbor(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), places, email)
	require.NoError(t, err)
	issued := res.Invitations[0]
	return issued.ID, path.Base(res.Invitations[0].InviteURL)
}

func setUpFrom(t *testing.T, env *testhelper.TestEnv, token string) {
	t.Helper()
	err := acceptInvitation(t, env.SiteAnonymous(t), token, &siteapi.SiteAcceptInvitationInput{
		Name: siteapi.NewOptUserName("Ada Lovelace"), Password: siteapi.NewOptString(formPassword),
		SignupItems: testhelper.RequiredSignupAnswers(),
	})
	require.NoError(t, err)
}

// offeredBy is what the accept page of token shows.
func offeredBy(t *testing.T, env *testhelper.TestEnv, token string) []siteapi.SiteInvitationLookupWorkspace {
	t.Helper()
	found, err := env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
	require.NoError(t, err)
	return found.Workspaces
}

// rolesOf is the Workspaces and Roles the signed-in person has, in the order of their list.
func rolesOf(t *testing.T, env *testhelper.TestEnv, email string) []string {
	t.Helper()
	list, err := env.SiteActor(t, email).SiteWorkspacesList(t.Context())
	require.NoError(t, err)
	return lo.Map(list, func(w siteapi.SiteWorkspaceResource, _ int) string { return w.Name + ": " + string(w.Role) })
}

// issuedTo is the addresses the invite gave a link for.
func issuedTo(res *siteapi.SiteCreateOrganizationInvitationsResponse) []string {
	return lo.Map(res.Invitations, func(i siteapi.SiteIssuedOrganizationInvitation, _ int) string { return string(i.Email) })
}

// auditedOn is the targets of the Workspace's Audit entries of action.
func auditedOn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) []string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID, action)
	return auditTargetIDs(entries)
}

func harborTeam(t *testing.T, env *testhelper.TestEnv, workspace siteapi.EntityID, as string) []siteapi.SiteInvitationResource {
	t.Helper()
	list, err := env.SiteActor(t, as).SiteInvitationsList(t.Context(), siteapi.SiteInvitationsListParams{WorkspaceID: workspace})
	require.NoError(t, err)
	return list
}

func invitationTo(t *testing.T, env *testhelper.TestEnv, workspace siteapi.EntityID, email string) (siteapi.SiteInvitationResource, bool) {
	t.Helper()
	return lo.Find(harborTeam(t, env, workspace, fixtures.HarborWorkspaceOwnerWesEmail),
		func(i siteapi.SiteInvitationResource) bool { return string(i.Email) == email })
}

func TestOneInvitationAdmitsToThreeWorkspacesByOneEmail(t *testing.T) {
	env := testhelper.Setup(t)

	id, token := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())

	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{"ada@example.com"}, recipients)
	for _, part := range []string{"Harbor Bakery, as member", "Harbor Cycles, as admin", "Harbor Dental, as member"} {
		assert.Contains(t, mail[0].Text, part)
	}
	offered := offeredBy(t, env, token)
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{
		{Name: "Harbor Bakery", Role: siteapi.SiteInvitableRoleMember},
		{Name: "Harbor Cycles", Role: siteapi.SiteInvitableRoleAdmin},
		{Name: "Harbor Dental", Role: siteapi.SiteInvitableRoleMember},
	}, offered)

	setUpFrom(t, env, token)

	roles := rolesOf(t, env, "ada@example.com")
	assert.Equal(t, []string{"Harbor Bakery: member", "Harbor Cycles: admin", "Harbor Dental: member"}, roles)
	// They land in one of them and are asked for no Organization.
	askedNothing(t, env.SiteActor(t, "ada@example.com"))
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID} {
		created := auditedOn(t, env, ws, auditaction.InvitationCreate)
		assert.Equal(t, []string{string(id)}, created)
		accepted := auditedOn(t, env, ws, auditaction.InvitationAccept)
		assert.Equal(t, []string{string(id)}, accepted)
		verified := env.AuditEntries(t, ws, auditaction.UserEmailVerify)
		assert.NotEmpty(t, verified)
	}
}

func TestAWorkspaceTheAddressIsAMemberOfIsSkippedAndNamed(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := invitedByNadia(t, env, "ada@example.com", []siteapi.SiteOrganizationInvitationWorkspace{into(harborBakery, siteapi.SiteInvitableRoleMember)})
	setUpFrom(t, env, token)

	res, err := inviteFromHarbor(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), threeOfHarbor(), "ada@example.com")

	require.NoError(t, err)
	assert.Equal(t, []siteapi.SiteSkippedOrganizationInvitation{{
		Email: "ada@example.com", WorkspaceID: harborBakery, WorkspaceName: "Harbor Bakery", Reason: siteapi.SiteInvitationSkipReasonAlreadyMember,
	}}, res.Skipped)
	addresses := issuedTo(res)
	require.Equal(t, []string{"ada@example.com"}, addresses)
	offered := offeredBy(t, env, path.Base(res.Invitations[0].InviteURL))
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{
		{Name: "Harbor Cycles", Role: siteapi.SiteInvitableRoleAdmin},
		{Name: "Harbor Dental", Role: siteapi.SiteInvitableRoleMember},
	}, offered)
}

func TestAWorkspaceSuspendedSinceIsLeftOutAndTheRestAreGiven(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())
	suspend(t, env, fixtures.HarborCyclesID)

	offered := offeredBy(t, env, token)
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{
		{Name: "Harbor Bakery", Role: siteapi.SiteInvitableRoleMember},
		{Name: "Harbor Dental", Role: siteapi.SiteInvitableRoleMember},
	}, offered)
	setUpFrom(t, env, token)

	roles := rolesOf(t, env, "ada@example.com")
	assert.Equal(t, []string{"Harbor Bakery: member", "Harbor Dental: member"}, roles)
	accepted := env.AuditEntries(t, fixtures.HarborCyclesID, auditaction.InvitationAccept)
	assert.Empty(t, accepted)
}

// Tess owns Harbor Dental and is no Organization Owner.
func TestAWorkspacesOwnerSeesTheirOwnWorkspaceAloneAndWithdrawsIt(t *testing.T) {
	env := testhelper.Setup(t)
	id, token := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())
	tess := env.SiteActor(t, fixtures.HarborTessEmail)
	seen, ok := lo.Find(harborTeam(t, env, harborDental, fixtures.HarborTessEmail), func(i siteapi.SiteInvitationResource) bool { return i.ID == id })
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteInvitableRoleMember, seen.Role)
	assert.True(t, seen.ByOrganization)

	// The link would admit to the other Workspaces, so a team does not renew it.
	_, err := tess.SiteInvitationsResend(t.Context(), siteapi.SiteInvitationsResendParams{WorkspaceID: harborDental, InvitationID: id})
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	require.NoError(t, tess.SiteInvitationsDelete(t.Context(), siteapi.SiteInvitationsDeleteParams{WorkspaceID: harborDental, InvitationID: id}))

	withdrawn := auditedOn(t, env, fixtures.HarborDentalID, auditaction.InvitationRevoke)
	assert.Equal(t, []string{string(id)}, withdrawn)
	elsewhere := env.AuditEntries(t, fixtures.HarborBakeryID, auditaction.InvitationRevoke)
	assert.Empty(t, elsewhere)
	setUpFrom(t, env, token)
	roles := rolesOf(t, env, "ada@example.com")
	assert.Equal(t, []string{"Harbor Bakery: member", "Harbor Cycles: admin"}, roles)
}

func TestTheLastWorkspaceWithdrawnEndsTheInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	id, token := invitedByNadia(t, env, "ada@example.com", []siteapi.SiteOrganizationInvitationWorkspace{into(harborDental, siteapi.SiteInvitableRoleMember)})

	err := env.SiteActor(t, fixtures.HarborTessEmail).SiteInvitationsDelete(t.Context(), siteapi.SiteInvitationsDeleteParams{WorkspaceID: harborDental, InvitationID: id})
	require.NoError(t, err)

	_, err = env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func TestTheInvitationEndsWhenItsAuthorStopsBeingAnOrganizationOwner(t *testing.T) {
	for name, lose := range map[string]func(t *testing.T, env *testhelper.TestEnv) error{
		"by handing the Organization over": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			return handOver(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), fixtures.HarborTessID)
		},
		"by deleting their account": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			// test writes: a second Organization Owner, without whom the deletion is refused
			env.AddOrganizationOwner(t, fixtures.HarborBakeryID, fixtures.HarborTessID)
			// test writes: the deletion is the operation under test
			_, err := env.SiteActorProven(t, fixtures.HarborOrgOwnerNadiaEmail).SiteUserDeleteMe(t.Context())
			return err
		},
		"by being removed as an Organization Owner": func(t *testing.T, env *testhelper.TestEnv) error {
			t.Helper()
			// test writes: a second Organization Owner, without whom the removal is refused
			env.AddOrganizationOwner(t, fixtures.HarborBakeryID, fixtures.HarborTessID)
			return removeOwner(t, env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail), fixtures.HarborOrgOwnerNadiaID)
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			id, token := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())

			err := lose(t, env)
			require.NoError(t, err)

			_, lookupErr := env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
			testhelper.SiteRefusal(t, lookupErr, http.StatusNotFound)
			_, listed := invitationTo(t, env, harborBakery, "ada@example.com")
			assert.False(t, listed)
			revoked := auditedOn(t, env, fixtures.HarborCyclesID, auditaction.InvitationRevoke)
			assert.Equal(t, []string{string(id)}, revoked)
		})
	}
}

func TestAnAddressCountsOnceAgainstTheDailyLimitHoweverManyWorkspacesItNames(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	_, err := inviteFromHarbor(t, nadia, threeOfHarbor(), "one@example.com", "two@example.com")
	require.NoError(t, err)
	_, err = inviteFromHarbor(t, nadia, threeOfHarbor(), "three@example.com")

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestAnOrganizationOwnerResendsAndRevokesAnInvitationAsAWhole(t *testing.T) {
	env := testhelper.Setup(t)
	id, first := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	resent, err := nadia.SiteOrganizationInvitationsResend(t.Context(), siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: harborOrganization, InvitationID: id})

	require.NoError(t, err)
	assert.Equal(t, id, resent.ID)
	link := path.Base(resent.InviteURL)
	offered := offeredBy(t, env, link)
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{
		{Name: "Harbor Bakery", Role: siteapi.SiteInvitableRoleMember},
		{Name: "Harbor Cycles", Role: siteapi.SiteInvitableRoleAdmin},
		{Name: "Harbor Dental", Role: siteapi.SiteInvitableRoleMember},
	}, offered)
	_, err = env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: first})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	err = nadia.SiteOrganizationInvitationsDelete(t.Context(), siteapi.SiteOrganizationInvitationsDeleteParams{OrganizationID: harborOrganization, InvitationID: id})
	require.NoError(t, err)

	_, err = env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: link})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	for _, ws := range []int64{fixtures.HarborBakeryID, fixtures.HarborCyclesID, fixtures.HarborDentalID} {
		revoked := auditedOn(t, env, ws, auditaction.InvitationRevoke)
		assert.Equal(t, []string{string(id)}, revoked)
	}
}

// An Invitation a Workspace's team sent becomes the Organization's when an Owner of it resends it:
// they hold the new link.
func TestAnOrganizationOwnerResendsATeamsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)

	_, err := nadia.SiteOrganizationInvitationsResend(t.Context(), siteapi.SiteOrganizationInvitationsResendParams{
		OrganizationID: harborOrganization, InvitationID: testhelper.EID[siteapi.EntityID](fixtures.InvitationHarborNewhireID),
	})

	require.NoError(t, err)
	seen, ok := invitationTo(t, env, harborBakery, fixtures.InvitationHarborNewhireEmail)
	require.True(t, ok)
	assert.True(t, seen.ByOrganization)
}

// A second invite from one Workspace's team takes that Workspace out of the Organization's, so the
// link the team is given admits there alone.
func TestATeamsInviteTakesItsWorkspaceOutOfTheOrganizationsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())

	res, err := env.SiteActor(t, fixtures.HarborTessEmail).SiteInvitationsCreate(t.Context(),
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"ada@example.com"}, Role: siteapi.SiteInvitableRoleAdmin},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: harborDental})

	require.NoError(t, err)
	issued := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) string { return string(i.Resource.Email) })
	require.Equal(t, []string{"ada@example.com"}, issued)
	ofTheTeam := offeredBy(t, env, path.Base(res.Invitations[0].InviteURL))
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{{Name: "Harbor Dental", Role: siteapi.SiteInvitableRoleAdmin}}, ofTheTeam)
	ofTheOrganization := offeredBy(t, env, token)
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{
		{Name: "Harbor Bakery", Role: siteapi.SiteInvitableRoleMember},
		{Name: "Harbor Cycles", Role: siteapi.SiteInvitableRoleAdmin},
	}, ofTheOrganization)
}

func TestAnInviteFromTheOrganizationNamesItsLiveWorkspacesAlone(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	suspend(t, env, fixtures.HarborCyclesID)

	for name, c := range map[string]struct {
		workspace siteapi.EntityID
		status    int
	}{
		"of another Organization": {testhelper.EID[siteapi.EntityID](fixtures.AcmeID), http.StatusNotFound},
		"deleted":                 {harborFlorist, http.StatusConflict},
		"suspended":               {harborCycles, http.StatusConflict},
	} {
		_, err := inviteFromHarbor(t, nadia, []siteapi.SiteOrganizationInvitationWorkspace{into(c.workspace, siteapi.SiteInvitableRoleMember)}, "ada@example.com")
		assert.NotPanics(t, func() { testhelper.SiteRefusal(t, err, c.status) }, name)
	}
	// The suspension mails the Workspace's Owner; nothing is sent to the address.
	for _, message := range env.SystemMail.Messages() {
		assert.NotEqual(t, "ada@example.com", message.To)
	}

	_, err := inviteFromHarbor(t, env.SiteActor(t, fixtures.HarborTessEmail), threeOfHarbor(), "ada@example.com")
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// The release before this one wrote its Invitations with one Workspace and Role on the row, and its
// links work after the Upgrade.
func TestAnInvitationOfThePreviousReleaseIsStillListedAndAccepted(t *testing.T) {
	env := testhelper.Setup(t)
	email := fixtures.InvitationAcmePreviousReleaseEmail
	listed, ok := lo.Find(harborTeam(t, env, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), fixtures.OwnerJohnEmail),
		func(i siteapi.SiteInvitationResource) bool { return string(i.Email) == email })
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteInvitableRoleAdmin, listed.Role)

	setUpFrom(t, env, fixtures.InvitationAcmePreviousReleaseToken)

	roles := rolesOf(t, env, email)
	assert.Equal(t, []string{"Acme: admin"}, roles)
}

func TestAnInvitationOfThePreviousReleaseIsRenewedAndRevoked(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsResendParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: testhelper.EID[siteapi.EntityID](fixtures.InvitationAcmePreviousReleaseID),
	}

	resent, err := owner.SiteInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, params.InvitationID, resent.Resource.ID)
	assert.Contains(t, resent.InviteURL, "/invitations/")
	token := path.Base(resent.InviteURL)
	offered := offeredBy(t, env, token)
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{{Name: "Acme", Role: siteapi.SiteInvitableRoleAdmin}}, offered)
	err = owner.SiteInvitationsDelete(t.Context(), siteapi.SiteInvitationsDeleteParams(params))
	require.NoError(t, err)
	_, err = env.SiteAnonymous(t).SitePublicInvitationsLookup(t.Context(), siteapi.SitePublicInvitationsLookupParams{Token: token})
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

// Erasing one of the Workspaces takes its part of the Invitation alone.
func TestAnInvitationOutlivesTheErasureOfOneOfItsWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	_, token := invitedByNadia(t, env, "ada@example.com", threeOfHarbor())
	deleteWorkspace(t, env.SiteActor(t, fixtures.HarborWorkspaceOwnerWesEmail), fixtures.HarborCyclesID)
	later := func() time.Time { return time.Now().Add(testhelper.DeletionWindow + time.Hour) }
	erase := newErase(env, later)

	// test writes: the erase of the deleted Workspace is the operation under test
	_, err := erase.EraseDue(t.Context())

	require.NoError(t, err)
	cycles := env.DB.Workspace.GetX(t.Context(), fixtures.HarborCyclesID)
	require.NotNil(t, cycles.ErasedAt)
	offered := offeredBy(t, env, token)
	assert.Equal(t, []siteapi.SiteInvitationLookupWorkspace{
		{Name: "Harbor Bakery", Role: siteapi.SiteInvitableRoleMember},
		{Name: "Harbor Dental", Role: siteapi.SiteInvitableRoleMember},
	}, offered)
}

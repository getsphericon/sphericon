package site_test

import (
	"context"
	"net/http"
	"path"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/invitation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/invitations"
	"github.com/getsphericon/sphericon/internal/domain/identity/organizationaudit"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/kernel/convert"
	"github.com/getsphericon/sphericon/internal/kernel/credentials"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/invitationsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// storedInvitation is the Invitation id with the Workspaces it admits to.
func storedInvitation(t *testing.T, env *testhelper.TestEnv, id int64) *ent.Invitation {
	t.Helper()
	stored, err := env.Unscoped.Invitation.Query().Where(invitation.ID(id)).WithPlaces().Only(t.Context())
	require.NoError(t, err)
	return stored
}

// invitedPlaces are the Workspaces the Invitation id admits to, with the Role in each.
func invitedPlaces(t *testing.T, env *testhelper.TestEnv, id int64) map[int64]memberrole.Invited {
	t.Helper()
	return lo.SliceToMap(invitations.PlacesOf(storedInvitation(t, env, id)), func(p *ent.InvitationWorkspace) (int64, memberrole.Invited) {
		return p.WorkspaceID, p.Role
	})
}

// pendingInvitationsOf are the ids of the Organization's Invitations nobody has accepted.
func pendingInvitationsOf(t *testing.T, env *testhelper.TestEnv, organizationID int64) []int64 {
	t.Helper()
	ids, err := env.Unscoped.Invitation.Query().
		Where(invitation.OrganizationID(organizationID), invitation.AcceptedAtIsNil()).
		Order(ent.Asc(invitation.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	return ids
}

// tidewaterInvitations are Tidewater's pending Invitations as the fixtures have them.
var tidewaterInvitations = []int64{
	fixtures.InvitationTidewaterThreeID, fixtures.InvitationTidewaterKilnOnlyID, fixtures.InvitationTidewaterWithSuspendedID,
	fixtures.InvitationTidewaterWithDeletedID, fixtures.InvitationTidewaterCalID, fixtures.InvitationTidewaterBillingID,
	fixtures.InvitationTidewaterBillingNellID, fixtures.InvitationTidewaterMillTeamID,
}

// auditedOn is the targets of the Workspace's Audit entries of action.
func auditedOn(t *testing.T, env *testhelper.TestEnv, workspaceID int64, action auditaction.Action) []string {
	t.Helper()
	entries := env.AuditEntries(t, workspaceID, action)
	return auditTargetIDs(entries)
}

func TestSiteOrganizationInvitationsCreateInvitesIntoThreeWorkspacesByOneEmail(t *testing.T) {
	env := testhelper.Setup(t)
	nadia := env.SiteActor(t, fixtures.HarborOrgOwnerNadiaEmail)
	params := siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: eid(fixtures.HarborOrganizationID)}
	form := fakeOrganizationInvitationForm(gofakeit.New(1), fixtures.HarborBakeryID)
	form.Emails = []siteapi.SiteInvitationAddress{"ada@example.com"}
	form.Workspaces = []siteapi.SiteOrganizationInvitationWorkspace{
		{WorkspaceID: eid(fixtures.HarborBakeryID), Role: siteapi.SiteInvitableRoleMember},
		{WorkspaceID: eid(fixtures.HarborCyclesID), Role: siteapi.SiteInvitableRoleAdmin},
		{WorkspaceID: eid(fixtures.HarborDentalID), Role: siteapi.SiteInvitableRoleMember},
	}

	res, err := nadia.SiteOrganizationInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	addresses := lo.Map(res.Invitations, func(i siteapi.SiteIssuedOrganizationInvitation, _ int) string { return string(i.Email) })
	require.Equal(t, []string{"ada@example.com"}, addresses)
	assert.Empty(t, res.Skipped)
	id := res.Invitations[0].ID
	places := invitedPlaces(t, env, convert.Key(id))
	assert.Equal(t, map[int64]memberrole.Invited{
		fixtures.HarborBakeryID: memberrole.InvitedMember, fixtures.HarborCyclesID: memberrole.InvitedAdmin, fixtures.HarborDentalID: memberrole.InvitedMember,
	}, places)
	inBakery := auditedOn(t, env, fixtures.HarborBakeryID, auditaction.InvitationCreate)
	inCycles := auditedOn(t, env, fixtures.HarborCyclesID, auditaction.InvitationCreate)
	inDental := auditedOn(t, env, fixtures.HarborDentalID, auditaction.InvitationCreate)
	assert.Equal(t, [][]string{{string(id)}, {string(id)}, {string(id)}}, [][]string{inBakery, inCycles, inDental})
	mail := env.SystemMail.Messages()
	recipients := lo.Map(mail, func(m messaging.EmailMessage, _ int) string { return m.To })
	require.Equal(t, []string{"ada@example.com"}, recipients)
	assert.Contains(t, mail[0].Text, "Harbor Bakery, as member")
	assert.Contains(t, mail[0].Text, "Harbor Cycles, as admin")
	assert.Contains(t, mail[0].Text, "Harbor Dental, as member")
	assert.Contains(t, mail[0].Text, res.Invitations[0].InviteURL)
}

// Joy is a member of Mill and Liv is Deactivated there: each is invited to the rest.
func TestSiteOrganizationInvitationsCreateSkipsAWorkspaceTheAddressIsAMemberOf(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	for name, tc := range map[string]struct {
		email  string
		reason siteapi.SiteInvitationSkipReason
	}{
		"with access": {fixtures.TidewaterMemberJoyEmail, siteapi.SiteInvitationSkipReasonAlreadyMember},
		"Deactivated": {fixtures.TidewaterFormerLivEmail, siteapi.SiteInvitationSkipReasonDeactivatedMember},
	} {
		t.Run(name, func(t *testing.T) {
			form := fakeOrganizationInvitationForm(gofakeit.New(1), fixtures.TidewaterMillID)
			form.Emails = []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(tc.email)}
			form.Workspaces = append(form.Workspaces,
				siteapi.SiteOrganizationInvitationWorkspace{WorkspaceID: eid(fixtures.TidewaterForgeID), Role: siteapi.SiteInvitableRoleAdmin},
				siteapi.SiteOrganizationInvitationWorkspace{WorkspaceID: eid(fixtures.TidewaterKilnID), Role: siteapi.SiteInvitableRoleMember})

			res, err := ivy.SiteOrganizationInvitationsCreate(t.Context(), form, params)

			require.NoError(t, err)
			assert.Equal(t, []siteapi.SiteSkippedOrganizationInvitation{{
				Email: siteapi.EmailAddress(tc.email), WorkspaceID: eid(fixtures.TidewaterMillID), WorkspaceName: "Tidewater Mill", Reason: tc.reason,
			}}, res.Skipped)
			addresses := lo.Map(res.Invitations, func(i siteapi.SiteIssuedOrganizationInvitation, _ int) string { return string(i.Email) })
			require.Equal(t, []string{tc.email}, addresses)
			places := invitedPlaces(t, env, convert.Key(res.Invitations[0].ID))
			assert.Equal(t, map[int64]memberrole.Invited{
				fixtures.TidewaterForgeID: memberrole.InvitedAdmin, fixtures.TidewaterKilnID: memberrole.InvitedMember,
			}, places)
		})
	}
}

// Tidewater invited one address in the last 24 hours, which leaves room for one more.
func TestSiteOrganizationInvitationsCreateCountsAnAddressOnceHoweverManyWorkspacesItNames(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeOrganizationInvitationForm(gofakeit.New(1), fixtures.TidewaterMillID)
	form.Emails = []siteapi.SiteInvitationAddress{"one@example.com"}
	form.Workspaces = append(form.Workspaces,
		siteapi.SiteOrganizationInvitationWorkspace{WorkspaceID: eid(fixtures.TidewaterForgeID), Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteOrganizationInvitationWorkspace{WorkspaceID: eid(fixtures.TidewaterKilnID), Role: siteapi.SiteInvitableRoleMember})

	res, err := ivy.SiteOrganizationInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	addresses := lo.Map(res.Invitations, func(i siteapi.SiteIssuedOrganizationInvitation, _ int) string { return string(i.Email) })
	assert.Equal(t, []string{"one@example.com"}, addresses)
	counted := countedAgainst(t, env, fixtures.TidewaterOrganizationID)
	seeded := lo.Map(counted, func(id int64, _ int) bool { return id == fixtures.InvitedAddressTidewaterTodayID })
	assert.Equal(t, []bool{true, false}, seeded, "one new charge beside the one of the fixtures")
}

func TestSiteOrganizationInvitationsCreatePastTheDailyLimitInvitesNobody(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.InvitationsPerOrganizationPerDay = 2 }))
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}
	form := fakeOrganizationInvitationForm(gofakeit.New(1), fixtures.TidewaterMillID)
	form.Emails = []siteapi.SiteInvitationAddress{"one@example.com", "two@example.com"}

	_, err := ivy.SiteOrganizationInvitationsCreate(t.Context(), form, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, tidewaterInvitations, pending)
	mail := env.SystemMail.Messages()
	assert.Empty(t, mail)
}

// Ivy owns the Organization; Abe owns its Workspaces and has no role in it.
func TestSiteOrganizationInvitationsCreateIsRefused(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SiteOrganizationInvitationsCreateParams{OrganizationID: eid(fixtures.TidewaterOrganizationID)}

	for name, tc := range map[string]struct {
		email       string
		workspaceID int64
		status      int
	}{
		"into a Workspace of another Organization": {fixtures.TidewaterOwnerIvyEmail, fixtures.AcmeID, http.StatusNotFound},
		"into a deleted Workspace":                 {fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterWharfID, http.StatusConflict},
		"into a suspended Workspace":               {fixtures.TidewaterOwnerIvyEmail, fixtures.TidewaterQuarryID, http.StatusConflict},
		"to a Workspace's Owner":                   {fixtures.TidewaterManagerAbeEmail, fixtures.TidewaterMillID, http.StatusNotFound},
		"to a Billing member":                      {fixtures.TidewaterBillingCalEmail, fixtures.TidewaterMillID, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.email)
			form := fakeOrganizationInvitationForm(gofakeit.New(1), tc.workspaceID)

			_, err := actor.SiteOrganizationInvitationsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, tc.status)
			pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
			assert.Equal(t, tidewaterInvitations, pending)
			mail := env.SystemMail.Messages()
			assert.Empty(t, mail)
		})
	}
}

// The accept page shows every Workspace of the Invitation that takes a member now: a suspended one is
// left out. The release before this one wrote its Invitations with one Workspace and Role on the row, and
// its links work after the Upgrade.
func TestSitePublicInvitationsLookupShowsTheWorkspacesThatAdmit(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)

	for name, tc := range map[string]struct {
		token string
		want  []siteapi.SiteInvitationLookupWorkspace
	}{
		"three Workspaces": {fixtures.InvitationTidewaterThreeToken, []siteapi.SiteInvitationLookupWorkspace{
			{Name: "Tidewater Mill", Role: siteapi.SiteInvitableRoleMember},
			{Name: "Tidewater Forge", Role: siteapi.SiteInvitableRoleAdmin},
			{Name: "Tidewater Kiln", Role: siteapi.SiteInvitableRoleMember},
		}},
		"one of three suspended": {fixtures.InvitationTidewaterWithSuspendedToken, []siteapi.SiteInvitationLookupWorkspace{
			{Name: "Tidewater Mill", Role: siteapi.SiteInvitableRoleMember},
			{Name: "Tidewater Kiln", Role: siteapi.SiteInvitableRoleMember},
		}},
		"of the previous release": {fixtures.InvitationAcmePreviousReleaseToken, []siteapi.SiteInvitationLookupWorkspace{
			{Name: "Acme", Role: siteapi.SiteInvitableRoleAdmin},
		}},
	} {
		t.Run(name, func(t *testing.T) {
			params := siteapi.SitePublicInvitationsLookupParams{Token: tc.token}

			offer, err := visitor.SitePublicInvitationsLookup(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, tc.want, offer.Workspaces)
		})
	}
}

func TestSitePublicInvitationsAcceptAdmitsToEachWorkspaceThatTakesAMember(t *testing.T) {
	for name, tc := range map[string]struct {
		token, email string
		want         map[int64]memberrole.Role
	}{
		"three Workspaces": {fixtures.InvitationTidewaterThreeToken, fixtures.InvitationTidewaterThreeEmail, map[int64]memberrole.Role{
			fixtures.TidewaterMillID: memberrole.Member, fixtures.TidewaterForgeID: memberrole.Admin, fixtures.TidewaterKilnID: memberrole.Member,
		}},
		"one of three suspended": {fixtures.InvitationTidewaterWithSuspendedToken, fixtures.InvitationTidewaterWithSuspendedEmail, map[int64]memberrole.Role{
			fixtures.TidewaterMillID: memberrole.Member, fixtures.TidewaterKilnID: memberrole.Member,
		}},
		"of the previous release": {fixtures.InvitationAcmePreviousReleaseToken, fixtures.InvitationAcmePreviousReleaseEmail, map[int64]memberrole.Role{
			fixtures.AcmeID: memberrole.Admin,
		}},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			visitor := env.SiteAnonymous(t)
			params := siteapi.SitePublicInvitationsAcceptParams{Token: tc.token}
			form := fakeAcceptInvitationForm(gofakeit.New(1))

			err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

			require.NoError(t, err)
			invitee := userByEmail(t, env, tc.email)
			roles := activeRolesOf(t, env, invitee.ID)
			assert.Equal(t, tc.want, roles)
		})
	}
}

// Each Workspace the person joined records the acceptance and the address it proved, and the suspended one
// neither.
func TestSitePublicInvitationsAcceptIsRecordedInEachWorkspaceJoined(t *testing.T) {
	env := testhelper.Setup(t)
	visitor := env.SiteAnonymous(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationTidewaterWithSuspendedToken}
	form := fakeAcceptInvitationForm(gofakeit.New(1))

	err := visitor.SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	invitee := testhelper.ID(userByEmail(t, env, fixtures.InvitationTidewaterWithSuspendedEmail).ID)
	id := testhelper.ID(fixtures.InvitationTidewaterWithSuspendedID)
	for workspaceID, want := range map[int64][2][]string{
		fixtures.TidewaterMillID:   {{id}, {invitee}},
		fixtures.TidewaterKilnID:   {{id}, {invitee}},
		fixtures.TidewaterQuarryID: {{}, {}},
	} {
		accepted := auditedOn(t, env, workspaceID, auditaction.InvitationAccept)
		verified := auditedOn(t, env, workspaceID, auditaction.UserEmailVerify)
		assert.Equal(t, want, [2][]string{accepted, verified}, "workspace %d", workspaceID)
	}
}

// Abe owns Kiln and is no Organization Owner: he sees the Role each Invitation gives there.
func TestSiteInvitationsListShowsAWorkspacesOwnerTheOrganizationsInvitations(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsListParams{WorkspaceID: eid(fixtures.TidewaterForgeID)}

	listed, err := abe.SiteInvitationsList(t.Context(), params)

	require.NoError(t, err)
	byID := lo.SliceToMap(listed, func(i siteapi.SiteInvitationResource) (siteapi.EntityID, siteapi.SiteInvitableRole) {
		return i.ID, i.Role
	})
	assert.Equal(t, map[siteapi.EntityID]siteapi.SiteInvitableRole{
		eid(fixtures.InvitationTidewaterThreeID): siteapi.SiteInvitableRoleAdmin,
		eid(fixtures.InvitationTidewaterCalID):   siteapi.SiteInvitableRoleMember,
	}, byID)
	byOrganization := lo.Map(listed, func(i siteapi.SiteInvitationResource, _ int) bool { return i.ByOrganization })
	assert.Equal(t, []bool{true, true}, byOrganization)
}

func TestSiteInvitationsListShowsAnInvitationOfThePreviousRelease(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsListParams{WorkspaceID: eid(fixtures.AcmeID)}

	listed, err := john.SiteInvitationsList(t.Context(), params)

	require.NoError(t, err)
	roles := lo.SliceToMap(listed, func(i siteapi.SiteInvitationResource) (string, siteapi.SiteInvitableRole) {
		return string(i.Email), i.Role
	})
	assert.Equal(t, siteapi.SiteInvitableRoleAdmin, roles[fixtures.InvitationAcmePreviousReleaseEmail])
}

// The link would admit to the other Workspaces, so a team does not renew it.
func TestSiteInvitationsResendRefusesTheOrganizationsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsResendParams{WorkspaceID: eid(fixtures.TidewaterKilnID), InvitationID: eid(fixtures.InvitationTidewaterThreeID)}

	_, err := abe.SiteInvitationsResend(t.Context(), params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
	kept := storedInvitation(t, env, fixtures.InvitationTidewaterThreeID)
	assert.Equal(t, credentials.HashSecret(fixtures.InvitationTidewaterThreeToken), kept.TokenHash)
}

func TestSiteInvitationsDeleteWithdrawsOneWorkspaceOfTheOrganizationsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: eid(fixtures.TidewaterKilnID), InvitationID: eid(fixtures.InvitationTidewaterThreeID)}

	err := abe.SiteInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	places := invitedPlaces(t, env, fixtures.InvitationTidewaterThreeID)
	assert.Equal(t, map[int64]memberrole.Invited{fixtures.TidewaterMillID: memberrole.InvitedMember, fixtures.TidewaterForgeID: memberrole.InvitedAdmin}, places)
	withdrawn := auditedOn(t, env, fixtures.TidewaterKilnID, auditaction.InvitationRevoke)
	assert.Equal(t, []string{testhelper.ID(fixtures.InvitationTidewaterThreeID)}, withdrawn)
	elsewhere := auditedOn(t, env, fixtures.TidewaterMillID, auditaction.InvitationRevoke)
	assert.Empty(t, elsewhere)
}

func TestSiteInvitationsDeleteOfTheLastWorkspaceEndsTheInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: eid(fixtures.TidewaterKilnID), InvitationID: eid(fixtures.InvitationTidewaterKilnOnlyID)}

	err := abe.SiteInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, lo.Without(tidewaterInvitations, fixtures.InvitationTidewaterKilnOnlyID), pending)
}

// Ivy sent every Invitation of Tidewater but the one Abe sent from Mill's team, which stays.
func TestTheInvitationsEndWhenTheirAuthorStopsBeingAnOrganizationOwner(t *testing.T) {
	tidewater := eid(fixtures.TidewaterOrganizationID)
	for name, stop := range map[string]func(ctx context.Context, ivy *siteapi.Client) error{
		"by handing the Organization over": func(ctx context.Context, ivy *siteapi.Client) error {
			return ivy.SiteOrganizationOwnersHandOver(ctx, siteapi.SiteOrganizationOwnersHandOverParams{OrganizationID: tidewater, UserID: eid(fixtures.TidewaterManagerAbeID)})
		},
		"by deleting their account": func(ctx context.Context, ivy *siteapi.Client) error {
			_, err := ivy.SiteUserDeleteMe(ctx)
			return err
		},
		"by being removed as an Organization Owner": func(ctx context.Context, ivy *siteapi.Client) error {
			return ivy.SiteOrganizationOwnersRemove(ctx, siteapi.SiteOrganizationOwnersRemoveParams{OrganizationID: tidewater, UserID: eid(fixtures.TidewaterOwnerIvyID)})
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ivy := env.SiteActorProven(t, fixtures.TidewaterOwnerIvyEmail)

			err := stop(t.Context(), ivy)

			require.NoError(t, err)
			pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
			assert.Equal(t, []int64{fixtures.InvitationTidewaterMillTeamID}, pending)
			revoked := auditedOn(t, env, fixtures.TidewaterForgeID, auditaction.InvitationRevoke)
			assert.ElementsMatch(t, []string{testhelper.ID(fixtures.InvitationTidewaterThreeID), testhelper.ID(fixtures.InvitationTidewaterCalID)}, revoked)
			ofBilling := env.OrganizationAuditEntries(t, fixtures.TidewaterOrganizationID, "organization.billing_member_invite_revoke")
			named := lo.Map(ofBilling, func(e *ent.OrganizationAuditEntry, _ int) map[string]any { return e.Diff })
			wantNamed := []map[string]any{
				{organizationaudit.DiffInvitation: map[string]any{events.DiffFrom: float64(fixtures.InvitationTidewaterBillingID)}},
				{organizationaudit.DiffInvitation: map[string]any{events.DiffFrom: float64(fixtures.InvitationTidewaterBillingNellID)}},
			}
			assert.ElementsMatch(t, wantNamed, named)
		})
	}
}

// The new link admits to what the old one did, which stops working.
func TestSiteOrganizationInvitationsResendRenewsTheInvitationAsAWhole(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), InvitationID: eid(fixtures.InvitationTidewaterThreeID)}

	resent, err := ivy.SiteOrganizationInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.InvitationTidewaterThreeID), resent.ID)
	link := path.Base(resent.InviteURL)
	renewed := storedInvitation(t, env, fixtures.InvitationTidewaterThreeID)
	assert.Equal(t, credentials.HashSecret(link), renewed.TokenHash)
	assert.NotEqual(t, fixtures.InvitationTidewaterThreeToken, link)
	places := invitedPlaces(t, env, fixtures.InvitationTidewaterThreeID)
	assert.Equal(t, map[int64]memberrole.Invited{
		fixtures.TidewaterMillID: memberrole.InvitedMember, fixtures.TidewaterForgeID: memberrole.InvitedAdmin, fixtures.TidewaterKilnID: memberrole.InvitedMember,
	}, places)
}

// An Invitation a Workspace's team sent becomes the Organization's when an Owner of it resends it:
// they hold the new link.
func TestSiteOrganizationInvitationsResendTakesOverATeamsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsResendParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), InvitationID: eid(fixtures.InvitationTidewaterMillTeamID)}

	_, err := ivy.SiteOrganizationInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	renewed := storedInvitation(t, env, fixtures.InvitationTidewaterMillTeamID)
	assert.Equal(t, invitationsource.Organization, renewed.Source)
	assert.Equal(t, new(int64(fixtures.TidewaterOwnerIvyID)), renewed.InvitedBy)
}

func TestSiteOrganizationInvitationsDeleteRevokesTheInvitationInEveryWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	ivy := env.SiteActor(t, fixtures.TidewaterOwnerIvyEmail)
	params := siteapi.SiteOrganizationInvitationsDeleteParams{OrganizationID: eid(fixtures.TidewaterOrganizationID), InvitationID: eid(fixtures.InvitationTidewaterThreeID)}

	err := ivy.SiteOrganizationInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	pending := pendingInvitationsOf(t, env, fixtures.TidewaterOrganizationID)
	assert.Equal(t, lo.Without(tidewaterInvitations, fixtures.InvitationTidewaterThreeID), pending)
	id := testhelper.ID(fixtures.InvitationTidewaterThreeID)
	inMill := auditedOn(t, env, fixtures.TidewaterMillID, auditaction.InvitationRevoke)
	inForge := auditedOn(t, env, fixtures.TidewaterForgeID, auditaction.InvitationRevoke)
	inKiln := auditedOn(t, env, fixtures.TidewaterKilnID, auditaction.InvitationRevoke)
	assert.Equal(t, [][]string{{id}, {id}, {id}}, [][]string{inMill, inForge, inKiln})
}

// A second invite from one Workspace's team takes that Workspace out of the Organization's, so the
// link the team is given admits there alone.
func TestSiteInvitationsCreateTakesItsWorkspaceOutOfTheOrganizationsInvitation(t *testing.T) {
	env := testhelper.Setup(t)
	abe := env.SiteActor(t, fixtures.TidewaterManagerAbeEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.TidewaterKilnID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{fixtures.InvitationTidewaterThreeEmail}
	form.Role = siteapi.SiteInvitableRoleAdmin

	res, err := abe.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	addresses := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) string { return string(i.Resource.Email) })
	require.Equal(t, []string{fixtures.InvitationTidewaterThreeEmail}, addresses)
	ofTheTeam := invitedPlaces(t, env, convert.Key(res.Invitations[0].Resource.ID))
	assert.Equal(t, map[int64]memberrole.Invited{fixtures.TidewaterKilnID: memberrole.InvitedAdmin}, ofTheTeam)
	ofTheOrganization := invitedPlaces(t, env, fixtures.InvitationTidewaterThreeID)
	assert.Equal(t, map[int64]memberrole.Invited{
		fixtures.TidewaterMillID: memberrole.InvitedMember, fixtures.TidewaterForgeID: memberrole.InvitedAdmin,
	}, ofTheOrganization)
}

func TestSiteInvitationsResendRenewsAnInvitationOfThePreviousRelease(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsResendParams{WorkspaceID: eid(fixtures.AcmeID), InvitationID: eid(fixtures.InvitationAcmePreviousReleaseID)}

	resent, err := john.SiteInvitationsResend(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.InvitationAcmePreviousReleaseID), resent.Resource.ID)
	renewed := storedInvitation(t, env, fixtures.InvitationAcmePreviousReleaseID)
	assert.Equal(t, credentials.HashSecret(path.Base(resent.InviteURL)), renewed.TokenHash)
	places := invitedPlaces(t, env, fixtures.InvitationAcmePreviousReleaseID)
	assert.Equal(t, map[int64]memberrole.Invited{fixtures.AcmeID: memberrole.InvitedAdmin}, places)
}

func TestSiteInvitationsDeleteRevokesAnInvitationOfThePreviousRelease(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), InvitationID: eid(fixtures.InvitationAcmePreviousReleaseID)}

	err := john.SiteInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	exists, err := env.Unscoped.Invitation.Query().Where(invitation.ID(fixtures.InvitationAcmePreviousReleaseID)).Exist(t.Context())
	require.NoError(t, err)
	assert.False(t, exists)
}

// Erasing one of the Workspaces takes its part of the Invitation alone.
func TestAnInvitationOutlivesTheErasureOfOneOfItsWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	later := func() time.Time { return time.Now().Add(testhelper.DeletionWindow + time.Hour) }
	erase := newErase(env, later)

	// test writes: the erase of the deleted Workspace is the operation under test
	_, err := erase.EraseDue(t.Context())

	require.NoError(t, err)
	wharf := env.DB.Workspace.GetX(t.Context(), fixtures.TidewaterWharfID)
	assert.NotNil(t, wharf.ErasedAt)
	places := invitedPlaces(t, env, fixtures.InvitationTidewaterWithDeletedID)
	assert.Equal(t, map[int64]memberrole.Invited{fixtures.TidewaterMillID: memberrole.InvitedMember, fixtures.TidewaterKilnID: memberrole.InvitedMember}, places)
}

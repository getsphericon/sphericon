package site_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// auditTargetIDs are the targets of entries.
func auditTargetIDs(entries []*events.AuditEntry) []string {
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.TargetID })
}

// auditActions are the actions of entries.
func auditActions(entries []*events.AuditEntry) []auditaction.Action {
	return lo.Map(entries, func(e *events.AuditEntry, _ int) auditaction.Action { return e.Action })
}

// promoteMary makes Mary an admin of Acme as its owner.
func promoteMary(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the membership role change is the audited seam under test: every caller asserts the membership.update audit entry it records
	_, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: idStr(fixtures.AcmeMemberMembershipID)})
	require.NoError(t, err)
}

func TestAuditInvitationCreateAndRevokeAreRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	res, err := owner.SiteInvitationsCreate(ctx,
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"newbie@acme.test"}, Role: siteapi.SiteInvitableRoleAdmin},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	created := res.Invitations[0]

	got := env.AuditEntries(t, fixtures.AcmeID, auditaction.InvitationCreate)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{string(created.Resource.ID)}, gotTargets)
	e := got[0]
	assert.Equal(t, events.ActorUser, e.Actor.Kind)
	assert.Equal(t, "John", e.Actor.Name)
	assert.Equal(t, "invitation", e.TargetType)
	assert.Equal(t, string(created.Resource.ID), e.TargetID)
	assert.Empty(t, e.TargetName, "an Invitation is named by nothing: its only name is the address (ADR 0050)")
	diff, err := json.Marshal(e.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"role":{"to":"admin"}}`, string(diff))
	assert.NotContains(t, string(diff), created.InviteURL, "the link is a credential and never logged")

	err = owner.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: created.Resource.ID})
	require.NoError(t, err)

	revoked := env.AuditEntries(t, fixtures.AcmeID, auditaction.InvitationRevoke)
	revokedTargets := auditTargetIDs(revoked)
	require.Equal(t, []string{string(created.Resource.ID)}, revokedTargets)
	assert.Empty(t, revoked[0].TargetName)
	assert.Equal(t, string(created.Resource.ID), revoked[0].TargetID)
}

func TestAuditInvitationAcceptIsAttributedToTheNewMember(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Ivy"), Password: siteapi.NewOptString("ivy-password-1"), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: "inv_fixture_token_acme"})
	require.NoError(t, err)

	got := env.AuditEntries(t, fixtures.AcmeID, auditaction.InvitationAccept)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.InvitationAcmePendingID)}, gotTargets)
	assert.Equal(t, events.ActorUser, got[0].Actor.Kind)
	assert.Equal(t, "Ivy", got[0].Actor.Name)
	assert.Equal(t, "Ivy", got[0].TargetName, "named by the name the new member gave, not the address")
	globex := env.AuditEntries(t, fixtures.GlobexID, auditaction.InvitationAccept)
	assert.Empty(t, globex, "only the inviting Workspace")
}

func TestAuditLoginDuplicatesIntoEachOfTheUsersWorkspacesOnly(t *testing.T) {
	env := testhelper.Setup(t)

	// Mary belongs to Acme and Globex; John to Acme only.
	maryLogin := loginStatus(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)
	require.Equal(t, 200, maryLogin)
	failedLogin := loginStatus(t, env, fixtures.OwnerJohnEmail, "wrong")
	require.Equal(t, 401, failedLogin, "a failed login is not recorded")

	acme := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserLogin)
	globex := env.AuditEntries(t, fixtures.GlobexID, auditaction.UserLogin)
	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets := auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	for _, e := range []*events.AuditEntry{acme[0], globex[0]} {
		assert.Equal(t, events.ActorUser, e.Actor.Kind)
		assert.Equal(t, "Mary", e.Actor.Name)
	}

	// John's login lands in Acme, never in Globex.
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1") // user.email_verify
	johnLogin := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	require.Equal(t, 200, johnLogin)
	acmeAfter := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserLogin)
	acmeAfterTargets := auditTargetIDs(acmeAfter)
	assert.ElementsMatch(t, []string{testhelper.ID(fixtures.OwnerJohnID), testhelper.ID(fixtures.MemberMaryID)}, acmeAfterTargets)
	globexAfter := env.AuditEntries(t, fixtures.GlobexID, auditaction.UserLogin)
	assert.Equal(t, globex, globexAfter)
}

func TestAuditPasswordChangeDuplicatesIntoEachOfTheUsersWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	_, err := mary.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword),
		NewPassword:     siteapi.NewOptString("brand-new-pass-1"),
	})
	require.NoError(t, err)

	acme := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserPasswordChange)
	globex := env.AuditEntries(t, fixtures.GlobexID, auditaction.UserPasswordChange)
	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets := auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	diff, err := json.Marshal(acme[0].Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"password":"changed"}`, string(diff), "a secret records only that it changed")
	assert.NotContains(t, string(diff), "brand-new-pass-1")

	// A name-only edit is not a password change.
	_, err = mary.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Maria")})
	require.NoError(t, err)
	afterRename := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserPasswordChange)
	assert.Equal(t, acme, afterRename)
}

func TestAuditPasswordResetIsRecorded(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.SiteAnonymous(t)
	err := c.SiteAuthPasswordResetsCreate(ctx, &siteapi.SiteForgotPasswordInput{Email: fixtures.MemberMaryEmail})
	require.NoError(t, err)
	_, body := lastSystemEmail(t, env)
	err = c.SiteAuthPasswordUpdate(ctx, &siteapi.SiteResetPasswordInput{Token: tokenFromEmail(t, body), Password: "reset-pass-123"}, siteapi.SiteAuthPasswordUpdateParams{})
	require.NoError(t, err)

	got := env.AuditEntries(t, fixtures.AcmeID, auditaction.UserPasswordChange)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, gotTargets)
	assert.Equal(t, "Mary", got[0].Actor.Name)
}

func TestAuditSuspensionNoOpRecordsNothing(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// test writes: the first suspension is the one whose entry stays the only one: its System actor is what the test reads after the repeat
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.AcmeID, suspension.SuspendInput{By: suspension.System, Reason: "first"})
	require.NoError(t, err)
	// test writes: the repeated suspension is the no-op under test: it must record nothing
	changed, err := testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.AcmeID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "second"})
	require.NoError(t, err)
	require.False(t, changed)

	entries := env.AuditEntries(t, fixtures.AcmeID, auditaction.WorkspaceSuspend)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, targets)
	assert.Equal(t, events.ActorSystem, entries[0].Actor.Kind)
}

// walkJoinLink walks the explicit audit paths of a Join link: its creation, a person's join by it
// and its revocation.
func walkJoinLink(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client) {
	t.Helper()
	_, linkToken := makeJoinLink(t, owner, acmeID, true)
	signUpErr := joinSignUp(t, env, linkToken, "linker@example.com")
	require.NoError(t, signUpErr)
	verifyJoiner(t, env)
	// test writes: the revocation is one of the explicit audit paths the test walks
	err := owner.SiteJoinLinkRevoke(t.Context(), siteapi.SiteJoinLinkRevokeParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
}

// deactivateReactivateAndDeleteAcmeAdmin walks the three explicit audit paths of a Membership that
// the Owner moves: Deactivation, Reactivation, and the deletion a Deactivated one allows.
func deactivateReactivateAndDeleteAcmeAdmin(t *testing.T, owner *siteapi.Client) {
	t.Helper()
	ctx := t.Context()
	admin := siteapi.SiteMembershipsDeactivateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: idStr(fixtures.AcmeAdminMembershipID)}
	// test writes: the Deactivation is one of the explicit audit paths the test walks
	_, err := owner.SiteMembershipsDeactivate(ctx, admin)
	require.NoError(t, err)
	// test writes: the Reactivation is one of the explicit audit paths the test walks
	_, err = owner.SiteMembershipsReactivate(ctx, siteapi.SiteMembershipsReactivateParams(admin))
	require.NoError(t, err)
	// test writes: a Deactivated member is what the deletion takes
	_, err = owner.SiteMembershipsDeactivate(ctx, admin)
	require.NoError(t, err)
	// test writes: the deletion is one of the explicit audit paths the test walks
	require.NoError(t, owner.SiteMembershipsDelete(ctx, siteapi.SiteMembershipsDeleteParams(admin)))
}

// eraseSegmentAndSelection runs the erasure of a Segment's Contacts and of ones selected in the list.
func eraseSegmentAndSelection(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	ctx := t.Context()
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	// test writes: the erasure of a Segment is one of the explicit audit paths the test walks
	_, err := olga.SiteSegmentErasuresCreate(ctx, &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	// test writes: the erasure of a selection is one of the explicit audit paths the test walks
	_, err = olga.SiteContactErasuresCreate(ctx,
		&siteapi.SiteStartContactErasureInput{ContactIds: contactIDs(fixtures.ContactRefuserID), ConfirmedCount: 1}, selectionParams)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
}

// importContactsAndAdSpend walks the import of Contacts, the import of ad spend, its undo and the deletion of a
// row.
func importContactsAndAdSpend(t *testing.T, env *testhelper.TestEnv, owner *siteapi.Client) {
	t.Helper()
	// test writes: the contact import is one of the explicit audit paths the test walks
	_, err := env.ExternalAnchor(t).ContactsBatchUpsert(t.Context(), &externalapi.UpsertContactsInput{
		Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress("explicit.import@example.org")}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	loadSpend(t, olga, "day,campaign,currency,spend\n2026-03-01,Brand,USD,1\n",
		siteapi.ContactImportDateFormatYyyyMinusMmMinusDd, siteapi.ContactImportDecimalSeparatorPoint)
	undone := undoSpendLoad(t, olga, fixtures.InitechID, spendLoads(t, olga, fixtures.InitechID)[0].ID, 1)
	require.NoError(t, undone)
	// test writes: the deletion of ad spend is one of the explicit audit paths the test walks
	require.NoError(t, owner.SiteAdSpendDeleteMany(t.Context(), &siteapi.SiteDeleteAdSpendInput{Ids: []siteapi.EntityID{idStr(fixtures.AdSpendOfAFileID)}},
		siteapi.SiteAdSpendDeleteManyParams{WorkspaceID: idStr(fixtures.AcmeID)}))
}

// Every explicit path is driven here, and the actions that reached the log are exactly
// events.ExplicitAuditActions.
func TestExplicitAuditPathsAreAllListed(t *testing.T) {
	platform := &integrationstest.AdPlatform{}
	registry := checkRotationRegistry(t)
	for _, provider := range []integrations.Provider{(&integrationstest.CustomerFeed{}).Provider(), platform.Provider(), (&integrationstest.Warehouse{}).Provider()} {
		require.NoError(t, registry.Register(provider))
	}
	env, fake := signinEnv(t, testhelper.WithProviderExecutor(registry),
		testhelper.WithConfig(func(c *config.Config) {
			c.BootstrapToken, c.ProviderOAuthApps = "bootstrap-secret", adPlatformApps()
		}))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: the bootstrap is one of the explicit audit paths the test walks
	_, err := env.ExternalWithBootstrapToken(t, "bootstrap-secret").InitialTokensCreate(ctx, &externalapi.CreateAPITokenInput{Name: "first"}) // api_token.bootstrap
	require.NoError(t, err)
	promoteMary(t, env)                              // membership.update
	deactivateReactivateAndDeleteAcmeAdmin(t, owner) // membership.deactivate, membership.reactivate, membership.delete
	pax := env.SiteActor(t, fixtures.ProviderOnlyPaxEmail)
	took := takeOwnership(t, pax, fixtures.AcmeOrganizationID, fixtures.AcmeID) // membership.take_ownership
	require.NoError(t, took)
	created, err := owner.SiteInvitationsCreate(ctx, // invitation.create
		&siteapi.SiteCreateInvitationInput{Emails: []siteapi.SiteInvitationAddress{"x@acme.test"}, Role: siteapi.SiteInvitableRoleMember},
		siteapi.SiteInvitationsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	err = owner.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{ // invitation.revoke
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: created.Invitations[0].Resource.ID})
	require.NoError(t, err)
	err = env.SiteAnonymous(t).SitePublicInvitationsAccept(ctx, // invitation.accept
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Ivy"), Password: siteapi.NewOptString("ivy-password-1"), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: "inv_fixture_token_acme"})
	require.NoError(t, err)
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1")  // user.email_verify
	enableAcmeJoin(t, env)                                                            // workspace.update (the domain join switch)
	signUpAndVerify(t, env, "Joiner", "joiner@acme.com", "joiner-password-1")         // membership.domain_join
	walkJoinLink(t, env, owner)                                                       // join_link.create, membership.link_join, join_link.revoke
	login := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword) // user.login
	require.Equal(t, 200, login)
	_, err = owner.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{ // user.password_change
		CurrentPassword: siteapi.NewOptString(fixtures.OwnerJohnPassword), NewPassword: siteapi.NewOptString("another-pass-1")})
	require.NoError(t, err)
	started, err := owner.SiteSecondFactorStartEnrollment(ctx, &siteapi.SiteSecondFactorStartInput{CurrentPassword: siteapi.NewOptString("another-pass-1")})
	require.NoError(t, err)
	code, err := totp.GenerateCode(started.Secret, time.Now())
	require.NoError(t, err)
	confirmed, err := owner.SiteSecondFactorConfirmEnrollment(ctx, &siteapi.SiteSecondFactorConfirmInput{EnrollmentID: started.EnrollmentID, CurrentPassword: siteapi.NewOptString("another-pass-1"), Code: code}) // user.second_factor_enroll
	require.NoError(t, err)
	regenerated, err := owner.SiteSecondFactorRegenerateRecoveryCodes(ctx, // user.recovery_codes_regenerate
		&siteapi.SiteRecoveryCodesInput{CurrentPassword: siteapi.NewOptString("another-pass-1"), Code: confirmed.Response.Codes[0]})
	require.NoError(t, err)
	_, err = owner.SiteSecondFactorDisable(ctx, &siteapi.SiteSecondFactorDisableInput{ // user.recovery_code_use, user.second_factor_disable
		CurrentPassword: siteapi.NewOptString("another-pass-1"), Code: regenerated.Response.Codes[0]})
	require.NoError(t, err)

	err = env.SiteActor(t, fixtures.ResetOwnerOlgaEmail).SiteMembershipsResetSecondFactor(ctx, // user.second_factor_reset
		siteapi.SiteMembershipsResetSecondFactorParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.OllivandersID), MembershipID: idStr(fixtures.OllivandersReeseMembershipID)})
	require.NoError(t, err)
	_, err = owner.SiteWorkspacesCreate(ctx, &siteapi.SiteCreateWorkspaceInput{Name: "Acme Three"}) // workspace.create
	require.NoError(t, err)
	_, err = owner.SiteWorkspacesUpdate(ctx, &siteapi.SiteUpdateWorkspaceInput{Name: "Acme Two"}, // workspace.update
		siteapi.SiteWorkspacesUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	_, err = owner.SiteWorkspacesDelete(ctx, // workspace.delete
		siteapi.SiteWorkspacesDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	_, err = owner.SiteWorkspaceDeletionsRestore(ctx, siteapi.SiteWorkspaceDeletionsRestoreParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}) // workspace.restore
	require.NoError(t, err)
	// test writes: the suspension is one of the explicit audit paths the test walks
	_, err = testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.AcmeID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "abuse"}) // workspace.suspend
	require.NoError(t, err)
	// test writes: the unsuspension is one of the explicit audit paths the test walks
	_, err = testhelper.Module[*suspension.Suspender](env).Unsuspend(ctx, fixtures.AcmeID, suspension.StaffMember(4242)) // workspace.unsuspend
	require.NoError(t, err)
	// test writes: the abuse exemption is one of the explicit audit paths the test walks
	_, err = testhelper.Module[*suspension.Suspender](env).SetAbuseExempt(ctx, fixtures.AcmeID, suspension.SetAbuseExemptInput{By: suspension.StaffMember(4242), Exempt: true}) // workspace.abuse_exempt
	require.NoError(t, err)
	// test writes: the abuse exemption removal is one of the explicit audit paths the test walks
	_, err = testhelper.Module[*suspension.Suspender](env).SetAbuseExempt(ctx, fixtures.AcmeID, suspension.SetAbuseExemptInput{By: suspension.StaffMember(4242), Exempt: false}) // workspace.abuse_unexempt
	require.NoError(t, err)
	// test writes: the send cap change is one of the explicit audit paths the test walks
	_, err = testhelper.Module[*suspension.Suspender](env).SetSendCap(ctx, fixtures.AcmeID, suspension.SetSendCapInput{By: suspension.StaffMember(4242), SendCap: new(500)}) // workspace.send_cap_change
	require.NoError(t, err)

	_, err = owner.SiteWorkspacesReplaceSendingRules(ctx, &siteapi.SiteReplaceSendingRulesInput{ // workspace.sending_rules_change
		FrequencyCaps:  []siteapi.FrequencyCapInput{},
		SendingWindows: []siteapi.SendingWindowInput{}}, siteapi.SiteWorkspacesReplaceSendingRulesParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	_, err = owner.SiteWorkspacesUpdateControlGroup(ctx, &siteapi.SiteUpdateControlGroupInput{ // workspace.control_group_change
		Enabled: siteapi.NewOptBool(true)},
		siteapi.SiteWorkspacesUpdateControlGroupParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)

	importContactsAndAdSpend(t, env, owner) // contact.import, ad_spend.import, ad_spend.delete

	_, err = owner.SiteContactDataExportsCreate(ctx, siteapi.SiteContactDataExportsCreateParams{ // contact.export
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), ContactID: testhelper.EID[siteapi.EntityID](fixtures.ContactExportSubjectID)})
	require.NoError(t, err)

	server := env.ExternalScoped(t, apitokens.ScopeContactsWrite)
	// test writes: the opt-out the customer's server lifts is the setup of the one explicit path it audits
	_, err = server.UnsubscribesCreate(ctx, &externalapi.CreateUnsubscribeInput{
		Destination: fixtures.ContactAliceEmail, SendingSource: testhelper.SendingSourceIn(sendingsource.Broadcasts()),
	}, externalapi.UnsubscribesCreateParams{})
	require.NoError(t, err)
	// test writes: the lift is the operation under test: it is the explicit path that writes the entry
	_, err = server.UnsubscribeLiftsCreate(ctx, &externalapi.CreateUnsubscribeInput{Destination: fixtures.ContactAliceEmail}, externalapi.UnsubscribeLiftsCreateParams{}) // unsubscribe.lift
	require.NoError(t, err)

	connectionWorkspace := testhelper.EID[siteapi.EntityID](fixtures.AcmeID)
	connectionID := testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID)
	_, err = owner.SiteConnectionsCheck(ctx, siteapi.SiteConnectionsCheckParams{WorkspaceID: connectionWorkspace, ConnectionID: connectionID})
	require.NoError(t, err)                              // connection.setup_failed
	configureStreamImport(t, owner, connectionWorkspace) // connection.configure

	_, err = owner.SiteConnectionsUpdate(ctx, &siteapi.SiteUpdateConnectionInput{
		Name:          "Acme Vonage account",
		Authorization: siteapi.NewOptConnectionSettings(siteapi.ConnectionSettings{"apiSecret": "rotated-fixture-secret"}),
	}, siteapi.SiteConnectionsUpdateParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID),
	})
	require.NoError(t, err)

	_, err = owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.ContactCreated)}, // webhook_endpoint.test
		siteapi.SiteWebhooksTestParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)

	b := signedIn(t, env, fake, mary)                         // user.login by a provider
	link(t, fake, b, maryAtWork, fixtures.MemberMaryPassword) // user.identity_link
	identities := listIdentities(t, b)
	unlinked := unlink(t, b, identities.Items[0].ID, fixtures.MemberMaryPassword) // user.identity_unlink
	require.Equal(t, http.StatusNoContent, unlinked.StatusCode)

	_, err = owner.SiteUserSessionsDelete(ctx) // user.sign_out_everywhere
	require.NoError(t, err)

	walkAdAudience(t, env, owner)               // ad_audience.enable, .take_version, .turn_off, .leave
	walkAdSpendReading(t, env, owner, platform) // ad_spend_reading.enable, .settle_overlap, .turn_off
	walkWarehouseFeed(t, owner)                 // warehouse_feed.enable, .start_over, .pause, .resume, .update, .turn_off
	eraseSegmentAndSelection(t, env)            // segment.erasure, contact.erasure

	walkConsentAndArming(t, env) // workspace.consent_stated, workspace.marketing_email_armed

	var seen []auditaction.Action
	for _, ev := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		seen = append(seen, ev.Action)
	}
	seen = append(seen, exerciseStoreOrderRecovery(t)...)
	slices.Sort(seen)
	seen = slices.Compact(seen)
	// Scheduling the arming fixture also writes the ordinary auto-audited Broadcast update, and
	// creating and editing the walked Connections, and the spend given by hand that the walked reading meets,
	// the auto-audited entries of their rows.
	// An Edition that stores the Audit log exports it, so it records audit_log.export.
	want := append(lo.Without(events.ExplicitAuditActions, auditaction.AuditLogExport), "ad_spend_entry.create", "broadcast.update", "connection.create", "connection.update")
	slices.Sort(want)
	assert.Equal(t, want, seen)
}

// walkConsentAndArming states a Workspace's consent and arms the first marketing email of another,
// which has stated it already.
func walkConsentAndArming(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	_, err := stateConsent(t, env.SiteActor(t, fixtures.UnstatedConfirmingOwnerEmail), fixtures.UnstatedConfirmingID)
	require.NoError(t, err)
	// test writes: arming the fixture email Broadcast produces a Workspace arming Audit entry
	scheduleConfirmingEmail(t, env, time.Now())
}

// configureStreamImport connects a source of customers and saves what its import reads, the one
// explicit path of a configured Connection.
func configureStreamImport(t *testing.T, owner *siteapi.Client, workspace siteapi.EntityID) {
	t.Helper()
	// test writes: the source is connected only for the save below, one of the explicit audit paths
	source, err := owner.SiteConnectionsCreate(t.Context(), &siteapi.SiteCreateConnectionInput{
		Name: "Customer directory", ProviderID: "fixture-customer-feed",
		Authorization: map[string]string{"team": "example-team", "apiKey": "fixture-key"},
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	saveStreamImport(t, owner, streamImportAt{WorkspaceID: workspace, ConnectionID: source.ID, StreamID: "people"},
		&siteapi.SetStreamImportInput{
			Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll), SyncMode: "backfill",
			Parameters: siteapi.ImportStreamParameters{"group": "members"},
		})
}

// The entry of the bootstrap says what made the token: no login, the token it minted and its scopes.
func TestAuditBootstrapIsRecorded(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "bootstrap-secret" }))

	// test writes: the bootstrap is the operation under test
	created, err := env.ExternalWithBootstrapToken(t, "bootstrap-secret").InitialTokensCreate(t.Context(),
		&externalapi.CreateAPITokenInput{Name: "first", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeTokensWrite}})
	require.NoError(t, err)

	got := env.AuditEntries(t, fixtures.AcmeID, auditaction.APITokenBootstrap)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{string(created.Response.TokenInfo.ID)}, gotTargets)
	e := got[0]
	assert.Equal(t, events.ActorSystem, e.Actor.Kind)
	assert.Equal(t, "first", e.TargetName)
	diff, err := json.Marshal(e.Diff)
	require.NoError(t, err)
	assert.JSONEq(t, `{"scopes":{"to":["tokens:write"]}}`, string(diff))
}

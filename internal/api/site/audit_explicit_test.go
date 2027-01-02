package site_test

import (
	"path"
	"slices"
	"testing"
	"time"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/getsphericon/integrations"
	"github.com/getsphericon/integrations/integrationstest"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ent/apitoken"
	"github.com/getsphericon/sphericon/ent/invitation"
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

func TestSiteInvitationsCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeInvitationForm(gofakeit.New(1))
	form.Emails = []siteapi.SiteInvitationAddress{"newbie@acme.test"}
	form.Role = siteapi.SiteInvitableRoleAdmin

	res, err := john.SiteInvitationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	invited := lo.Map(res.Invitations, func(i siteapi.SiteIssuedInvitation, _ int) siteapi.EmailAddress { return i.Resource.Email })
	require.Equal(t, []siteapi.EmailAddress{"newbie@acme.test"}, invited)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.InvitationCreate)
	assert.Equal(t, events.ActorUser, entry.Actor.Kind)
	assert.Equal(t, fixtures.OwnerJohnName, entry.Actor.Name)
	assert.Equal(t, "invitation", entry.TargetType)
	assert.Equal(t, string(res.Invitations[0].Resource.ID), entry.TargetID)
	assert.Empty(t, entry.TargetName, "an Invitation is named by nothing: its only name is the address (ADR 0050)")
	assert.Equal(t, map[string]any{invitation.FieldRole: events.Became("admin")}, entry.Diff)
	log := auditedText(t, env)
	assert.NotContains(t, log, path.Base(res.Invitations[0].InviteURL), "the link is a credential and never logged")
}

func TestSiteInvitationsDeleteIsAudited(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteInvitationsDeleteParams{WorkspaceID: eid(fixtures.AcmeID), InvitationID: eid(fixtures.InvitationAcmePendingID)}

	err := john.SiteInvitationsDelete(t.Context(), params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.InvitationRevoke)
	assert.Equal(t, testhelper.ID(fixtures.InvitationAcmePendingID), entry.TargetID)
	assert.Empty(t, entry.TargetName)
}

// The entry is of the inviting Workspace alone, and names the new member by the name they gave, not by the address.
func TestSitePublicInvitationsAcceptIsAuditedUnderTheNewMember(t *testing.T) {
	env := testhelper.Setup(t)
	params := siteapi.SitePublicInvitationsAcceptParams{Token: fixtures.InvitationAcmePendingToken}
	form := fakeAcceptInvitationForm(gofakeit.New(1))
	form.Name = siteapi.NewOptUserName("Ivy")

	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(), form, params)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.InvitationAccept)
	assert.Equal(t, testhelper.ID(fixtures.InvitationAcmePendingID), entry.TargetID)
	assert.Equal(t, events.ActorUser, entry.Actor.Kind)
	assert.Equal(t, "Ivy", entry.Actor.Name)
	assert.Equal(t, "Ivy", entry.TargetName)
	globex := env.AuditEntries(t, fixtures.GlobexID, auditaction.InvitationAccept)
	assert.Empty(t, globex)
}

// A secret records only that it changed.
func TestSiteUserUpdateMeOfThePasswordIsAuditedInEachOfTheUsersWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := fakeProfilePasswordForm(gofakeit.New(1), fixtures.MemberMaryPassword)

	_, err := mary.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserPasswordChange)
	assert.ElementsMatch(t, ofMaryWith(map[string]any{"password": "changed"}), audited)
}

// A name-only edit is not a password change.
func TestSiteUserUpdateMeOfTheNameIsNotAuditedAsAPasswordChange(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)
	form := fakeProfileForm(gofakeit.New(1))

	_, err := mary.SiteUserUpdateMe(t.Context(), form)

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserPasswordChange)
	assert.Empty(t, audited)
}

func TestSiteAuthPasswordUpdateIsAuditedInEachOfTheUsersWorkspaces(t *testing.T) {
	env := testhelper.Setup(t)
	form := fakeJoinerResetForm(gofakeit.New(1), resetLinkOf(t, env, fixtures.MemberMaryID))

	err := env.SiteAnonymous(t).SiteAuthPasswordUpdate(t.Context(), form, siteapi.SiteAuthPasswordUpdateParams{})

	require.NoError(t, err)
	audited := auditedOfUsers(t, env, auditaction.UserPasswordChange)
	assert.ElementsMatch(t, ofMaryWith(map[string]any{"password": "changed"}), audited)
}

// Frozen is Suspended already: suspending it again changes nothing, and records nothing.
func TestSuspendOfASuspendedWorkspaceIsNotAudited(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the repeated suspension is the operation under test: it must record nothing
	changed, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.FrozenID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "second"})

	require.NoError(t, err)
	assert.False(t, changed)
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Empty(t, entries)
}

func TestSuspendByTheSystemIsAudited(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the suspension is the operation under test: its entry is asserted
	changed, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.LarchID, suspension.SuspendInput{By: suspension.System, Reason: "first"})

	require.NoError(t, err)
	assert.True(t, changed)
	entry := onlyAuditEntry(t, env, fixtures.LarchID, auditaction.WorkspaceSuspend)
	assert.Equal(t, testhelper.ID(fixtures.LarchID), entry.TargetID)
	assert.Equal(t, events.ActorSystem, entry.Actor.Kind)
}

// promoteMary makes Mary an admin of Acme as its owner.
func promoteMary(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the Role change is one of the explicit audit paths the test walks
	_, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: eid(fixtures.AcmeID), MembershipID: eid(fixtures.AcmeMemberMembershipID)})
	require.NoError(t, err)
}

// walkIdentities signs Mary in by a provider, links a second account to her and unlinks her first one, three
// explicit audit paths. The flows are minted: a browser would come back from the provider with them.
func walkIdentities(t *testing.T, env *testhelper.TestEnv, fake *testhelper.FakeSignin) {
	t.Helper()
	anonymous := env.SiteAnonymous(t)
	_, err := anonymous.SiteAuthSignInProviderCallback(t.Context(), peopleProviderReturn(t, env, fake, mary)) // user.login by a provider
	require.NoError(t, err)
	back := peopleProviderReturn(t, env, fake, maryAtWork, linkingTo(fixtures.MemberMaryID))
	back.JWT = siteapi.NewOptString(env.SiteToken(t, fixtures.MemberMaryEmail, nil))
	_, err = anonymous.SiteAuthSignInProviderCallback(t.Context(), back) // user.identity_link
	require.NoError(t, err)
	// test writes: the unlink is one of the explicit audit paths the test walks
	_, err = env.SiteActor(t, fixtures.MemberMaryEmail).SiteIdentitiesUnlink(t.Context(), // user.identity_unlink
		&siteapi.SiteIdentityUnlinkInput{CurrentPassword: siteapi.NewOptString(fixtures.MemberMaryPassword)},
		siteapi.SiteIdentitiesUnlinkParams{IdentityID: eid(fixtures.MaryGoogleIdentityID)})
	require.NoError(t, err)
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
// events.ExplicitAuditActions. The walk is the rule: one Instance on which every path has been taken, compared
// with the list as a whole, so a path added without listing it fails here. What each entry says is tested where
// its operation is.
//
// request sequence: the rule compares the list with every path taken on one Instance.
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
		&siteapi.SiteRecoveryCodesInput{CurrentPassword: siteapi.NewOptString("another-pass-1"), Code: string(confirmed.Response.Codes[0])})
	require.NoError(t, err)
	_, err = owner.SiteSecondFactorDisable(ctx, &siteapi.SiteSecondFactorDisableInput{ // user.recovery_code_use, user.second_factor_disable
		CurrentPassword: siteapi.NewOptString("another-pass-1"), Code: string(regenerated.Response.Codes[0])})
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
		Authorization: siteapi.NewOptConnectionAuthorizationInput(testhelper.SiteAccess(nil, map[string]string{"apiSecret": "rotated-fixture-secret"})),
	}, siteapi.SiteConnectionsUpdateParams{
		WorkspaceID:  testhelper.EID[siteapi.EntityID](fixtures.AcmeID),
		ConnectionID: testhelper.EID[siteapi.EntityID](fixtures.ConnectionAcmeVonageID),
	})
	require.NoError(t, err)

	_, err = owner.SiteWebhooksTest(ctx, &siteapi.TestWebhookInput{EventType: testhelper.SiteSystemWebhook(systemevent.ContactCreated)}, // webhook_endpoint.test
		siteapi.SiteWebhooksTestParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), WebhookID: idStr(fixtures.WebhookCodebasicsID)})
	require.NoError(t, err)

	walkIdentities(t, env, fake) // user.login, user.identity_link, user.identity_unlink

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
		Authorization: testhelper.SiteAccess(map[string]string{"team": "example-team"}, map[string]string{"apiKey": "fixture-key"}),
	}, siteapi.SiteConnectionsCreateParams{WorkspaceID: workspace})
	require.NoError(t, err)
	saveStreamImport(t, owner, streamImportAt{WorkspaceID: workspace, ConnectionID: source.ID, StreamID: "people"},
		&siteapi.SetStreamImportInput{
			Mode: siteapi.NewOptCustomerImportMode(siteapi.CustomerImportModeAll), SyncMode: "backfill",
			Parameters: siteapi.ImportStreamParameters{"group": "members"},
		})
}

// The entry of the bootstrap says what made the token: no login, the token it minted and its scopes.
func TestInitialTokensCreateIsAudited(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "bootstrap-secret" }))
	bootstrap := env.ExternalWithBootstrapToken(t, "bootstrap-secret")
	form := &externalapi.CreateAPITokenInput{Name: "first", Scopes: []externalapi.APITokenScope{externalapi.APITokenScopeTokensWrite}}

	// test writes: the bootstrap is the operation under test: its entry is asserted
	created, err := bootstrap.InitialTokensCreate(t.Context(), form)

	require.NoError(t, err)
	entry := onlyAuditEntry(t, env, fixtures.AcmeID, auditaction.APITokenBootstrap)
	assert.Equal(t, string(created.Response.TokenInfo.ID), entry.TargetID)
	assert.Equal(t, events.ActorSystem, entry.Actor.Kind)
	assert.Equal(t, "first", entry.TargetName)
	assert.Equal(t, map[string]any{apitoken.FieldScopes: events.Became([]any{"tokens:write"})}, entry.Diff)
}

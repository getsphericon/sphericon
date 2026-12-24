package site_test

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/getsphericon/integrations/integrationstest"
	"github.com/pquerna/otp/totp"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// entriesNamed works the audit jobs and returns the entries of
// one action as the Workspace's owner sees them, newest first.
func entriesNamed(t *testing.T, env *testhelper.TestEnv, ownerEmail string, workspaceID siteapi.EntityID, action string) []siteapi.AuditEntryResource {
	t.Helper()
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	var out []siteapi.AuditEntryResource
	items := auditPage(t, env.SiteActor(t, ownerEmail), workspaceID).Items
	for i := range items {
		if string(items[i].Action) == action {
			out = append(out, items[i])
		}
	}
	return out
}

func auditTargetIDs(entries []siteapi.AuditEntryResource) []string {
	return lo.Map(entries, func(e siteapi.AuditEntryResource, _ int) string { return e.Target.ID.Value })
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

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionInvitationCreate)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{string(created.Resource.ID)}, gotTargets)
	e := got[0]
	assert.Equal(t, siteapi.AuditActorKindUser, e.Actor.Kind)
	assert.Equal(t, "John", e.Actor.Name.Value)
	assert.Equal(t, "invitation", e.Target.Type)
	assert.Equal(t, string(created.Resource.ID), e.Target.ID.Value)
	assert.True(t, e.Target.Name.Null, "an Invitation is named by nothing: its only name is the address (ADR 0050)")
	diff, err := json.Marshal(e.Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"role":{"to":"admin"}}`, string(diff))
	assert.NotContains(t, string(diff), created.InviteURL, "the link is a credential and never logged")

	err = owner.SiteInvitationsDelete(ctx, siteapi.SiteInvitationsDeleteParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), InvitationID: created.Resource.ID})
	require.NoError(t, err)

	revoked := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionInvitationRevoke)
	revokedTargets := auditTargetIDs(revoked)
	require.Equal(t, []string{string(created.Resource.ID)}, revokedTargets)
	assert.True(t, revoked[0].Target.Name.Null)
	assert.Equal(t, string(created.Resource.ID), revoked[0].Target.ID.Value)
}

func TestAuditInvitationAcceptIsAttributedToTheNewMember(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.SiteAnonymous(t).SitePublicInvitationsAccept(t.Context(),
		&siteapi.SiteAcceptInvitationInput{Name: siteapi.NewOptUserName("Ivy"), Password: siteapi.NewOptString("ivy-password-1"), SignupItems: testhelper.RequiredSignupAnswers()},
		siteapi.SitePublicInvitationsAcceptParams{Token: "inv_fixture_token_acme"})
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionInvitationAccept)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.InvitationAcmePendingID)}, gotTargets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, "Ivy", got[0].Actor.Name.Value)
	assert.Equal(t, "Ivy", got[0].Target.Name.Value, "named by the name the new member gave, not the address")
	globex := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityID](fixtures.GlobexID), events.ActionInvitationAccept)
	assert.Empty(t, globex, "only the inviting Workspace")
}

func TestAuditLoginDuplicatesIntoEachOfTheUsersWorkspacesOnly(t *testing.T) {
	env := testhelper.Setup(t)

	// Mary belongs to Acme and Globex; John to Acme only.
	maryLogin := loginStatus(t, env, fixtures.MemberMaryEmail, fixtures.MemberMaryPassword)
	require.Equal(t, 200, maryLogin)
	failedLogin := loginStatus(t, env, fixtures.OwnerJohnEmail, "wrong")
	require.Equal(t, 401, failedLogin, "a failed login is not recorded")

	acme := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserLogin)
	globex := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityID](fixtures.GlobexID), events.ActionUserLogin)
	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets := auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	for _, e := range []siteapi.AuditEntryResource{acme[0], globex[0]} {
		assert.Equal(t, siteapi.AuditActorKindUser, e.Actor.Kind)
		assert.Equal(t, "Mary", e.Actor.Name.Value)
	}

	// John's login lands in Acme, never in Globex.
	signUpAndVerify(t, env, "Grace Hopper", "grace@example.com", "grace-password-1") // user.email_verify
	johnLogin := loginStatus(t, env, fixtures.OwnerJohnEmail, fixtures.OwnerJohnPassword)
	require.Equal(t, 200, johnLogin)
	acmeAfter := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserLogin)
	acmeAfterTargets := auditTargetIDs(acmeAfter)
	assert.ElementsMatch(t, []string{testhelper.ID(fixtures.OwnerJohnID), testhelper.ID(fixtures.MemberMaryID)}, acmeAfterTargets)
	globexAfter := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityID](fixtures.GlobexID), events.ActionUserLogin)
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

	acme := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserPasswordChange)
	globex := entriesNamed(t, env, fixtures.OwnerJaneEmail, testhelper.EID[siteapi.EntityID](fixtures.GlobexID), events.ActionUserPasswordChange)
	acmeTargets := auditTargetIDs(acme)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, acmeTargets)
	globexTargets := auditTargetIDs(globex)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, globexTargets)
	diff, err := json.Marshal(acme[0].Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"password":"changed"}`, string(diff), "a secret records only that it changed")
	assert.NotContains(t, string(diff), "brand-new-pass-1")

	// A name-only edit is not a password change.
	_, err = mary.SiteUserUpdateMe(ctx, &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName("Maria")})
	require.NoError(t, err)
	afterRename := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserPasswordChange)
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

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionUserPasswordChange)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.MemberMaryID)}, gotTargets)
	assert.Equal(t, "Mary", got[0].Actor.Name.Value)
}

func TestAuditStaffSuspensionShowsOnlySphericonStaff(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	// test writes: the staff suspension is the action whose recorded audit entry the test reads: shown as Sphericon staff, with no member id in it
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(ctx, fixtures.AcmeID, suspension.SuspendInput{By: suspension.StaffMember(4242), Reason: "abuse report"})
	require.NoError(t, err)
	// test writes: the unsuspension is the second staff action whose recorded audit entry the test reads, with the same actor and no member id
	_, err = testhelper.Module[*suspension.Suspender](env).Unsuspend(ctx, fixtures.AcmeID, suspension.StaffMember(4242))
	require.NoError(t, err)

	for _, action := range []string{events.ActionWorkspaceSuspend, events.ActionWorkspaceUnsuspend} {
		got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), action)
		gotTargets := auditTargetIDs(got)
		require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, gotTargets)
		assert.Equal(t, siteapi.AuditActorKindStaff, got[0].Actor.Kind)
		assert.Equal(t, "Sphericon staff", got[0].Actor.Name.Value)
		assert.True(t, got[0].Actor.ID.IsNull(), "the StaffMember's identity is never exposed")
		diff, err := json.Marshal(got[0].Diff.Value)
		require.NoError(t, err)
		assert.NotContains(t, string(diff), "4242")
		assert.NotContains(t, got[0].Target.Name.Value, "4242")
		assert.Equal(t, "workspace", got[0].Target.Type)
		assert.Equal(t, testhelper.ID(fixtures.AcmeID), got[0].Target.ID.Value)
	}
}

func TestAuditCLISuspensionShowsSphericonStaff(t *testing.T) {
	env := testhelper.Setup(t)
	// test writes: the CLI suspension is the action whose audit actor the test asserts
	_, err := testhelper.Module[*suspension.Suspender](env).Suspend(t.Context(), fixtures.AcmeID, suspension.SuspendInput{By: suspension.CLI, Reason: "abuse"})
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionWorkspaceSuspend)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, gotTargets)
	assert.Equal(t, siteapi.AuditActorKindStaff, got[0].Actor.Kind)
	assert.Equal(t, "Sphericon staff", got[0].Actor.Name.Value)
	assert.True(t, got[0].Actor.ID.IsNull())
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

	entries := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionWorkspaceSuspend)
	targets := auditTargetIDs(entries)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindSystem, entries[0].Actor.Kind)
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

// Every explicit path is driven here and the actions that reached the log are compared
// with events.ExplicitAuditActions, so a new explicit path cannot be forgotten: either
// it is added to the list (and driven below) or this test fails. An explicit entry is
// recorded one way, events.RecordAudit in the transaction of the change (or Bus.RecordAuditIn,
// which records it through that transaction's publisher), and the call-site scan catches such a
// call in a file this list does not know about.
func TestExplicitAuditPathsAreAllListed(t *testing.T) {
	registry := checkRotationRegistry(t)
	require.NoError(t, registry.Register(&integrationstest.CustomerFeed{}))
	env, fake := signinEnv(t, testhelper.WithProviderExecutor(registry),
		testhelper.WithConfig(func(c *config.Config) { c.BootstrapToken = "bootstrap-secret" }))
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// test writes: the bootstrap is one of the explicit audit paths the test walks
	_, err := env.ExternalWithBootstrapToken(t, "bootstrap-secret").InitialTokensCreate(ctx, &externalapi.CreateAPITokenInput{Name: "first"}) // api_token.bootstrap
	require.NoError(t, err)
	promoteMary(t, env)                              // membership.update
	deactivateReactivateAndDeleteAcmeAdmin(t, owner) // membership.deactivate, membership.reactivate, membership.delete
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

	// test writes: the contact import is one of the explicit audit paths the test walks
	_, err = env.ExternalAnchor(t).ContactsBatchUpsert(ctx, &externalapi.UpsertContactsInput{ // contact.import
		Contacts: []externalapi.UpsertContactInput{{Email: externalapi.NewOptNilEmailAddress("explicit.import@example.org")}}}, externalapi.ContactsBatchUpsertParams{})
	require.NoError(t, err)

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

	_, err = owner.SiteAuditExport(ctx, siteapi.SiteAuditExportParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}) // audit_log.export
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

	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	_, err = olga.SiteSegmentErasuresCreate(ctx, // segment.erasure
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})

	// test writes: arming the fixture email Broadcast produces a Workspace arming Audit entry
	scheduleConfirmingEmail(t, env, time.Now())

	var seen []string
	for _, ev := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		seen = append(seen, ev.Action)
	}
	seen = append(seen, exerciseStoreOrderRecovery(t)...)
	slices.Sort(seen)
	seen = slices.Compact(seen)
	// Scheduling the arming fixture also writes the ordinary auto-audited Broadcast update, and
	// creating and editing the walked Connections the auto-audited entries of their rows.
	want := append(slices.Clone(events.ExplicitAuditActions), "broadcast.update", "connection.create", "connection.update")
	slices.Sort(want)
	assert.Equal(t, want, seen)

	callSites := recordAuditCallSites(t)
	assert.Equal(t, []string{"ee/domain/insights/auditentries/export.go", "internal/domain/contacts/contactimports/run.go", "internal/domain/contacts/contacts/contacts.go", "internal/domain/contacts/contactsexport/contactsexport.go", "internal/domain/contacts/eligibility/controlgroupsetting.go", "internal/domain/contacts/unsubscribes/return_email.go", "internal/domain/identity/apitokens/bootstrap.go", "internal/domain/identity/invitations/invitations.go", "internal/domain/identity/joinlinks/joinlinks.go", "internal/domain/identity/memberships/creation.go", "internal/domain/identity/memberships/membershipsunchecked/membershipsunchecked.go", "internal/domain/identity/memberships/role_change.go", "internal/domain/identity/suspension/suspension.go", "internal/domain/identity/users/acceptance.go", "internal/domain/identity/users/users.go", "internal/domain/identity/workspaces/marketing_arming.go", "internal/domain/identity/workspaces/workspacesunchecked/workspacesunchecked.go", "internal/domain/insights/dataexport/dataexport.go", "internal/domain/orchestration/webhookendpoints/webhookendpoints.go", "internal/domain/sending/businesseventdeliveries/deliveries.go", "internal/domain/sending/connections/activity.go", "internal/domain/sending/sendingrules/sendingrules.go", "internal/usecase/contacterasure/segment.go", "internal/usecase/workspaceview/confirmedoptin.go"},
		callSites, "a new explicit RecordAudit call site: list its actions and drive them above")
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

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionAPITokenBootstrap)
	gotTargets := auditTargetIDs(got)
	require.Equal(t, []string{string(created.Response.TokenInfo.ID)}, gotTargets)
	e := got[0]
	assert.Equal(t, siteapi.AuditActorKindSystem, e.Actor.Kind)
	assert.Equal(t, "first", e.Target.Name.Value)
	diff, err := json.Marshal(e.Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"scopes":{"to":["tokens:write"]}}`, string(diff))
}

func recordAuditCallSites(t *testing.T) []string {
	t.Helper()
	root := filepath.Join("..", "..", "..")
	var sites []string
	for _, dir := range []string{"internal", "ee", "cmd"} {
		require.NoError(t, filepath.WalkDir(filepath.Join(root, dir), func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return err
			}
			src, rerr := os.ReadFile(path)
			if rerr != nil {
				return rerr
			}
			rel, relErr := filepath.Rel(root, path)
			if relErr != nil {
				return relErr
			}
			rel = filepath.ToSlash(rel)
			// Package events calls RecordAudit unqualified only on the automatic path (the
			// generated scoped-client wrappers publish through it), never an explicit entry, and
			// declares Bus.RecordAuditIn.
			if strings.HasPrefix(rel, "internal/infra/events/") {
				return nil
			}
			if strings.Contains(string(src), "events.RecordAudit(") || strings.Contains(string(src), ".RecordAuditIn(") {
				sites = append(sites, rel)
			}
			return nil
		}))
	}
	slices.Sort(sites)
	return sites
}

// A Staff member's id cannot be probed: filtering by it matches nothing, and with the
// staff member kind the id filter is ignored, on the list and on the export alike.
func TestAuditStaffIdCannotBeProbed(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.AuditProbeOwnerPiaEmail)

	list := func(p siteapi.SiteAuditListParams) int {
		p.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.AuditProbeID)
		res, err := owner.SiteAuditList(ctx, p)
		require.NoError(t, err)
		return len(res.Items)
	}
	export := func(p siteapi.SiteAuditExportParams) int {
		p.WorkspaceID = testhelper.EID[siteapi.EntityID](fixtures.AuditProbeID)
		return len(auditCSV(t, mustExport(ctx, t, owner, p))) - 1
	}
	staff := siteapi.NewOptAuditActorKind(siteapi.AuditActorKindStaff)
	probe, other := siteapi.NewOptString("4242"), siteapi.NewOptString("someone-else")

	assert.Zero(t, list(siteapi.SiteAuditListParams{ActorID: probe}), "the real id matches nothing without a kind")
	assert.Zero(t, export(siteapi.SiteAuditExportParams{ActorID: probe}))
	assert.Equal(t, 1, list(siteapi.SiteAuditListParams{ActorKind: staff, ActorID: probe}))
	assert.Equal(t, 1, list(siteapi.SiteAuditListParams{ActorKind: staff, ActorID: other}), "a wrong id changes nothing: the id is ignored")
	assert.Equal(t, 1, export(siteapi.SiteAuditExportParams{ActorKind: staff, ActorID: other}))
}

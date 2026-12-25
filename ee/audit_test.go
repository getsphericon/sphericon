package ee_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// promoteMary has Acme's owner raise the fixture member to admin (the audited seam),
// then delivers the published entry to the EE subscriber.
func promoteMary(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	// test writes: the membership role change is the audited seam under test: every caller asserts the membership.update audit entry it records, in the list, the export or the explicit audit paths
	_, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.AcmeMemberMembershipID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)
}

func auditList(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) (*siteapi.SiteAuditListOK, error) {
	t.Helper()
	return c.SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: workspaceID})
}

func auditPage(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityID) *siteapi.SiteAuditListOK {
	t.Helper()
	page, err := auditList(t, c, workspaceID)
	require.NoError(t, err, "audit list")
	return page
}

// entriesNamed works the audit jobs and returns the entries of
// one action as the Workspace's owner sees them, newest first.
func entriesNamed(t *testing.T, env *testhelper.TestEnv, ownerEmail string, workspaceID siteapi.EntityID, action string) []siteapi.AuditEntryResource {
	t.Helper()
	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)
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

// auditEntryIDs are the ids of listed Audit entries, in their order.
func auditEntryIDs(items []siteapi.AuditEntryResource) []int64 {
	return lo.Map(items, func(e siteapi.AuditEntryResource, _ int) int64 { return testhelper.Key(e.ID) })
}

// auditActions are the actions of published Audit entries, in their order.
func auditActions(entries []*events.AuditEntry) []string {
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Action })
}

// promoteMoe has Trail's owner raise Trail's member to admin, then delivers the published entry to the
// EE subscriber. Trail's log holds two entries of its own (audit_entries.yml), so a test of the log
// counts them exactly.
func promoteMoe(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.TrailOwnerTessEmail)
	// test writes: the membership role change is the audited seam under test: both callers assert the audit entry it records
	_, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.TrailID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.TrailMoeMembershipID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)
}

func TestAuditRoleChangeIsRecordedAndListed(t *testing.T) {
	env := eetest.Setup(t)
	promoteMoe(t, env)

	page := auditPage(t, env.SiteActor(t, fixtures.TrailOwnerTessEmail), testhelper.EID[siteapi.EntityID](fixtures.TrailID))
	listedIDs := auditEntryIDs(page.Items)
	assert.Equal(t, []int64{fixtures.TrailAuditEntryNewID, fixtures.TrailAuditEntryOldID}, listedIDs[1:], "the fixture entries follow the new one, newest first")
	assert.Equal(t, []string{string(siteapi.AuditActionMembershipUpdate), string(siteapi.AuditActionMembershipUpdate), "tag.create"}, actions(page.Items))
	e := page.Items[0]
	assert.Equal(t, siteapi.AuditActorKindUser, e.Actor.Kind)
	assert.Equal(t, testhelper.ID(fixtures.TrailOwnerTessID), e.Actor.ID.Value)
	assert.Equal(t, "Tess", e.Actor.Name.Value)
	assert.Equal(t, siteapi.AuditCredentialKindSession, e.Credential.Value.Kind, "Tess acted in her session in the app")
	assert.True(t, e.Credential.Value.TokenID.Null, "a session is no token")
	assert.Equal(t, "membership", e.Target.Type)
	assert.Equal(t, testhelper.ID(fixtures.TrailMoeMembershipID), e.Target.ID.Value)
	assert.Equal(t, "Moe", e.Target.Name.Value, "the target's name is snapshotted")
	assert.WithinDuration(t, time.Now(), time.Time(e.OccurredAt), time.Minute, "the time is recorded")

	diff, err := json.Marshal(e.Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"role":{"from":"member","to":"admin"}}`, string(diff))
	assert.EqualValues(t, 3, page.TotalItems, "the total counts the three entries")
	assert.EqualValues(t, 1, page.TotalPages, "the three entries fit one page")
}

func TestAuditIsNotAnEventAndHasNoSideEffectsOnProjection(t *testing.T) {
	env := eetest.Setup(t)
	before, err := env.Unscoped.Event.Query().IDs(t.Context())
	require.NoError(t, err)
	promoteMary(t, env)

	after, err := env.Unscoped.Event.Query().IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, before, after, "an Audit entry never becomes an Event")
}

func TestAuditReadIsOwnerAndAdminOnly(t *testing.T) {
	env := eetest.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	alice := env.SiteActor(t, fixtures.AdminAliceEmail)

	_, err := auditList(t, mary, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusForbidden, "a member is refused")
	_, err = auditList(t, alice, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	require.NoError(t, err, "an admin reads")

	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = auditList(t, oscar, testhelper.EID[siteapi.EntityID](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a stranger finds no workspace")
}

func TestAuditIsTenantIsolated(t *testing.T) {
	env := eetest.Setup(t)

	acmeIDs := auditEntryIDs(auditPage(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.AcmeID)).Items)
	assert.Contains(t, acmeIDs, int64(fixtures.AcmeAuditEntryID))
	assert.NotContains(t, acmeIDs, int64(fixtures.GlobexAuditEntryID), "Acme never sees Globex's entries")

	globexIDs := auditEntryIDs(auditPage(t, env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityID](fixtures.GlobexID)).Items)
	named := []int64{
		fixtures.GlobexAuditFormulaEntryID, fixtures.GlobexAuditIntegrationDeleteID, fixtures.GlobexAuditWebhookCreateID,
		fixtures.GlobexAuditIntegrationUpdateID, fixtures.GlobexAuditEntryID,
	}
	assert.Equal(t, named, lo.Filter(globexIDs, func(id int64, _ int) bool { return slices.Contains(named, id) }), "Globex sees its own fixture entries, oldest last")
	assert.NotContains(t, globexIDs, int64(fixtures.AcmeAuditEntryID), "and not Acme's")

	_, cross := auditList(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityID](fixtures.GlobexID))
	testhelper.SiteRefusal(t, cross, http.StatusNotFound, "John cannot address Globex's log")
}

func TestAuditRedeliveryDoesNotDuplicate(t *testing.T) {
	env := eetest.Setup(t)
	promoteMoe(t, env)
	env.RetryJobs(t, eetest.EditionJobs...) // river redelivers the same envelope
	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)

	page := auditPage(t, env.SiteActor(t, fixtures.TrailOwnerTessEmail), testhelper.EID[siteapi.EntityID](fixtures.TrailID))
	assert.Equal(t, []int64{fixtures.TrailAuditEntryNewID, fixtures.TrailAuditEntryOldID}, auditEntryIDs(page.Items)[1:], "one new entry beside the fixture entries")
	assert.Equal(t, siteapi.AuditActionMembershipUpdate, page.Items[0].Action)
}

func TestAuditWithoutLicenseStoresNothingAndChangesNoBehaviour(t *testing.T) {
	env := eetest.Setup(t, eetest.WithoutLicense())
	owner := env.SiteActor(t, fixtures.TrailOwnerTessEmail)

	// The mutation behaves as before: it succeeds and the role changes.
	// test writes: the change whose Audit entry is not stored is the operation under test.
	updated, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.TrailID), MembershipID: testhelper.EID[siteapi.EntityID](fixtures.TrailMoeMembershipID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleAdmin, updated.Role)

	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)
	stored, err := env.Unscoped.AuditEntry.Query().Where(auditentry.WorkspaceID(fixtures.TrailID)).Order(ent.Asc(auditentry.FieldID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.TrailAuditEntryOldID, fixtures.TrailAuditEntryNewID}, stored, "nothing was stored for the change")

	_, err = auditList(t, owner, testhelper.EID[siteapi.EntityID](fixtures.TrailID))
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired, "the page is unavailable")
}

func TestAuditPaginatesByNumber(t *testing.T) {
	env := eetest.Setup(t)
	owner := env.SiteActor(t, fixtures.TrailOwnerTessEmail)
	ctx := t.Context()
	trail := testhelper.EID[siteapi.EntityID](fixtures.TrailID)
	for _, role := range []siteapi.SiteMembershipRole{siteapi.SiteMembershipRoleAdmin, siteapi.SiteMembershipRoleMember, siteapi.SiteMembershipRoleAdmin} {
		// test writes: each change publishes an Audit entry, and the pages are read over the entries published.
		_, err := owner.SiteMembershipsUpdate(ctx, &siteapi.SiteUpdateMembershipInput{Role: role},
			siteapi.SiteMembershipsUpdateParams{WorkspaceID: trail, MembershipID: testhelper.EID[siteapi.EntityID](fixtures.TrailMoeMembershipID)})
		require.NoError(t, err)
	}
	env.PerformEnqueuedJobs(t, eetest.EditionJobs...)

	// Trail's log is the three new entries, newest first, and its two fixture entries: pages of two.
	read := func(page int32) *siteapi.SiteAuditListOK {
		res, err := owner.SiteAuditList(ctx, siteapi.SiteAuditListParams{WorkspaceID: trail, Page: siteapi.NewOptInt32(page), PageSize: siteapi.NewOptInt32(2)})
		require.NoError(t, err)
		return res
	}
	first, second, third, past := read(1), read(2), read(3), read(4)

	assert.Equal(t, []string{"membership.update", "membership.update"}, actions(first.Items), "the two newest of the three new entries")
	assert.Greater(t, testhelper.Key(first.Items[0].ID), testhelper.Key(first.Items[1].ID), "newest first")
	assert.Equal(t, int64(fixtures.TrailAuditEntryNewID), testhelper.Key(second.Items[1].ID), "the oldest new entry, then the newer fixture entry")
	assert.Equal(t, "membership.update", string(second.Items[0].Action))
	assert.Equal(t, []int64{fixtures.TrailAuditEntryOldID}, auditEntryIDs(third.Items), "the last page")
	assert.Empty(t, past.Items, "a page past the last is empty")
	for _, page := range []*siteapi.SiteAuditListOK{first, second, third, past} {
		assert.EqualValues(t, 5, page.TotalItems, "every page carries the total")
		assert.EqualValues(t, 3, page.TotalPages)
	}

	_, err := owner.SiteAuditList(ctx, siteapi.SiteAuditListParams{WorkspaceID: trail, PageSize: siteapi.NewOptInt32(101)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
	_, err = owner.SiteAuditList(ctx, siteapi.SiteAuditListParams{WorkspaceID: trail, Page: siteapi.NewOptInt32(0)})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

func TestAuditStaffSuspensionShowsOnlySphericonStaff(t *testing.T) {
	env := eetest.Setup(t)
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
	env := eetest.Setup(t)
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

// A Staff member's id cannot be probed: filtering by it matches nothing, and with the
// staff member kind the id filter is ignored, on the list and on the export alike.
func TestAuditStaffIdCannotBeProbed(t *testing.T) {
	env := eetest.Setup(t)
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

// An explicit entry of the Edition is recorded in one place, the export, which the export's tests drive.
func TestTheEditionsExplicitAuditPathsAreAllListed(t *testing.T) {
	callSites := testhelper.RecordAuditCallSites(t, "..", "ee")

	assert.Equal(t, []string{"ee/domain/insights/auditentries/export.go"}, callSites, "a new explicit RecordAudit call site: list it and test its entry")
}

func TestAuditEntriesOfTheDeletedUserKeepTheirIdAndName(t *testing.T) {
	env := eetest.Setup(t)
	// test writes: the proof is the step a deletion needs
	proof, err := env.SiteActor(t, fixtures.MemberMaryEmail).SiteUserPasswordProofsCreate(t.Context(),
		&siteapi.SitePasswordProofInput{CurrentPassword: fixtures.MemberMaryPassword})
	require.NoError(t, err)
	session, err := http.ParseSetCookie(proof.SetCookie)
	require.NoError(t, err)
	// test writes: the User's deletion is the operation under test
	_, err = env.SiteWithToken(t, session.Value).SiteUserDeleteMe(t.Context())
	require.NoError(t, err)

	got := entriesNamed(t, env, fixtures.OwnerJohnEmail, testhelper.EID[siteapi.EntityID](fixtures.AcmeID), events.ActionMembershipDelete)

	targets := auditTargetIDs(got)
	require.Equal(t, []string{testhelper.ID(fixtures.AcmeMemberMembershipID)}, targets)
	assert.Equal(t, siteapi.AuditActorKindUser, got[0].Actor.Kind)
	assert.Equal(t, fixtures.MemberMaryName, got[0].Actor.Name.Value)
	assert.Equal(t, testhelper.ID(fixtures.MemberMaryID), got[0].Actor.ID.Value)
}

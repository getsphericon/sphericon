package site_test

import (
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// promoteMary has Acme's owner raise the fixture member to admin (the audited seam),
// then delivers the published entry to the EE subscriber.
func promoteMary(t *testing.T, env *testhelper.TestEnv) {
	t.Helper()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	_, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.AcmeMemberMembershipID)})
	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
}

func auditList(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityId) (*siteapi.AuditEntryList, error) {
	t.Helper()
	return c.SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceId: workspaceID})
}

func auditPage(t *testing.T, c *siteapi.Client, workspaceID siteapi.EntityId) *siteapi.AuditEntryList {
	t.Helper()
	page, err := auditList(t, c, workspaceID)
	require.NoError(t, err, "audit list")
	return page
}

// auditEntryIDs are the ids of listed Audit entries, in their order.
func auditEntryIDs(items []siteapi.AuditEntryResource) []int64 {
	return lo.Map(items, func(e siteapi.AuditEntryResource, _ int) int64 { return testhelper.Key(e.ID) })
}

// auditActions are the actions of published Audit entries, in their order.
func auditActions(entries []*events.AuditEntry) []string {
	return lo.Map(entries, func(e *events.AuditEntry, _ int) string { return e.Action })
}

func TestAuditRoleChangeIsRecordedAndListed(t *testing.T) {
	env := testhelper.Setup(t)
	promoteMary(t, env)

	page := auditPage(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	listedActions := actions(page.Items)
	require.Equal(t, []string{string(siteapi.AuditActionMembershipUpdate), fixtures.AcmeAuditEntryAction}, listedActions,
		"the new entry and the fixture entry")
	assert.Equal(t, testhelper.EID[siteapi.EntityId](fixtures.AcmeAuditEntryID), page.Items[1].ID, "the fixture entry is the older one")
	e := page.Items[0]
	assert.Equal(t, siteapi.AuditActorKindUser, e.Actor.Kind)
	assert.Equal(t, testhelper.ID(fixtures.OwnerJohnID), e.Actor.ID.Value)
	assert.Equal(t, "John", e.Actor.Name.Value)
	assert.Equal(t, siteapi.AuditCredentialKindSession, e.Credential.Value.Kind, "John acted in his session in the app")
	assert.True(t, e.Credential.Value.TokenId.Null, "a session is no token")
	assert.Equal(t, "membership", e.Target.Type)
	assert.Equal(t, testhelper.ID(fixtures.AcmeMemberMembershipID), e.Target.ID.Value)
	assert.Equal(t, "Mary", e.Target.Name.Value, "the target's name is snapshotted")
	assert.WithinDuration(t, time.Now(), time.Time(e.OccurredAt), time.Minute, "the time is recorded")

	diff, err := json.Marshal(e.Diff.Value)
	require.NoError(t, err)
	assert.JSONEq(t, `{"role":{"from":"member","to":"admin"}}`, string(diff))
	assert.True(t, page.NextCursor.IsNull(), "one entry fits one page")
}

func TestAuditIsNotAnEventAndHasNoSideEffectsOnProjection(t *testing.T) {
	env := testhelper.Setup(t)
	before, err := env.Unscoped.Event.Query().IDs(t.Context())
	require.NoError(t, err)
	promoteMary(t, env)

	after, err := env.Unscoped.Event.Query().IDs(t.Context())
	require.NoError(t, err)
	assert.ElementsMatch(t, before, after, "an Audit entry never becomes an Event")
}

func TestAuditReadIsOwnerAndAdminOnly(t *testing.T) {
	env := testhelper.Setup(t)
	mary := env.SiteActor(t, fixtures.MemberMaryEmail)

	alice := env.SiteActor(t, fixtures.AdminAliceEmail)

	_, err := auditList(t, mary, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusForbidden, "a member is refused")
	_, err = auditList(t, alice, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	require.NoError(t, err, "an admin reads")

	oscar := env.SiteActor(t, fixtures.OutsiderOscarEmail)
	_, err = auditList(t, oscar, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusNotFound, "a stranger finds no workspace")
}

func TestAuditIsTenantIsolated(t *testing.T) {
	env := testhelper.Setup(t)

	acme := auditPage(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	acmeIDs := auditEntryIDs(acme.Items)
	require.Equal(t, []int64{fixtures.AcmeAuditEntryID}, acmeIDs, "Acme never sees Globex's entries")

	globex := auditPage(t, env.SiteActor(t, fixtures.OwnerJaneEmail), testhelper.EID[siteapi.EntityId](fixtures.GlobexID))
	globexIDs := auditEntryIDs(globex.Items)
	require.Equal(t, []int64{
		fixtures.GlobexAuditFormulaEntryID, fixtures.GlobexAuditIntegrationDeleteID, fixtures.GlobexAuditWebhookCreateID,
		fixtures.GlobexAuditIntegrationUpdateID, fixtures.GlobexAuditEntryID,
	}, globexIDs, "Globex sees only its own fixture entries, not Acme's, oldest last")

	_, cross := auditList(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.GlobexID))
	testhelper.SiteRefusal(t, cross, http.StatusNotFound, "John cannot address Globex's log")
}

func TestAuditRedeliveryDoesNotDuplicate(t *testing.T) {
	env := testhelper.Setup(t)
	promoteMary(t, env)
	env.RetryJobs(t, testhelper.EditionJobs...) // river redelivers the same envelope
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	page := auditPage(t, env.SiteActor(t, fixtures.OwnerJohnEmail), testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	listedActions := actions(page.Items)
	assert.Equal(t, []string{string(siteapi.AuditActionMembershipUpdate), fixtures.AcmeAuditEntryAction}, listedActions)
	assert.Equal(t, testhelper.EID[siteapi.EntityId](fixtures.AcmeAuditEntryID), page.Items[1].ID, "one new entry beside the fixture entry")
}

func TestAuditWithoutLicenseStoresNothingAndChangesNoBehaviour(t *testing.T) {
	env := testhelper.Setup(t, testhelper.WithoutLicense())
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)

	// The mutation behaves as before: it succeeds and the role changes.
	updated, err := owner.SiteMembershipsUpdate(t.Context(),
		&siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleAdmin},
		siteapi.SiteMembershipsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.AcmeMemberMembershipID)})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteMembershipRoleAdmin, updated.Role)

	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	stored, err := env.Unscoped.AuditEntry.Query().Where(auditentry.WorkspaceID(fixtures.AcmeID)).IDs(t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{fixtures.AcmeAuditEntryID}, stored, "nothing was stored for the change")

	_, err = auditList(t, owner, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	testhelper.SiteRefusal(t, err, http.StatusPaymentRequired, "the page is unavailable")
}

func TestAuditCursorPaginates(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	for _, role := range []siteapi.SiteMembershipRole{siteapi.SiteMembershipRoleAdmin, siteapi.SiteMembershipRoleMember, siteapi.SiteMembershipRoleAdmin} {
		_, err := owner.SiteMembershipsUpdate(ctx, &siteapi.SiteUpdateMembershipInput{Role: role},
			siteapi.SiteMembershipsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(fixtures.AcmeMemberMembershipID)})
		require.NoError(t, err)
	}
	env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	all := auditPage(t, owner, testhelper.EID[siteapi.EntityId](fixtures.AcmeID))
	allActions := actions(all.Items)
	require.Equal(t, []string{
		string(siteapi.AuditActionMembershipUpdate), string(siteapi.AuditActionMembershipUpdate), string(siteapi.AuditActionMembershipUpdate),
		fixtures.AcmeAuditEntryAction,
	}, allActions, "three new entries and the fixture entry")
	// The log lists Acme's entries newest first, which is by id.
	stored, err := env.Unscoped.AuditEntry.Query().Where(auditentry.WorkspaceID(fixtures.AcmeID)).Order(ent.Desc(auditentry.FieldID)).IDs(ctx)
	require.NoError(t, err)

	first, err := owner.SiteAuditList(ctx, siteapi.SiteAuditListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Limit: siteapi.NewOptInt32(2)})
	require.NoError(t, err)
	p1 := first
	p1IDs := auditEntryIDs(p1.Items)
	require.Equal(t, stored[:2], p1IDs)
	require.False(t, p1.NextCursor.IsNull())

	second, err := owner.SiteAuditList(ctx, siteapi.SiteAuditListParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Limit: siteapi.NewOptInt32(2), Cursor: siteapi.NewOptString(p1.NextCursor.Value),
	})
	require.NoError(t, err)
	p2 := second
	p2IDs := auditEntryIDs(p2.Items)
	require.Equal(t, stored[2:], p2IDs, "the remaining entries")
	assert.Empty(t, p2.NextCursor.Value, "last page")
	assert.NotEqual(t, p1.Items[1].ID, p2.Items[0].ID)

	_, err = owner.SiteAuditList(ctx, siteapi.SiteAuditListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), Cursor: siteapi.NewOptString("nope")})
	testhelper.SiteRefusal(t, err, http.StatusBadRequest)
}

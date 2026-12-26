package workspaceoversight_test

import (
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The stored Audit row keeps the real Staff member id (the platform's own trail); only the
// customer's view of it says "Sphericon staff".
func TestTheStoredAuditRowsKeepTheStaffIdWhileTheCustomerSeesStaff(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	h.suspend(t, c, fixtures.AcmeID, "abuse report")
	h.unsuspend(t, c, fixtures.AcmeID)
	h.env.PerformEnqueuedJobs(t, eetest.EditionJobs...)

	stored := h.env.DB.Scoped(fixtures.AcmeID).AuditEntry().Query().
		Where(auditentry.ActionIn(events.ActionWorkspaceSuspend, events.ActionWorkspaceUnsuspend)).AllX(t.Context())
	storedActions := lo.Map(stored, func(e *ent.AuditEntry, _ int) string { return e.Action })
	require.ElementsMatch(t, []string{events.ActionWorkspaceSuspend, events.ActionWorkspaceUnsuspend}, storedActions)
	for _, e := range stored {
		require.NotNil(t, e.ActorID, e.Action)
		assert.Equal(t, strconv.Itoa(fixtures.StaffEnrolledID), *e.ActorID, e.Action)
	}

	res, err := h.env.SiteActor(t, fixtures.OwnerJohnEmail).SiteAuditList(t.Context(), siteapi.SiteAuditListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	page := res
	suspensions := lo.Filter(page.Items, func(e siteapi.AuditEntryResource, _ int) bool {
		return e.Action == events.ActionWorkspaceSuspend || e.Action == events.ActionWorkspaceUnsuspend
	})
	for _, e := range suspensions {
		assert.Equal(t, "Sphericon staff", e.Actor.Name.Value, e.Action)
		assert.True(t, e.Actor.ID.IsNull(), e.Action)
	}
	shownActions := lo.Map(suspensions, func(e siteapi.AuditEntryResource, _ int) string { return string(e.Action) })
	assert.Equal(t, []string{events.ActionWorkspaceUnsuspend, events.ActionWorkspaceSuspend}, shownActions, "newest first")
}

func TestTheConsoleShowsSystemAndCLISuspensionsWithoutAnActorId(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID int64
		kind        staffeeapi.StaffSuspensionActorKind
	}{
		"system": {fixtures.NakatomiID, staffeeapi.StaffSuspensionActorKindSystem},
		"cli":    {fixtures.SiriusID, staffeeapi.StaffSuspensionActorKindCli},
	} {
		t.Run(name, func(t *testing.T) {
			h := newHarness(t)
			c, _ := h.staffSession(t)

			ws, err := h.getWorkspace(t, c, tc.workspaceID)
			require.NoError(t, err)
			require.False(t, ws.Suspension.Null)
			assert.Equal(t, tc.kind, ws.Suspension.Value.Actor.Kind)
			assert.True(t, ws.Suspension.Value.Actor.ID.IsNull(), "no actor id")
			assert.Equal(t, "complaint rate", ws.Suspension.Value.Reason.Value)
		})
	}
}

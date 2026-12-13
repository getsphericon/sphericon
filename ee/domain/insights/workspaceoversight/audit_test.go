package workspaceoversight_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func (h *harness) auditEntries(t *testing.T, c *staffeeapi.Client, workspaceID int64, params staffeeapi.StaffWorkspaceAuditListParams) (*staffeeapi.StaffAuditEntryList, error) {
	t.Helper()
	params.WorkspaceId = testhelper.EID[staffeeapi.EntityId](workspaceID)
	return c.StaffWorkspaceAuditList(t.Context(), params)
}

func (h *harness) auditPage(t *testing.T, c *staffeeapi.Client, workspaceID int64, params staffeeapi.StaffWorkspaceAuditListParams) *staffeeapi.StaffAuditEntryList {
	t.Helper()
	page, err := h.auditEntries(t, c, workspaceID, params)
	require.NoError(t, err, "an audit page")
	return page
}

// auditEntryIDs is the ids of a page of audit entries, in the page's order.
func auditEntryIDs(items []staffeeapi.StaffAuditEntryResource) []staffeeapi.EntityId {
	return lo.Map(items, func(e staffeeapi.StaffAuditEntryResource, _ int) staffeeapi.EntityId { return e.ID })
}

// globexNewestFirst are the fixture audit entries of Globex, newest first: the Workspace holds
// no others.
var globexNewestFirst = []int64{fixtures.GlobexAuditFormulaEntryID, fixtures.GlobexAuditIntegrationDeleteID, fixtures.GlobexAuditWebhookCreateID, fixtures.GlobexAuditIntegrationUpdateID, fixtures.GlobexAuditEntryID}

func TestTheWorkspaceAuditLogListsThatWorkspacesEntriesNewestFirst(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	page := h.auditPage(t, c, fixtures.GlobexID, staffeeapi.StaffWorkspaceAuditListParams{})

	ids := make([]int64, 0, len(page.Items))
	for _, e := range page.Items {
		ids = append(ids, testhelper.Key(e.ID))
	}
	assert.Equal(t, globexNewestFirst, ids, "only Globex's entries, newest first")
	assert.True(t, page.NextCursor.IsNull())
	assert.Equal(t, staffeeapi.AuditActionTagCreate, page.Items[0].Action)
}

func TestTheWorkspaceAuditLogFiltersBeforePaging(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	page := h.auditPage(t, c, fixtures.InitechID, staffeeapi.StaffWorkspaceAuditListParams{Limit: staffeeapi.NewOptInt32(1), Action: staffeeapi.NewOptString(string(staffeeapi.AuditActionWorkspaceSuspend))})
	require.Equal(t, []staffeeapi.EntityId{testhelper.EID[staffeeapi.EntityId](fixtures.InitechAuditStaffSuspendID)}, auditEntryIDs(page.Items))
	require.True(t, page.NextCursor.IsNull())
}

func TestTheWorkspaceAuditLogIsPaginatedByCursor(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	first := h.auditPage(t, c, fixtures.GlobexID, staffeeapi.StaffWorkspaceAuditListParams{Limit: staffeeapi.NewOptInt32(2)})
	require.Equal(t, []staffeeapi.EntityId{testhelper.EID[staffeeapi.EntityId](globexNewestFirst[0]), testhelper.EID[staffeeapi.EntityId](globexNewestFirst[1])}, auditEntryIDs(first.Items))
	cursor, ok := first.NextCursor.Get()
	require.True(t, ok)

	second := h.auditPage(t, c, fixtures.GlobexID, staffeeapi.StaffWorkspaceAuditListParams{
		Limit: staffeeapi.NewOptInt32(2), Cursor: staffeeapi.NewOptString(cursor),
	})

	assert.Equal(t, []staffeeapi.EntityId{testhelper.EID[staffeeapi.EntityId](globexNewestFirst[2]), testhelper.EID[staffeeapi.EntityId](globexNewestFirst[3])}, auditEntryIDs(second.Items))
}

func TestAStaffMembersEntryShowsAsSphericonStaffWithoutTheStaffId(t *testing.T) {
	h := newHarness(t)
	c, cookie := h.staffSession(t)

	page := h.auditPage(t, c, fixtures.InitechID, staffeeapi.StaffWorkspaceAuditListParams{})

	ids := auditEntryIDs(page.Items)
	require.Equal(t, []staffeeapi.EntityId{testhelper.EID[staffeeapi.EntityId](fixtures.InitechAuditUserTagID), testhelper.EID[staffeeapi.EntityId](fixtures.InitechAuditStaffSuspendID)}, ids)
	staff := page.Items[1]
	assert.Equal(t, staffeeapi.StaffAuditActorKindStaff, staff.Actor.Kind)
	assert.Equal(t, "Sphericon staff", staff.Actor.Name.Value)
	assert.True(t, staff.Actor.ID.IsNull(), "no StaffMember id")

	rec := get(t, h.env.Server, "/staff/workspaces/"+testhelper.ID(fixtures.InitechID)+"/audit-entries", cookie)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "op-fixture")
	assert.NotContains(t, rec.Body.String(), "Jane Staff")
}

func TestTheWorkspaceAuditLogRefusesABadCursorAndAnUnknownWorkspace(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := h.auditEntries(t, c, fixtures.GlobexID, staffeeapi.StaffWorkspaceAuditListParams{Cursor: staffeeapi.NewOptString("nope")})
	testhelper.StaffeeRefusal(t, err, http.StatusBadRequest)

	_, err = h.auditEntries(t, c, 999999, staffeeapi.StaffWorkspaceAuditListParams{})
	testhelper.StaffeeRefusal(t, err, http.StatusNotFound)
}

func TestTheWorkspaceAuditLogRequiresAnStaffSession(t *testing.T) {
	h := newHarness(t)
	userToken := h.env.SiteToken(t, fixtures.OwnerJohnEmail, nil)
	path := "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/audit-entries"

	anonymous := get(t, h.env.Server, path)
	assert.Equal(t, http.StatusUnauthorized, anonymous.Code)
	asUser := get(t, h.env.Server, path, testhelper.RequestCookie("JWT", userToken))
	assert.Equal(t, http.StatusUnauthorized, asUser.Code)
}

func TestTheWorkspaceAuditLogAnswers404WithoutTheStaffLicense(t *testing.T) {
	h := newHarness(t, testhelper.WithoutLicense())

	rec := get(t, h.env.Server, "/staff/workspaces/"+testhelper.ID(fixtures.AcmeID)+"/audit-entries")
	assert.Equal(t, http.StatusNotFound, rec.Code)
}

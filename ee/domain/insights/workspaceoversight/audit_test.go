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

func (h *harness) auditEntries(t *testing.T, c *staffeeapi.Client, workspaceID int64, params staffeeapi.StaffWorkspaceAuditListParams) (*staffeeapi.StaffWorkspaceAuditListOK, error) {
	t.Helper()
	params.WorkspaceID = testhelper.EID[staffeeapi.EntityID](workspaceID)
	return c.StaffWorkspaceAuditList(t.Context(), params)
}

func (h *harness) auditPage(t *testing.T, c *staffeeapi.Client, workspaceID int64, params staffeeapi.StaffWorkspaceAuditListParams) *staffeeapi.StaffWorkspaceAuditListOK {
	t.Helper()
	page, err := h.auditEntries(t, c, workspaceID, params)
	require.NoError(t, err, "an audit page")
	return page
}

// auditEntryIDs is the ids of a page of audit entries, in the page's order.
func auditEntryIDs(items []staffeeapi.StaffAuditEntryResource) []staffeeapi.EntityID {
	return lo.Map(items, func(e staffeeapi.StaffAuditEntryResource, _ int) staffeeapi.EntityID { return e.ID })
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
	assert.EqualValues(t, 5, page.TotalItems)
	assert.Equal(t, staffeeapi.AuditActionTagCreate, page.Items[0].Action)
}

func TestTheWorkspaceAuditLogFiltersBeforePaging(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	page := h.auditPage(t, c, fixtures.InitechID, staffeeapi.StaffWorkspaceAuditListParams{PageSize: staffeeapi.NewOptInt32(1), Action: staffeeapi.NewOptString(string(staffeeapi.AuditActionWorkspaceSuspend))})
	require.Equal(t, []staffeeapi.EntityID{testhelper.EID[staffeeapi.EntityID](fixtures.InitechAuditStaffSuspendID)}, auditEntryIDs(page.Items))
	require.EqualValues(t, 1, page.TotalItems, "the total counts the entries of the action")
}

func TestTheWorkspaceAuditLogIsPaginatedByNumber(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	ids := func(ns ...int64) []staffeeapi.EntityID {
		return lo.Map(ns, func(n int64, _ int) staffeeapi.EntityID { return testhelper.EID[staffeeapi.EntityID](n) })
	}
	read := func(page int32) *staffeeapi.StaffWorkspaceAuditListOK {
		return h.auditPage(t, c, fixtures.GlobexID, staffeeapi.StaffWorkspaceAuditListParams{Page: staffeeapi.NewOptInt32(page), PageSize: staffeeapi.NewOptInt32(2)})
	}

	first, second, third, past := read(1), read(2), read(3), read(4)

	assert.Equal(t, ids(globexNewestFirst[:2]...), auditEntryIDs(first.Items))
	assert.Equal(t, ids(globexNewestFirst[2:4]...), auditEntryIDs(second.Items))
	assert.Equal(t, ids(globexNewestFirst[4:]...), auditEntryIDs(third.Items))
	assert.Empty(t, past.Items, "a page past the last is empty")
	for _, page := range []*staffeeapi.StaffWorkspaceAuditListOK{first, second, third, past} {
		assert.EqualValues(t, 5, page.TotalItems)
		assert.EqualValues(t, 3, page.TotalPages)
	}
}

func TestAStaffMembersEntryShowsAsSphericonStaffWithoutTheStaffId(t *testing.T) {
	h := newHarness(t)
	c, cookie := h.staffSession(t)

	page := h.auditPage(t, c, fixtures.InitechID, staffeeapi.StaffWorkspaceAuditListParams{})

	ids := auditEntryIDs(page.Items)
	require.Equal(t, []staffeeapi.EntityID{testhelper.EID[staffeeapi.EntityID](fixtures.InitechAuditUserTagID), testhelper.EID[staffeeapi.EntityID](fixtures.InitechAuditStaffSuspendID)}, ids)
	staff := page.Items[1]
	assert.Equal(t, staffeeapi.StaffAuditActorKindStaff, staff.Actor.Kind)
	assert.Equal(t, "Sphericon staff", staff.Actor.Name.Value)
	assert.True(t, staff.Actor.ID.IsNull(), "no StaffMember id")

	rec := get(t, h.env.Server, "/staff/workspaces/"+testhelper.ID(fixtures.InitechID)+"/audit-entries", cookie)
	require.Equal(t, http.StatusOK, rec.Code)
	assert.NotContains(t, rec.Body.String(), "op-fixture")
	assert.NotContains(t, rec.Body.String(), "Jane Staff")
}

func TestTheWorkspaceAuditLogRefusesAPageSizeOverTheMaximumAndAnUnknownWorkspace(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := h.auditEntries(t, c, fixtures.GlobexID, staffeeapi.StaffWorkspaceAuditListParams{PageSize: staffeeapi.NewOptInt32(101)})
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

package workspaceoversight_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ee/eetest"
	serviceapi "github.com/getsphericon/sphericon/ee/gen/service"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffWorkspaceViewingDoesNotAuthorizeChangesOrIndependentReads(t *testing.T) {
	h := newHarness(t)
	cookie := h.signedIn(t, fixtures.StaffAlsoCustomerEmail)
	c := eetest.StaffWithToken(t, h.env, cookie.Value)
	id := testhelper.EID[staffeeapi.EntityID](fixtures.AcmeID)
	_, err := c.StaffWorkspacesList(t.Context(), staffeeapi.StaffWorkspacesListParams{})
	require.NoError(t, err)
	_, err = c.StaffWorkspacesGet(t.Context(), staffeeapi.StaffWorkspacesGetParams{WorkspaceID: id})
	require.NoError(t, err)

	refused := []func() error{
		func() error {
			// test writes: the suspend is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesSuspend(t.Context(), &staffeeapi.StaffSuspendInput{Reason: "review"}, staffeeapi.StaffWorkspacesSuspendParams{WorkspaceID: id}))
		},
		func() error {
			// test writes: the unsuspend is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesUnsuspend(t.Context(), staffeeapi.StaffWorkspacesUnsuspendParams{WorkspaceID: id}))
		},
		func() error {
			// test writes: the exempt is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesExempt(t.Context(), staffeeapi.StaffWorkspacesExemptParams{WorkspaceID: id}))
		},
		func() error {
			// test writes: the unexempt is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesUnexempt(t.Context(), staffeeapi.StaffWorkspacesUnexemptParams{WorkspaceID: id}))
		},
		func() error {
			// test writes: the Send cap change is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesSetSendCap(t.Context(), &staffeeapi.StaffSendCapInput{PerDay: 500}, staffeeapi.StaffWorkspacesSetSendCapParams{WorkspaceID: id}))
		},
		func() error {
			// test writes: the Send cap clearing is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesClearSendCap(t.Context(), staffeeapi.StaffWorkspacesClearSendCapParams{WorkspaceID: id}))
		},
		func() error {
			return testhelper.ErrOf(c.StaffWorkspaceAuditList(t.Context(), staffeeapi.StaffWorkspaceAuditListParams{WorkspaceID: id}))
		},
		func() error { return testhelper.ErrOf(c.StaffSignUpSurveyCounts(t.Context())) },
		func() error {
			return testhelper.ErrOf(c.StaffSignUpSurveyGet(t.Context(), staffeeapi.StaffSignUpSurveyGetParams{UserID: testhelper.EID[staffeeapi.EntityID](fixtures.OwnerJohnID)}))
		},
		func() error {
			// test writes: the hold set is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesSetHold(t.Context(), staffHoldInput(h), staffeeapi.StaffWorkspacesSetHoldParams{WorkspaceID: id, HoldKey: "review"}))
		},
		func() error {
			// test writes: the hold clear is the operation under test: the grants decide whether it is allowed
			return testhelper.ErrOf(c.StaffWorkspacesClearHold(t.Context(), staffeeapi.StaffWorkspacesClearHoldParams{WorkspaceID: id, HoldKey: "review"}))
		},
	}
	for _, call := range refused {
		eetest.StaffRefusal(t, call(), http.StatusForbidden)
	}
}

func TestStaffCanSetAndClearItsOwnHold(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	const key = "staff-review"

	set := h.setStaffHold(t, c, key)
	require.True(t, set.Changed)
	hold, found := lo.Find(h.workspaceDetail(t, c, fixtures.AcmeID).Holds, func(row staffeeapi.StaffHold) bool {
		return row.Key == key
	})
	require.True(t, found)
	require.True(t, hold.SetByCurrentStaff.Value)
	own, err := c.StaffWorkspacesGetHold(t.Context(), staffeeapi.StaffWorkspacesGetHoldParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](fixtures.AcmeID), HoldKey: key})
	require.NoError(t, err)
	require.Equal(t, hold, *own, "the hold has its own GET, which reads what the detail lists")
	same := h.setStaffHold(t, c, key)
	require.False(t, same.Changed)

	cleared := clearStaffHold(t, c, key)
	require.True(t, cleared.Changed)
	_, gone := c.StaffWorkspacesGetHold(t.Context(), staffeeapi.StaffWorkspacesGetHoldParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](fixtures.AcmeID), HoldKey: key})
	eetest.StaffRefusal(t, gone, http.StatusNotFound)
	again := clearStaffHold(t, c, key)
	require.False(t, again.Changed)

	h.env.PerformEnqueuedJobs(t, eetest.EditionJobs...)
	audit := h.auditPage(t, c, fixtures.AcmeID, staffeeapi.StaffWorkspaceAuditListParams{})
	actions := lo.FilterMap(audit.Items, func(entry staffeeapi.StaffAuditEntryResource, _ int) (staffeeapi.AuditAction, bool) {
		return entry.Action, entry.Target.Name.Value == key && entry.Actor.Kind == staffeeapi.StaffAuditActorKindStaff
	})
	require.ElementsMatch(t, []staffeeapi.AuditAction{staffeeapi.AuditActionHoldCreate, staffeeapi.AuditActionHoldDelete}, actions)
}

func TestStaffHoldKeysStayWithTheirSetters(t *testing.T) {
	h := newHarness(t)
	console, _ := h.staffSession(t)
	key := "shared-review"

	serviceHold := h.setHold(t, key, time.Hour)
	require.True(t, serviceHold.Changed)
	h.setStaffHold(t, console, key)

	peer := h.signedIn(t, fixtures.StaffWorkspaceOversightEmail)
	peerClient := eetest.StaffWithToken(t, h.env, peer.Value)
	unknown := clearStaffHold(t, peerClient, key)
	require.False(t, unknown.Changed)
	h.setStaffHold(t, peerClient, key)

	all := h.acmeHolds(t, console)
	withKey := holdsWithKey(all, key)
	byFirstStaff, firstFound := lo.Find(withKey, func(hold staffeeapi.StaffHold) bool { return hold.SetByCurrentStaff.Value })
	require.True(t, firstFound)
	byService, serviceFound := lo.Find(withKey, func(hold staffeeapi.StaffHold) bool { return hold.SetBy == serviceHold.Hold.SetBy })
	require.True(t, serviceFound)
	peerView := h.acmeHolds(t, peerClient)
	byPeer, peerFound := lo.Find(peerView, func(hold staffeeapi.StaffHold) bool { return hold.Key == key && hold.SetByCurrentStaff.Value })
	require.True(t, peerFound)
	assert.ElementsMatch(t, []staffeeapi.NilEntityID{byFirstStaff.ID, byService.ID, byPeer.ID}, idsWithKey(all, key))

	serviceList := h.listHolds(t)
	serviceWithKey := lo.Filter(serviceList, func(hold serviceapi.HoldResource, _ int) bool { return hold.Key == key })
	assert.Equal(t, []serviceapi.HoldResource{serviceHold.Hold}, serviceWithKey)
	serviceCleared := h.clearHold(t, key)
	require.True(t, serviceCleared)

	afterService := h.acmeHolds(t, console)
	assert.ElementsMatch(t, []staffeeapi.NilEntityID{byFirstStaff.ID, byPeer.ID}, idsWithKey(afterService, key))
	clearStaff := clearStaffHold(t, console, key)
	require.True(t, clearStaff.Changed)
	afterStaff := h.acmeHolds(t, console)
	assert.Equal(t, []staffeeapi.NilEntityID{byPeer.ID}, idsWithKey(afterStaff, key))
}

func TestStaffSuspensionGrantAloneCanSuspendWithoutViewingWorkspaceMetadata(t *testing.T) {
	h := newHarness(t)
	cookie := h.signedIn(t, fixtures.StaffSuspenderEmail)
	c := eetest.StaffWithToken(t, h.env, cookie.Value)
	workspace := testhelper.EID[staffeeapi.EntityID](fixtures.AcmeID)
	_, err := c.StaffWorkspacesGet(t.Context(), staffeeapi.StaffWorkspacesGetParams{WorkspaceID: workspace})
	eetest.StaffRefusal(t, err, http.StatusForbidden)

	// test writes: the suspend is the operation under test: the suspension grant alone must allow it
	res, err := c.StaffWorkspacesSuspend(t.Context(), &staffeeapi.StaffSuspendInput{Reason: "review"}, staffeeapi.StaffWorkspacesSuspendParams{WorkspaceID: workspace})
	require.NoError(t, err)
	require.True(t, res.Changed)
	// test writes: the unsuspend is the operation under test: the suspension grant alone must allow it
	_, err = c.StaffWorkspacesUnsuspend(t.Context(), staffeeapi.StaffWorkspacesUnsuspendParams{WorkspaceID: workspace})
	eetest.StaffRefusal(t, err, http.StatusForbidden)

	reader, _ := h.staffSession(t)
	detail := h.workspaceDetail(t, reader, fixtures.AcmeID)
	require.Equal(t, "review", detail.Suspension.Value.Reason.Value)
}

func TestStaffWorkspaceOversightDoesNotAuthorizeWorkspaceEvents(t *testing.T) {
	h := newHarness(t)
	staff, cookie := h.staffSession(t)
	_, err := h.getWorkspace(t, staff, fixtures.AcmeID)
	require.NoError(t, err)

	path := "/ui/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/events"
	staffOnly := get(t, h.env.Server, path, cookie)
	require.Equal(t, http.StatusUnauthorized, staffOnly.Code)

	params := siteapi.SiteEventsListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)}
	owner := h.env.SiteActor(t, fixtures.OwnerJohnEmail)
	list, err := owner.SiteEventsList(t.Context(), params)
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)

	other := h.env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = other.SiteEventsList(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func staffHoldInput(h *harness) *staffeeapi.HoldInput {
	return &staffeeapi.HoldInput{ReasonCode: "review", Message: "Review in progress", ExpiresAt: staffeeapi.Timestamp(h.clock.Now().Add(time.Hour))}
}

func (h *harness) setStaffHold(t *testing.T, c *staffeeapi.Client, key string) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	// test writes: the Staff hold set is what its callers check: that it changed, the hold the console then lists as set by this Staff member, and the audit entry
	change, err := c.StaffWorkspacesSetHold(t.Context(), staffHoldInput(h), staffeeapi.StaffWorkspacesSetHoldParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](fixtures.AcmeID), HoldKey: key})
	require.NoError(t, err)
	return change
}

func clearStaffHold(t *testing.T, c *staffeeapi.Client, key string) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	// test writes: the Staff hold clear is what its callers check: that it changed, and which holds of the key stay
	change, err := c.StaffWorkspacesClearHold(t.Context(), staffeeapi.StaffWorkspacesClearHoldParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](fixtures.AcmeID), HoldKey: key})
	require.NoError(t, err)
	return change
}

func holdsWithKey(holds []staffeeapi.StaffHold, key string) []staffeeapi.StaffHold {
	return lo.Filter(holds, func(hold staffeeapi.StaffHold, _ int) bool { return hold.Key == key })
}

// idsWithKey is the ids of the holds of key.
func idsWithKey(holds []staffeeapi.StaffHold, key string) []staffeeapi.NilEntityID {
	return lo.Map(holdsWithKey(holds, key), func(hold staffeeapi.StaffHold, _ int) staffeeapi.NilEntityID { return hold.ID })
}

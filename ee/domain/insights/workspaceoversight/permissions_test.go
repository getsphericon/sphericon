package workspaceoversight_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	serviceapi "github.com/getsphericon/sphericon/gen/service"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/staffpermission"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func TestStaffWorkspaceViewingDoesNotAuthorizeChangesOrIndependentReads(t *testing.T) {
	h := newHarness(t)
	cookie := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	c := h.env.StaffEnterpriseWithToken(t, cookie.Value)
	id := testhelper.EID[staffeeapi.EntityId](fixtures.AcmeID)
	_, err := c.StaffWorkspacesList(t.Context(), staffeeapi.StaffWorkspacesListParams{})
	require.NoError(t, err)
	_, err = c.StaffWorkspacesGet(t.Context(), staffeeapi.StaffWorkspacesGetParams{WorkspaceId: id})
	require.NoError(t, err)

	_, err = c.StaffWorkspacesSuspend(t.Context(), &staffeeapi.StaffSuspendInput{Reason: "review"}, staffeeapi.StaffWorkspacesSuspendParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffWorkspacesUnsuspend(t.Context(), staffeeapi.StaffWorkspacesUnsuspendParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffWorkspacesExempt(t.Context(), staffeeapi.StaffWorkspacesExemptParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffWorkspacesUnexempt(t.Context(), staffeeapi.StaffWorkspacesUnexemptParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffWorkspacesSetSendCap(t.Context(), &staffeeapi.StaffSendCapInput{PerDay: 500}, staffeeapi.StaffWorkspacesSetSendCapParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffWorkspacesClearSendCap(t.Context(), staffeeapi.StaffWorkspacesClearSendCapParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffWorkspaceAuditList(t.Context(), staffeeapi.StaffWorkspaceAuditListParams{WorkspaceId: id})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffSignupSurveyCounts(t.Context())
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)
	_, err = c.StaffSignupSurveyGet(t.Context(), staffeeapi.StaffSignupSurveyGetParams{UserId: testhelper.EID[staffeeapi.EntityId](fixtures.OwnerJohnID)})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)

	path := "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/holds/review"
	forbiddenSet := staffWorkspaceRequest(t, h, cookie, http.MethodPut, path, staffHoldBody(t, h))
	require.Equal(t, http.StatusForbidden, forbiddenSet.Code, forbiddenSet.Body.String())
	forbiddenClear := staffWorkspaceRequest(t, h, cookie, http.MethodDelete, path, nil)
	require.Equal(t, http.StatusForbidden, forbiddenClear.Code, forbiddenClear.Body.String())
}

func TestStaffCanSetAndClearItsOwnHold(t *testing.T) {
	h := newHarness(t)
	c, cookie := h.staffSession(t)
	path := "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/holds/staff-review"
	body := staffHoldBody(t, h)

	set := staffWorkspaceRequest(t, h, cookie, http.MethodPut, path, body)
	require.Equal(t, http.StatusOK, set.Code, set.Body.String())
	require.JSONEq(t, `{"changed": true}`, set.Body.String())
	hold, found := lo.Find(h.workspaceDetail(t, c, fixtures.AcmeID).Holds, func(row staffeeapi.StaffHold) bool {
		return row.Key == "staff-review"
	})
	require.True(t, found)
	require.True(t, hold.SetByCurrentStaff.Value)
	same := staffWorkspaceRequest(t, h, cookie, http.MethodPut, path, body)
	require.JSONEq(t, `{"changed": false}`, same.Body.String())

	cleared := staffWorkspaceRequest(t, h, cookie, http.MethodDelete, path, nil)
	require.Equal(t, http.StatusOK, cleared.Code, cleared.Body.String())
	require.JSONEq(t, `{"changed": true}`, cleared.Body.String())
	again := staffWorkspaceRequest(t, h, cookie, http.MethodDelete, path, nil)
	require.JSONEq(t, `{"changed": false}`, again.Body.String())

	h.env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)
	audit := h.auditPage(t, c, fixtures.AcmeID, staffeeapi.StaffWorkspaceAuditListParams{})
	actions := lo.FilterMap(audit.Items, func(entry staffeeapi.StaffAuditEntryResource, _ int) (staffeeapi.AuditAction, bool) {
		return entry.Action, entry.Target.Name.Value == "staff-review" && entry.Actor.Kind == staffeeapi.StaffAuditActorKindStaff
	})
	require.ElementsMatch(t, []staffeeapi.AuditAction{staffeeapi.AuditActionHoldCreate, staffeeapi.AuditActionHoldDelete}, actions)
}

func TestStaffHoldKeysStayWithTheirSetters(t *testing.T) {
	h := newHarness(t)
	console, cookie := h.staffSession(t)
	key := "shared-review"
	path := "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/holds/" + key
	body := staffHoldBody(t, h)

	serviceHold := h.setHold(t, key, time.Hour)
	require.True(t, serviceHold.Changed)
	staffHold := staffWorkspaceRequest(t, h, cookie, http.MethodPut, path, body)
	require.Equal(t, http.StatusOK, staffHold.Code, staffHold.Body.String())

	h.env.DB.StaffMember.UpdateOneID(fixtures.StaffAlsoCustomerID).
		SetPermissions([]staffpermission.Permission{staffpermission.WorkspaceHoldsWrite, staffpermission.WorkspacesRead}).
		ExecX(t.Context())
	peer := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	unknown := staffWorkspaceRequest(t, h, peer, http.MethodDelete, path, nil)
	require.JSONEq(t, `{"changed": false}`, unknown.Body.String())
	peerHold := staffWorkspaceRequest(t, h, peer, http.MethodPut, path, body)
	require.Equal(t, http.StatusOK, peerHold.Code, peerHold.Body.String())

	all := h.acmeHolds(t, console)
	withKey := lo.Filter(all, func(hold staffeeapi.StaffHold, _ int) bool { return hold.Key == key })
	byFirstStaff, firstFound := lo.Find(withKey, func(hold staffeeapi.StaffHold) bool { return hold.SetByCurrentStaff.Value })
	require.True(t, firstFound)
	byService, serviceFound := lo.Find(withKey, func(hold staffeeapi.StaffHold) bool { return hold.SetBy == serviceHold.Hold.SetBy })
	require.True(t, serviceFound)
	peerClient := h.env.StaffEnterpriseWithToken(t, peer.Value)
	peerView := h.acmeHolds(t, peerClient)
	byPeer, peerFound := lo.Find(peerView, func(hold staffeeapi.StaffHold) bool { return hold.Key == key && hold.SetByCurrentStaff.Value })
	require.True(t, peerFound)
	ids := func(hold staffeeapi.StaffHold, _ int) staffeeapi.EntityId { return hold.ID }
	assert.ElementsMatch(t, []staffeeapi.EntityId{byFirstStaff.ID, byService.ID, byPeer.ID}, lo.Map(withKey, ids))

	serviceList := h.listHolds(t)
	serviceWithKey := lo.Filter(serviceList, func(hold serviceapi.HoldResource, _ int) bool { return hold.Key == key })
	assert.Equal(t, []serviceapi.HoldResource{serviceHold.Hold}, serviceWithKey)
	serviceCleared := h.clearHold(t, key)
	require.True(t, serviceCleared)

	afterService := h.acmeHolds(t, console)
	afterServiceWithKey := lo.Filter(afterService, func(hold staffeeapi.StaffHold, _ int) bool { return hold.Key == key })
	assert.ElementsMatch(t, []staffeeapi.EntityId{byFirstStaff.ID, byPeer.ID}, lo.Map(afterServiceWithKey, ids))
	clearStaff := staffWorkspaceRequest(t, h, cookie, http.MethodDelete, path, nil)
	require.JSONEq(t, `{"changed": true}`, clearStaff.Body.String())
	afterStaff := h.acmeHolds(t, console)
	afterStaffWithKey := lo.Filter(afterStaff, func(hold staffeeapi.StaffHold, _ int) bool { return hold.Key == key })
	assert.Equal(t, []staffeeapi.EntityId{byPeer.ID}, lo.Map(afterStaffWithKey, ids))
}

func TestStaffSuspensionGrantAloneCanSuspendWithoutViewingWorkspaceMetadata(t *testing.T) {
	h := newHarness(t)
	h.env.DB.StaffMember.UpdateOneID(fixtures.StaffAlsoCustomerID).
		SetPermissions([]staffpermission.Permission{staffpermission.WorkspaceSendingSuspend}).
		ExecX(t.Context())
	cookie := h.session(t, fixtures.StaffAlsoCustomerEmail, fixtures.StaffAlsoCustomerPassword, fixtures.StaffAlsoCustomerTotpSecret)
	c := h.env.StaffEnterpriseWithToken(t, cookie.Value)
	workspace := testhelper.EID[staffeeapi.EntityId](fixtures.AcmeID)
	_, err := c.StaffWorkspacesGet(t.Context(), staffeeapi.StaffWorkspacesGetParams{WorkspaceId: workspace})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)

	path := "/staff/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/suspend"
	res := staffWorkspaceRequest(t, h, cookie, http.MethodPost, path, []byte(`{"reason":"review"}`))
	require.Equal(t, http.StatusOK, res.Code, res.Body.String())
	require.JSONEq(t, `{"changed": true}`, res.Body.String())
	_, err = c.StaffWorkspacesUnsuspend(t.Context(), staffeeapi.StaffWorkspacesUnsuspendParams{WorkspaceId: workspace})
	testhelper.StaffeeRefusal(t, err, http.StatusForbidden)

	reader, _ := h.staffSession(t)
	detail := h.workspaceDetail(t, reader, fixtures.AcmeID)
	require.Equal(t, "review", detail.Suspension.Value.Reason.Value)
}

func TestStaffWorkspaceOversightDoesNotAuthorizeWorkspaceEvents(t *testing.T) {
	h := newHarness(t)
	staff, cookie := h.staffSession(t)
	_, err := h.getWorkspace(t, staff, fixtures.AcmeID)
	require.NoError(t, err)

	path := "/site/workspaces/" + testhelper.ID(fixtures.AcmeID) + "/events"
	staffOnly := get(t, h.env.Server, path, cookie)
	require.Equal(t, http.StatusUnauthorized, staffOnly.Code)

	params := siteapi.SiteEventsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)}
	owner := h.env.SiteActor(t, fixtures.OwnerJohnEmail)
	list, err := owner.SiteEventsList(t.Context(), params)
	require.NoError(t, err)
	require.NotEmpty(t, list.Items)

	other := h.env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err = other.SiteEventsList(t.Context(), params)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
}

func staffHoldBody(t *testing.T, h *harness) []byte {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"reasonCode": "review", "message": "Review in progress", "expiresAt": h.clock.Now().Add(time.Hour),
	})
	require.NoError(t, err)
	return body
}

func staffWorkspaceRequest(t *testing.T, h *harness, cookie *http.Cookie, method, path string, body []byte) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequestWithContext(t.Context(), method, path, bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.AddCookie(cookie)
	rec := httptest.NewRecorder()
	h.env.Server.ServeHTTP(rec, req)
	return rec
}

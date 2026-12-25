package workspaceoversight_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/config"
	"github.com/getsphericon/sphericon/ee/eetest"
	staffeeapi "github.com/getsphericon/sphericon/ee/gen/staffee"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The Send cap (ADR 0067) a Staff member sets on a Workspace from the console, on an Instance that
// has Send caps (the harness's default Mode), and its absence on a self-hosted one.

func (h *harness) trySetSendCap(t *testing.T, c *staffeeapi.Client, id int64, perDay int32) (*staffeeapi.StaffWorkspaceChange, error) {
	t.Helper()
	// test writes: the Send cap change is what its callers check: its result, the console's detail after it and the audit entry with the old and new value
	return c.StaffWorkspacesSetSendCap(t.Context(), &staffeeapi.StaffSendCapInput{PerDay: staffeeapi.MaxPerDay(perDay)},
		staffeeapi.StaffWorkspacesSetSendCapParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](id)})
}

func (h *harness) tryClearSendCap(t *testing.T, c *staffeeapi.Client, id int64) (*staffeeapi.StaffWorkspaceChange, error) {
	t.Helper()
	// test writes: the Send cap clearing is what its callers check: its result, the console's detail after it and the audit entry
	return c.StaffWorkspacesClearSendCap(t.Context(), staffeeapi.StaffWorkspacesClearSendCapParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](id)})
}

// setSendCap is trySetSendCap for a call that is expected to succeed.
func (h *harness) setSendCap(t *testing.T, c *staffeeapi.Client, id int64, perDay int32) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	res, err := h.trySetSendCap(t, c, id, perDay)
	require.NoError(t, err)
	return res
}

// clearSendCap is tryClearSendCap for a call that is expected to succeed.
func (h *harness) clearSendCap(t *testing.T, c *staffeeapi.Client, id int64) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	res, err := h.tryClearSendCap(t, c, id)
	require.NoError(t, err)
	return res
}

func (h *harness) getSendCap(t *testing.T, c *staffeeapi.Client, id int64) (*staffeeapi.StaffSendCap, error) {
	t.Helper()
	return c.StaffWorkspacesGetSendCap(t.Context(), staffeeapi.StaffWorkspacesGetSendCapParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](id)})
}

func (h *harness) workspaceDetail(t *testing.T, c *staffeeapi.Client, id int64) *staffeeapi.StaffWorkspaceDetailResource {
	t.Helper()
	w, err := c.StaffWorkspacesGet(t.Context(), staffeeapi.StaffWorkspacesGetParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](id)})
	require.NoError(t, err)
	return w
}

// sendCapChanges are the Send cap Audit entries published so far, as JSON of their diffs.
func sendCapChanges(t *testing.T, env *testhelper.TestEnv) (entries []*events.AuditEntry, diffs []string) {
	t.Helper()
	for _, e := range testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry) {
		if e.Action != events.ActionWorkspaceSendCapChange {
			continue
		}
		b, err := json.Marshal(e.Diff)
		require.NoError(t, err)
		entries, diffs = append(entries, e), append(diffs, string(b))
	}
	return entries, diffs
}

func TestAStaffMemberSetsChangesAndClearsAWorkspacesSendCap(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	before := h.workspaceDetail(t, c, fixtures.AcmeID)
	require.True(t, before.SendCap.IsSet(), "an Instance with Send caps shows the Send cap")
	assert.True(t, before.SendCap.Value.PerDay.IsNull(), "a Workspace starts with none")

	set := h.setSendCap(t, c, fixtures.AcmeID, 500)
	assert.True(t, set.Changed)
	afterSet := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(500), afterSet.SendCap.Value.PerDay)
	own, err := h.getSendCap(t, c, fixtures.AcmeID)
	require.NoError(t, err)
	assert.Equal(t, afterSet.SendCap.Value, *own, "the Send cap has its own GET, which reads what the detail shows")

	changed := h.setSendCap(t, c, fixtures.AcmeID, 2000)
	afterChange := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.True(t, changed.Changed)
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(2000), afterChange.SendCap.Value.PerDay)

	cleared := h.clearSendCap(t, c, fixtures.AcmeID)
	afterClear := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.True(t, cleared.Changed)
	assert.True(t, afterClear.SendCap.Value.PerDay.IsNull())
	ownCleared, err := h.getSendCap(t, c, fixtures.AcmeID)
	require.NoError(t, err)
	assert.True(t, ownCleared.PerDay.IsNull(), "a cleared Send cap reads as none")

	entries, diffs := sendCapChanges(t, h.env)
	assert.Equal(t, []string{
		`{"send_cap":{"to":500}}`,
		`{"send_cap":{"from":500,"to":2000}}`,
		`{"send_cap":{"from":2000}}`,
	}, diffs, "each change records the old and the new value, absent where there is none")
	for _, e := range entries {
		assert.Equal(t, int64(fixtures.AcmeID), e.WorkspaceID, "in the Workspace's own Audit log")
		assert.Equal(t, events.Actor{Kind: events.ActorStaff, ID: strconv.Itoa(fixtures.StaffEnrolledID)}, e.Actor,
			"the signed-in Staff member is the actor")
	}
}

func TestSettingTheSameSendCapAndClearingNoneChangeNothing(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	none := h.clearSendCap(t, c, fixtures.AcmeID)
	assert.False(t, none.Changed, "a Workspace with no Send cap stays as it was")

	h.setSendCap(t, c, fixtures.AcmeID, 500)
	same := h.setSendCap(t, c, fixtures.AcmeID, 500)
	assert.False(t, same.Changed)
	afterSet := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.Equal(t, staffeeapi.NewNilMaxPerDay(500), afterSet.SendCap.Value.PerDay)

	_, diffs := sendCapChanges(t, h.env)
	assert.Equal(t, []string{`{"send_cap":{"to":500}}`}, diffs, "only the real change is recorded")
}

// The Staff member sees the Workspace's sends over the last 24 hours next to its Send cap, to
// judge whether it is near the cap, with or without a Send cap.
func TestTheSendCapShowsTheWorkspacesSendsOfTheLast24Hours(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	// Acme has three sends inside the window: two through the default Integration and one through the
	// SES one; the older ones are outside it. Spent has a Send cap of one and its one send in it.
	const sent = 3
	uncapped := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.Equal(t, int32(sent), uncapped.SendCap.Value.SentLast24h, "without a Send cap too")

	capped := h.workspaceDetail(t, c, fixtures.SpentID)
	assert.Equal(t, staffeeapi.StaffSendCap{PerDay: staffeeapi.NewNilMaxPerDay(1), SentLast24h: 1}, capped.SendCap.Value)

	h.clearSendCap(t, c, fixtures.SpentID)
	afterClear := h.workspaceDetail(t, c, fixtures.SpentID)
	assert.Equal(t, int32(1), afterClear.SendCap.Value.SentLast24h)

	globex := h.workspaceDetail(t, c, fixtures.GlobexID).SendCap.Value
	assert.Equal(t, int32(1), globex.SentLast24h, "each Workspace counts only its own sends")
}

func TestTheSendCapOfAnUnknownWorkspaceIsNotFound(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := h.trySetSendCap(t, c, 999999, 500)
	eetest.StaffRefusal(t, err, http.StatusNotFound)
	_, err = h.tryClearSendCap(t, c, 999999)
	eetest.StaffRefusal(t, err, http.StatusNotFound)
}

// A self-hosted Instance has no Send cap: its endpoints are not found whatever the License key
// (the harness's key has every feature), and the Workspace page has no Send cap to show.
func TestASelfHostedInstanceHasNoSendCapInTheConsole(t *testing.T) {
	h := newHarness(t, testhelper.WithMode(config.ModeSelfHosted))
	c, _ := h.staffSession(t)
	// PiedPiper's fixture row holds a stored Send cap

	_, setErr := h.trySetSendCap(t, c, fixtures.PiedPiperID, 1000)
	_, clearErr := h.tryClearSendCap(t, c, fixtures.PiedPiperID)
	_, getErr := h.getSendCap(t, c, fixtures.PiedPiperID)
	detail := h.workspaceDetail(t, c, fixtures.PiedPiperID)
	entries, _ := sendCapChanges(t, h.env)
	eetest.StaffRefusal(t, getErr, http.StatusNotFound)
	eetest.StaffRefusal(t, setErr, http.StatusNotFound)
	eetest.StaffRefusal(t, clearErr, http.StatusNotFound)
	assert.False(t, detail.SendCap.IsSet(), "even a stored value is not shown")
	assert.Empty(t, entries)
}

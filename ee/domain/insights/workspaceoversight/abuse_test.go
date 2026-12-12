package workspaceoversight_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	staffeeapi "github.com/getsphericon/sphericon/gen/staffee"

	"github.com/getsphericon/sphericon/ee/domain/insights/abusedetector"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/ent/workspacestanding"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

func (h *harness) setExempt(t *testing.T, c *staffeeapi.Client, id int64, exempt bool) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	wid := testhelper.EID[staffeeapi.EntityId](id)
	var change *staffeeapi.StaffWorkspaceChange
	var err error
	if exempt {
		change, err = c.StaffWorkspacesExempt(t.Context(), staffeeapi.StaffWorkspacesExemptParams{WorkspaceId: wid})
	} else {
		change, err = c.StaffWorkspacesUnexempt(t.Context(), staffeeapi.StaffWorkspacesUnexemptParams{WorkspaceId: wid})
	}
	require.NoError(t, err)
	return change
}

func TestAnStaffExemptsAndUnexemptsAWorkspaceAndBothAreAudited(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	exempted := h.setExempt(t, c, fixtures.AcmeID, true)
	afterExemption := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.True(t, afterExemption.Exempt)
	again := h.setExempt(t, c, fixtures.AcmeID, true)
	lifted := h.setExempt(t, c, fixtures.AcmeID, false)
	h.env.PerformEnqueuedJobs(t, testhelper.EditionJobs...)

	assert.True(t, exempted.Changed)
	assert.False(t, again.Changed, "idempotent")
	assert.True(t, lifted.Changed)
	afterRemoval := h.workspaceDetail(t, c, fixtures.AcmeID)
	assert.False(t, afterRemoval.Exempt)
	entries := h.env.DB.Scoped(fixtures.AcmeID).AuditEntry().Query().
		Where(auditentry.ActionIn(events.ActionWorkspaceAbuseExempt, events.ActionWorkspaceAbuseUnexempt)).AllX(t.Context())
	actions := lo.Map(entries, func(e *ent.AuditEntry, _ int) string { return e.Action })
	assert.ElementsMatch(t, []string{events.ActionWorkspaceAbuseExempt, events.ActionWorkspaceAbuseUnexempt}, actions)
	for _, e := range entries {
		assert.Equal(t, auditentry.ActorKindStaff, e.ActorKind)
	}
}

func TestExemptingAnUnknownWorkspaceIsNotFound(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	_, err := c.StaffWorkspacesExempt(t.Context(), staffeeapi.StaffWorkspacesExemptParams{WorkspaceId: testhelper.EID[staffeeapi.EntityId](999999)})

	testhelper.StaffeeRefusal(t, err, http.StatusNotFound)
}

func TestAnExemptWorkspaceStaysListedAndCanStillBeSuspendedByHand(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	page := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Search: staffeeapi.NewOptString(testhelper.ID(fixtures.KramericaID))})
	change := h.suspend(t, c, fixtures.KramericaID, "verified abuse")

	ids := lo.Map(page.Items, func(w staffeeapi.StaffWorkspaceResource, _ int) staffeeapi.EntityId { return w.ID })
	require.Equal(t, []staffeeapi.EntityId{testhelper.EID[staffeeapi.EntityId](fixtures.KramericaID)}, ids)
	assert.True(t, page.Items[0].Exempt)
	assert.True(t, change.Changed)
}

func TestUnsuspendingFromTheConsoleRecordsTheClearance(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	before := h.workspaceDetail(t, c, fixtures.HooliID)
	require.True(t, before.Abuse.ClearedAt.Null)

	h.unsuspend(t, c, fixtures.HooliID)

	after := h.workspaceDetail(t, c, fixtures.HooliID)
	require.False(t, after.Abuse.ClearedAt.Null)
	assert.WithinDuration(t, time.Now(), time.Time(after.Abuse.ClearedAt.Value), time.Minute)
}

func TestTheListSurfacesWarnedAndSystemFrozenWorkspaces(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	h.env.DB.WorkspaceStanding.Update().Where(workspacestanding.WorkspaceID(fixtures.GlobexID)).SetAbuseWarningNotifiedAt(time.Now()).ExecX(t.Context())

	frozen := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewSystemFrozen}})
	warned := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewWarned}})

	assert.Equal(t, []string{fixtures.NakatomiName}, names(frozen.Items), "Hooli and Monarch were suspended by a StaffMember and Sirius from the command line, not by the system")
	assert.Equal(t, []string{"Globex"}, names(warned.Items))
	assert.True(t, warned.Items[0].Warned)
}

func TestTheDetailShowsTheDetectorsStandingAndLastNotices(t *testing.T) {
	h := newHarness(t, testhelper.WithStaffVolumeFloor(8)) // Soylent: 8 sent, 1 hard bounce, 1 complaint
	c, _ := h.staffSession(t)
	notified := time.Now().Add(-time.Hour)
	h.env.DB.WorkspaceStanding.Update().Where(workspacestanding.WorkspaceID(fixtures.SoylentID)).SetAbuseWarningNotifiedAt(notified).ExecX(t.Context())

	detail := h.workspaceDetail(t, c, fixtures.SoylentID)

	require.False(t, detail.Abuse.Warning.Null, "its rates are over the limits")
	assert.Equal(t, "mail.soylent.test", detail.Abuse.Warning.Value.Domain)
	assert.WithinDuration(t, notified, time.Time(detail.Abuse.WarningNotifiedAt.Value), time.Second)
	assert.True(t, detail.Abuse.FreezeNotifiedAt.Null)
	assert.False(t, detail.Abuse.Exempt)
}

func TestAnExemptWorkspaceHasNoWarningButKeepsItsRates(t *testing.T) {
	h := newHarness(t, testhelper.WithStaffVolumeFloor(8))
	c, _ := h.staffSession(t)
	h.setExempt(t, c, fixtures.SoylentID, true)

	detail := h.workspaceDetail(t, c, fixtures.SoylentID)

	assert.True(t, detail.Abuse.Warning.Null)
	assert.True(t, detail.Abuse.Exempt)
	assert.EqualValues(t, 8, detail.Deliverability.SendVolume)
}

// The detector judges the traffic of the "over the freeze limit" scenario in fixtures/events.yml
// (Vandelay, three days ago, at floors of 20 sent and 20 counted deliveries), at the moment of that
// scenario.
func TestAWorkspaceFrozenByTheDetectorRefusesSendsOnTheAPI(t *testing.T) {
	// The pass runs at the moment of the scenario: the env's clock is three days back.
	scenario := time.Now().Add(-3 * 24 * time.Hour)
	h := newHarness(t, testhelper.WithStaffVolumeFloor(20), testhelper.WithComplaintRateFloor(20), testhelper.WithClock(func() time.Time { return scenario }))
	outcome, err := h.env.Abuse().Judge(t.Context(), fixtures.VandelayID)
	require.NoError(t, err)
	require.Equal(t, abusedetector.Frozen, outcome)
	vandelay := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeEmailsSend))

	_, err = vandelay.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateId: testhelper.EID[externalapi.EntityId](int64(fixtures.TemplateVandelayID)), Destination: "held@example.com",
	}, externalapi.EmailsSendParams{})

	held := testhelper.ExternalRefusal(t, err, http.StatusBadRequest, "a send is refused with a 4xx")
	assert.Equal(t, "the message was not sent: sending is suspended for this workspace", held.Detail.Value)
}

func TestAWorkspaceWithinTheLimitsHasNoWarning(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	detail := h.workspaceDetail(t, c, fixtures.AcmeID)

	assert.True(t, detail.Abuse.Warning.Null, "its rates are under the limits")
	assert.True(t, detail.Abuse.WarningNotifiedAt.Null)
}

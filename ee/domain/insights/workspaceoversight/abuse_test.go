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
	"github.com/getsphericon/sphericon/ee/eetest"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/auditentry"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

func (h *harness) setExempt(t *testing.T, c *staffeeapi.Client, id int64, exempt bool) *staffeeapi.StaffWorkspaceChange {
	t.Helper()
	wid := testhelper.EID[staffeeapi.EntityID](id)
	var change *staffeeapi.StaffWorkspaceChange
	var err error
	if exempt {
		// test writes: the staff console's exempt is the operation under test, audited and idempotent
		change, err = c.StaffWorkspacesExempt(t.Context(), staffeeapi.StaffWorkspacesExemptParams{WorkspaceID: wid})
	} else {
		// test writes: the staff console's unexempt is the operation under test, audited and idempotent
		change, err = c.StaffWorkspacesUnexempt(t.Context(), staffeeapi.StaffWorkspacesUnexemptParams{WorkspaceID: wid})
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
	h.env.PerformEnqueuedJobs(t, eetest.EditionJobs...)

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
		assert.Equal(t, auditactor.Staff, e.ActorKind)
	}
}

func TestExemptingAnUnknownWorkspaceIsNotFound(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	// test writes: the exempt of a missing Workspace is the operation under test, refused as not found
	_, err := c.StaffWorkspacesExempt(t.Context(), staffeeapi.StaffWorkspacesExemptParams{WorkspaceID: testhelper.EID[staffeeapi.EntityID](999999)})

	eetest.StaffRefusal(t, err, http.StatusNotFound)
}

func TestAnExemptWorkspaceStaysListedAndCanStillBeSuspendedByHand(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)

	page := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Search: staffeeapi.NewOptString(testhelper.ID(fixtures.KramericaID))})
	change := h.suspend(t, c, fixtures.KramericaID, "verified abuse")

	kramerica, found := lo.Find(page.Items, func(w staffeeapi.StaffWorkspaceResource) bool {
		return w.ID == testhelper.EID[staffeeapi.EntityID](fixtures.KramericaID)
	})
	require.True(t, found)
	assert.True(t, kramerica.Exempt)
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

	frozen := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewSystemFrozen}})
	warned := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewWarned}})

	frozenNames := names(frozen.Items)
	assert.Subset(t, frozenNames, []string{fixtures.NakatomiName, fixtures.SilencedName}, "the system froze Nakatomi and Silenced")
	assert.NotContains(t, frozenNames, fixtures.HooliName, "a StaffMember suspended Hooli")
	assert.NotContains(t, frozenNames, fixtures.MonarchName, "a StaffMember suspended Monarch")
	assert.NotContains(t, frozenNames, fixtures.SiriusName, "Sirius was suspended from the command line")
	warnedNames := names(warned.Items)
	assert.Subset(t, warnedNames, []string{fixtures.SoylentName}, "Soylent's standing holds a warning notice")
	assert.NotContains(t, warnedNames, fixtures.NakatomiName, "the system froze Nakatomi without a warning")
	assert.NotContains(t, warnedNames, fixtures.HooliName, "Hooli was suspended by a StaffMember")
	soylent, found := lo.Find(warned.Items, func(w staffeeapi.StaffWorkspaceResource) bool { return w.Name == fixtures.SoylentName })
	require.True(t, found)
	assert.True(t, soylent.Warned)
}

// The "warned" filter reads the core's warning (ADR 0273): the hourly job marks the episode of a
// Workspace with a Sending domain over a limit, and the list then names it. Vandelay's last 7 days
// hold 19 hard bounces of 19 sent (fixtures/events.yml).
func TestTheWarnedFilterListsAWorkspaceTheCoreWarnsOf(t *testing.T) {
	h := newHarness(t)
	c, _ := h.staffSession(t)
	before := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewWarned}})
	require.NotContains(t, names(before.Items), fixtures.VandelayName)

	h.env.EnqueueJob(t, jobs.DeliverabilityWarningArgs{})
	h.env.PerformEnqueuedJobs(t, jobs.DeliverabilityWarningArgs{}, jobs.WorkspaceDeliverabilityWarningArgs{})
	after := h.listWorkspaces(t, c, staffeeapi.StaffWorkspacesListParams{Review: []staffeeapi.StaffWorkspaceReview{staffeeapi.StaffWorkspaceReviewWarned}})

	assert.Contains(t, names(after.Items), fixtures.VandelayName)
}

func TestTheDetailShowsTheWarningAndTheStandingWithTheDetector(t *testing.T) {
	h := newHarness(t, testhelper.WithStaffVolumeFloor(8), testhelper.WithComplaintRateFloor(6)) // Soylent: 8 sent, 6 delivered, 1 hard bounce, 1 complaint
	c, _ := h.staffSession(t)
	notified := h.env.FixturesNow().Add(-time.Hour) // the fixture's warning notice of Soylent, an hour before the fixtures load

	detail := h.workspaceDetail(t, c, fixtures.SoylentID)

	require.False(t, detail.Abuse.Warning.Null, "its Complaint rate is over the warning limit")
	assert.Equal(t, "mail.soylent.test", detail.Abuse.Warning.Value.Domain)
	assert.EqualValues(t, 1, detail.Abuse.Warning.Value.Count)
	assert.EqualValues(t, 6, detail.Abuse.Warning.Value.Total)
	assert.WithinDuration(t, notified, time.Time(detail.Abuse.WarningNotifiedAt.Value), time.Second)
	assert.True(t, detail.Abuse.FreezeNotifiedAt.Null)
	assert.False(t, detail.Abuse.Exempt)
}

func TestAnExemptWorkspaceHasNoWarningButKeepsItsRates(t *testing.T) {
	h := newHarness(t, testhelper.WithStaffVolumeFloor(8))
	c, _ := h.staffSession(t)

	detail := h.workspaceDetail(t, c, fixtures.KramericaID)

	assert.True(t, detail.Abuse.Warning.Null)
	assert.True(t, detail.Abuse.Exempt)
	assert.EqualValues(t, 40, detail.Deliverability.SendVolume, "Kramerica, exempt, sent 40 and half drew complaints")
}

// The detector judges the traffic of the "over the freeze limit" scenario in fixtures/events.yml
// (Vandelay, three days ago, at floors of 20 sent and 20 counted deliveries), at the moment of that
// scenario, and the Workspace it froze refuses sends on the API.
func TestAWorkspaceFrozenByTheDetectorRefusesSendsOnTheAPI(t *testing.T) {
	// The pass runs at the moment of the scenario: the env's clock is three days back.
	scenario := time.Now().Add(-3 * 24 * time.Hour)
	h := newHarness(t, testhelper.WithStaffVolumeFloor(20), testhelper.WithComplaintRateFloor(20), testhelper.WithClock(func() time.Time { return scenario }))
	// test writes: the detector's judgement is the operation under test: its Freeze verdict is what the send is refused for
	frozen, err := testhelper.Module[*abusedetector.Detector](h.env).Judge(t.Context(), fixtures.VandelayID)
	require.NoError(t, err)
	require.True(t, frozen)
	vandelay := h.env.ExternalWithToken(t, h.env.ScopedBearerFor(t, fixtures.VandelayID, apitokens.ScopeEmailsSend))

	// test writes: the send on the API is the operation under test: a frozen Workspace's send must be refused
	_, err = vandelay.EmailsSend(t.Context(), &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](int64(fixtures.TemplateVandelayID)), Destination: "held@example.com",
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

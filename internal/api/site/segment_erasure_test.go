package site_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/scoped"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/erasureprogress"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var erasureParams = siteapi.SiteSegmentErasuresCreateParams{
	WorkspaceID: eid(fixtures.InitechID),
	SegmentID:   eid(fixtures.SegmentErasureInitechID),
}

// erasingParams names the Segment of Erasing, whose Bulk erasure runs.
var erasingParams = siteapi.SiteSegmentErasuresCreateParams{
	WorkspaceID: eid(fixtures.ErasingID),
	SegmentID:   eid(fixtures.SegmentErasingLeavingID),
}

// queueErasure queues the job of the first batch of a Bulk erasure the fixtures hold.
func queueErasure(t *testing.T, env *testhelper.TestEnv, workspaceID, erasureID int64) {
	t.Helper()
	// test writes: the job is the operation under test, and no fixture holds the queue
	env.EnqueueJob(t, bulkerasure.RunArgs{WorkspaceID: workspaceID, ErasureID: erasureID})
}

// workErasure works a Bulk erasure the fixtures hold to its end.
func workErasure(t *testing.T, env *testhelper.TestEnv, workspaceID, erasureID int64) {
	t.Helper()
	queueErasure(t, env, workspaceID, erasureID)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
}

// erasureAudit is the Audit log's entries of the Bulk erasures of Segments.
func erasureAudit(t *testing.T, env *testhelper.TestEnv) []*events.AuditEntry {
	t.Helper()
	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	return lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == auditaction.SegmentErasure })
}

// auditActors is who the entries are of.
func auditActors(entries []*events.AuditEntry) []string {
	return lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.Name })
}

// heldContacts is the emails of the Contacts the database holds in the Workspace.
func heldContacts(t *testing.T, env *testhelper.TestEnv, workspaceID int64) []string {
	t.Helper()
	held := env.Unscoped.Contact.Query().Where(contact.WorkspaceID(workspaceID)).Order(contact.ByID()).AllX(t.Context())
	return lo.Map(held, func(c *ent.Contact, _ int) string { return string(lo.FromPtr(c.Email)) })
}

func TestSiteSegmentErasureStarts(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	started, err := olga.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)

	require.NoError(t, err)
	assert.True(t, started.Active)
	assert.Equal(t, siteapi.NewOptInt32(2), started.Count)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, started.Job.Value.ProgressState)
	assert.Equal(t, int32(2), started.Job.Value.Total)
}

func TestSiteSegmentErasurePreviewCountsItsContacts(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	preview, err := olga.SiteSegmentErasurePreviewsGet(t.Context(), siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(2), preview.Count)
	assert.False(t, preview.Active)
}

// A count that is no longer the Segment's starts nothing and answers the count to confirm.
func TestSiteSegmentErasureOfAnotherCountStartsNoJob(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentAllContactsAcmeID)}

	answer, err := alice.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(44), answer.Count)
	assert.False(t, answer.Active)
	assert.False(t, answer.Job.Set)
	queued := env.JobRowsOf(t, bulkerasure.RunArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestSiteSegmentErasureOfAnEmptySegmentStartsNoJob(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteSegmentErasuresCreateParams{WorkspaceID: eid(fixtures.InitechID), SegmentID: eid(fixtures.SegmentErasureEmptyInitechID)}

	answer, err := olga.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0}, params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(0), answer.Count)
	assert.False(t, answer.Job.Set)
	queued := env.JobRowsOf(t, bulkerasure.RunArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestSiteSegmentErasureIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		actor     string
		segmentID int64
		status    int
	}{
		"to a Member who may not erase":  {fixtures.MemberMaryEmail, fixtures.SegmentAllContactsAcmeID, http.StatusForbidden},
		"of another Workspace's Segment": {fixtures.AdminAliceEmail, fixtures.SegmentErasureInitechID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteSegmentErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(tc.segmentID)}

			_, err := actor.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0}, params)

			testhelper.SiteRefusal(t, err, tc.status)
		})
	}
}

func TestSiteSegmentErasureIsRefusedWhileAnotherIsUnsettled(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner                  string
		workspaceID, segmentID int64
	}{
		"one that runs":  {fixtures.ErasingOwnerEmail, fixtures.ErasingID, fixtures.SegmentErasingLeavingID},
		"one that stops": {fixtures.ErasingStoppingOwnerEmail, fixtures.ErasingStoppingID, fixtures.SegmentErasingStoppingID},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.owner)
			params := siteapi.SiteSegmentErasuresCreateParams{WorkspaceID: eid(tc.workspaceID), SegmentID: eid(tc.segmentID)}

			_, err := owner.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 1}, params)

			testhelper.SiteRefusal(t, err, http.StatusConflict)
		})
	}
}

// The erasure takes the Contacts confirmed that the Segment's pinned version still holds (ADR 0316): one
// who left it is kept, one who joined it since is not taken, and an edit of the Segment to every Contact
// widens nothing.
func TestSegmentErasureTakesTheConfirmedContactsOfItsPinnedVersion(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingOwnerEmail)
	workErasure(t, env, fixtures.ErasingID, fixtures.ErasureErasingRunningID)

	finished, err := olive.SiteSegmentErasurePreviewsGet(t.Context(), siteapi.SiteSegmentErasurePreviewsGetParams(erasingParams))

	require.NoError(t, err)
	assert.False(t, finished.Active)
	assert.Equal(t, siteapi.SiteContactErasureStateCompleted, finished.Job.Value.ProgressState)
	assert.Equal(t, int32(2), finished.Job.Value.Erased)
	assert.Equal(t, int32(1), finished.Job.Value.Kept)
	held := heldContacts(t, env, fixtures.ErasingID)
	assert.Equal(t, []string{fixtures.ContactErasingCalEmail, fixtures.ContactErasingDeeEmail}, held)
}

// A job interrupted before it records its outcome shows what it has erased, and still runs.
func TestInterruptedSegmentErasureShowsItsProgress(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	olive := env.SiteActor(t, fixtures.ErasingOwnerEmail)
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, event events.DomainEvent) bool {
			return event.EventName() == events.NameAuditEntry
		},
		Handle: func(context.Context, *scoped.Scoped, events.Envelope, events.DomainEvent) error {
			return errors.New("interrupted Bulk erasure publication")
		},
	})
	queueErasure(t, env, fixtures.ErasingID, fixtures.ErasureErasingRunningID)
	env.TryPerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	partial, err := olive.SiteSegmentErasurePreviewsGet(t.Context(), siteapi.SiteSegmentErasurePreviewsGetParams(erasingParams))

	require.NoError(t, err)
	assert.True(t, partial.Active)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, partial.Job.Value.ProgressState)
	assert.Equal(t, int32(2), partial.Job.Value.Erased)
	assert.Equal(t, int32(1), partial.Job.Value.Kept)
}

// The retry of an interrupted job finishes it: it announces no erased Contact again, and the Audit log
// has one entry of the whole erasure, of the Member who confirmed it, in place of one per Contact. The
// entry names the version of the Segment and not its Condition.
func TestRetriedSegmentErasureRecordsOneOutcome(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingInterruptedOwnerEmail)
	workErasure(t, env, fixtures.ErasingInterruptedID, fixtures.ErasureErasingInterruptedID)
	params := siteapi.SiteSegmentErasurePreviewsGetParams{WorkspaceID: eid(fixtures.ErasingInterruptedID), SegmentID: eid(fixtures.SegmentErasingInterruptedID)}

	finished, err := olive.SiteSegmentErasurePreviewsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateCompleted, finished.Job.Value.ProgressState)
	assert.Equal(t, int32(3), finished.Job.Value.Erased)
	announced := env.QueuedMessages(t, systemevent.ContactErased)
	requesters := erasedRequesters(announced)
	subjects := lo.Map(announced, func(m testhelper.QueuedMessage, _ int) any { return m.Data["subjectId"] })
	byOlive := fmt.Sprintf("user %d", fixtures.ErasingInterruptedOwnerID)
	assert.Equal(t, []string{byOlive, byOlive}, requesters)
	assert.ElementsMatch(t, []any{"interrupted-ben", "interrupted-cal"}, subjects, "the two Contacts left, and not the one erased before")
	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, []auditaction.Action{auditaction.SegmentErasure}, auditActions(audit))
	entries := erasureAudit(t, env)
	require.Equal(t, []string{fixtures.ErasingInterruptedOwnerName}, auditActors(entries))
	assert.Equal(t, events.Became(float64(3)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(0)), entries[0].Diff["kept"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["segment_version"])
	assert.NotContains(t, entries[0].Diff, "condition")
}

func TestStopOfAFinishedSegmentErasureKeepsItsOutcome(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingOwnerEmail)
	params := siteapi.SiteContactErasuresStopParams{WorkspaceID: eid(fixtures.ErasingID), ErasureID: eid(fixtures.ErasureErasingCompletedID)}

	finished, err := olive.SiteContactErasuresStop(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateCompleted, finished.ProgressState)
	assert.Equal(t, int32(2), finished.Erased)
}

// The refusals of an erased Contact outlive it: its address is still opted out and suppressed.
func TestSegmentErasureKeepsTheRefusalsOfAnErasedAddress(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingOwnerEmail)
	workErasure(t, env, fixtures.ErasingID, fixtures.ErasureErasingRunningID)
	params := siteapi.SitePrivacyLookupsCreateParams{WorkspaceID: eid(fixtures.ErasingID)}
	form := &siteapi.SitePrivacyLookupInput{Address: fixtures.ContactErasingAnnEmail}

	held, err := olive.SitePrivacyLookupsCreate(t.Context(), form, params)

	require.NoError(t, err)
	assert.False(t, held.ContactHeld)
	assert.Equal(t, int32(1), held.Unsubscribes)
	assert.Equal(t, int32(1), held.Suppressions)
}

// A Webhook endpoint hears of each Contact a Bulk erasure erased: Erin by the subject ID the Contact has,
// and Ben, who has none, by the id of the Contact.
func TestSegmentErasureIsDeliveredToTheWebhook(t *testing.T) {
	var erased []string
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var message struct {
			Type string `json:"type"`
			Data struct {
				SubjectID string `json:"subjectId"`
			} `json:"data"`
		}
		assert.NoError(t, json.NewDecoder(r.Body).Decode(&message))
		if message.Type == systemevent.ContactErased {
			erased = append(erased, message.Data.SubjectID)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(receiver.URL))
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	_, err := olga.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{}, jobs.WebhookEventArgs{}, webhookendpoints.DeliverArgs{})
	assert.ElementsMatch(t, []string{"user-erin-300", strconv.Itoa(fixtures.ContactBystanderID)}, erased)
}

// A job erases the Contacts after the request that asked for it, so a Webhook endpoint hears of each as a
// change of the app and not of the member (ADR 0421).
func TestAContactABulkErasureErasedIsDeliveredAsTheSystems(t *testing.T) {
	env := testhelper.Setup(t)
	olga := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)

	_, err := olga.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)

	require.NoError(t, err)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{}, jobs.WebhookEventArgs{})
	erased := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool {
		return d.EndpointID == fixtures.WebhookInitechID && d.EventName == systemevent.ContactErased
	})
	sources := lo.Map(erased, func(d testhelper.QueuedDelivery, _ int) any { return d.ChangeSource(t) })
	system := map[string]any{"kind": "system", "apiTokenId": nil}
	assert.Equal(t, []any{system, system}, sources)
}

func TestSiteSegmentErasureIsReadByAnAdmin(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.ErasingAdminEmail)
	params := siteapi.SiteContactErasuresGetParams{WorkspaceID: eid(fixtures.ErasingID), ErasureID: eid(fixtures.ErasureErasingRunningID)}

	erasure, err := adam.SiteContactErasuresGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.ErasureErasingRunningID), erasure.ID)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, erasure.ProgressState)
}

// An erasure stopped before its first batch keeps every candidate, and its queued job erases nobody. An
// admin may stop the owner's; the Audit entry is of who confirmed it.
func TestSegmentErasureStoppedBeforeFirstBatchKeepsEveryCandidate(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.ErasingAdminEmail)
	params := siteapi.SiteContactErasuresStopParams{WorkspaceID: eid(fixtures.ErasingID), ErasureID: eid(fixtures.ErasureErasingRunningID)}

	stopped, err := adam.SiteContactErasuresStop(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, stopped.ProgressState)
	assert.Equal(t, int32(0), stopped.Erased)
	assert.Equal(t, int32(3), stopped.Kept)
	workErasure(t, env, fixtures.ErasingID, fixtures.ErasureErasingRunningID)
	messages := env.QueuedMessages(t, systemevent.ContactErased)
	assert.Empty(t, messages)
	entries := erasureAudit(t, env)
	require.Equal(t, []string{fixtures.ErasingOwnerName}, auditActors(entries))
	assert.Equal(t, events.Became(float64(0)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(3)), entries[0].Diff["kept"])
}

func TestStopOfASegmentErasureIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		actor       string
		workspaceID int64
		status      int
	}{
		"to a Member who may not erase":    {fixtures.ErasingMemberEmail, fixtures.ErasingID, http.StatusForbidden},
		"to an admin of another Workspace": {fixtures.AdminAliceEmail, fixtures.AcmeID, http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			actor := env.SiteActor(t, tc.actor)
			params := siteapi.SiteContactErasuresStopParams{WorkspaceID: eid(tc.workspaceID), ErasureID: eid(fixtures.ErasureErasingRunningID)}

			_, err := actor.SiteContactErasuresStop(t.Context(), params)

			testhelper.SiteRefusal(t, err, tc.status)
			running := env.Unscoped.SegmentErasure.GetX(t.Context(), fixtures.ErasureErasingRunningID)
			assert.Equal(t, erasureprogress.Running, running.ProgressState)
		})
	}
}

// A repeated Stop changes nothing, also while another erasure of the Segment runs, which it leaves
// alone.
func TestRepeatedStopKeepsTheOutcomeAndLeavesTheNextErasureRunning(t *testing.T) {
	env := testhelper.Setup(t)
	adam := env.SiteActor(t, fixtures.ErasingAdminEmail)
	params := siteapi.SiteContactErasuresStopParams{WorkspaceID: eid(fixtures.ErasingID), ErasureID: eid(fixtures.ErasureErasingStoppedID)}

	repeated, err := adam.SiteContactErasuresStop(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, repeated.ProgressState)
	assert.Equal(t, int32(2), repeated.Kept)
	entries := erasureAudit(t, env)
	assert.Empty(t, entries, "the repeat records nothing")
	running := env.Unscoped.SegmentErasure.GetX(t.Context(), fixtures.ErasureErasingRunningID)
	assert.Equal(t, erasureprogress.Running, running.ProgressState)
}

// The last erasure of Acme's Segment was stopped (SegmentErasureAcmeHistory).
func TestSiteSegmentErasureStartsAgainAfterAStop(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentAllContactsAcmeID)}

	started, err := alice.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 44}, params)

	require.NoError(t, err)
	assert.NotEqual(t, eid(fixtures.SegmentErasureAcmeHistoryID), started.Job.Value.ID)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, started.Job.Value.ProgressState)
}

// A Stop settles the admitted batch first, also one whose job ran out of attempts: it queues that batch
// again, whose Contact is erased, and keeps the one of no batch.
func TestSegmentErasureStopRecoversADiscardedBatch(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingInterruptedOwnerEmail)
	// test writes: the discarded job is what the Stop recovers from, and no fixture holds the queue
	env.EnqueueDiscardedJob(t, bulkerasure.RunArgs{WorkspaceID: fixtures.ErasingInterruptedID, ErasureID: fixtures.ErasureErasingInterruptedID})
	params := siteapi.SiteContactErasuresStopParams{WorkspaceID: eid(fixtures.ErasingInterruptedID), ErasureID: eid(fixtures.ErasureErasingInterruptedID)}

	stopping, err := olive.SiteContactErasuresStop(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopping, stopping.ProgressState)
	assert.Equal(t, int32(1), stopping.Erased)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	stopped := env.Unscoped.SegmentErasure.GetX(t.Context(), fixtures.ErasureErasingInterruptedID)
	assert.Equal(t, erasureprogress.Stopped, stopped.ProgressState)
	assert.Equal(t, 2, stopped.Erased)
	assert.Equal(t, 1, stopped.Kept)
	held := heldContacts(t, env, fixtures.ErasingInterruptedID)
	assert.Equal(t, []string{fixtures.ContactErasingInterruptedCalEmail}, held)
	entries := erasureAudit(t, env)
	require.Equal(t, []string{fixtures.ErasingInterruptedOwnerName}, auditActors(entries))
	assert.Equal(t, events.Became(float64(2)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["kept"])
}

// A running erasure acts with the access of the Member who confirmed it: without it the erasure
// stops before its next batch and erases nobody.
func TestSegmentErasureStopsOnceItsMemberMayNoLongerErase(t *testing.T) {
	env := testhelper.Setup(t)

	for name, tc := range map[string]struct {
		owner                             string
		workspaceID, segmentID, erasureID int64
		contact                           string
	}{
		"deactivated":   {fixtures.ErasingLapsedOwnerEmail, fixtures.ErasingLapsedID, fixtures.SegmentErasingLapsedID, fixtures.ErasureErasingLapsedID, fixtures.ContactErasingLapsedAnnEmail},
		"made a member": {fixtures.ErasingDemotedOwnerEmail, fixtures.ErasingDemotedID, fixtures.SegmentErasingDemotedID, fixtures.ErasureErasingDemotedID, fixtures.ContactErasingDemotedAnnEmail},
	} {
		t.Run(name, func(t *testing.T) {
			owner := env.SiteActor(t, tc.owner)
			workErasure(t, env, tc.workspaceID, tc.erasureID)
			params := siteapi.SiteSegmentErasurePreviewsGetParams{WorkspaceID: eid(tc.workspaceID), SegmentID: eid(tc.segmentID)}

			stopped, err := owner.SiteSegmentErasurePreviewsGet(t.Context(), params)

			require.NoError(t, err)
			assert.Equal(t, siteapi.SiteContactErasureStateStopped, stopped.Job.Value.ProgressState)
			assert.Equal(t, int32(0), stopped.Job.Value.Erased)
			held := heldContacts(t, env, tc.workspaceID)
			assert.Equal(t, []string{tc.contact}, held)
		})
	}
}

func TestArchivedSegmentRefusesANewErasure(t *testing.T) {
	env := testhelper.Setup(t)
	alice := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentErasuresCreateParams{WorkspaceID: eid(fixtures.AcmeID), SegmentID: eid(fixtures.SegmentArchivedID)}

	_, err := alice.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 44}, params)

	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestArchivedSegmentStillShowsItsRunningErasure(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingArchivedOwnerEmail)
	params := siteapi.SiteSegmentErasurePreviewsGetParams{WorkspaceID: eid(fixtures.ErasingArchivedID), SegmentID: eid(fixtures.SegmentErasingArchivedID)}

	status, err := olive.SiteSegmentErasurePreviewsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, eid(fixtures.ErasureErasingArchivedID), status.Job.Value.ID)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, status.Job.Value.ProgressState)
}

func TestErasureOfAnArchivedSegmentCanBeStopped(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingArchivedOwnerEmail)
	params := siteapi.SiteContactErasuresStopParams{WorkspaceID: eid(fixtures.ErasingArchivedID), ErasureID: eid(fixtures.ErasureErasingArchivedID)}

	stopped, err := olive.SiteContactErasuresStop(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, stopped.ProgressState)
}

// The Tag that only the pinned version names stays held while the erasure runs (ADR 0316).
func TestTagOfAPinnedSegmentVersionIsHeldByTheRunningErasure(t *testing.T) {
	env := testhelper.Setup(t)
	olive := env.SiteActor(t, fixtures.ErasingOwnerEmail)
	params := siteapi.SiteTagsDeleteParams{WorkspaceID: eid(fixtures.ErasingID), TagID: eid(fixtures.TagErasingLeavingID)}

	err := olive.SiteTagsDelete(t.Context(), params)

	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegmentErasure: {fixtures.SegmentErasingLeavingName}}, usedBy(refused))
}

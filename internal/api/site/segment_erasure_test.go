package site_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/api/site/resources"
	"github.com/getsphericon/sphericon/internal/domain/contacts/bulkerasure"
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/webhookendpoints"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/auditaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var erasureParams = siteapi.SiteSegmentErasuresCreateParams{
	WorkspaceID: idStr(fixtures.InitechID),
	SegmentID:   idStr(fixtures.SegmentErasureInitechID),
}

func TestSiteSegmentErasureRequiresPermissionAndChecksCount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	own := siteapi.SiteSegmentErasuresCreateParams{
		WorkspaceID: idStr(fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentAllContactsAcmeID),
	}
	stale := &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0}

	_, err := member.SiteSegmentErasuresCreate(ctx, stale, own)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	foreign := own
	foreign.SegmentID = erasureParams.SegmentID
	_, err = admin.SiteSegmentErasuresCreate(ctx, stale, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	view, err := admin.SiteSegmentErasuresCreate(ctx, stale, own)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(44), view.Count)
	assert.False(t, view.Active)
	assert.False(t, view.Job.IsSet())
	queued := env.JobRowsOf(t, bulkerasure.RunArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestEmptySegmentConfirmationStartsNoJob(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	answer, err := owner.SiteSegmentErasuresCreate(t.Context(),
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0},
		siteapi.SiteSegmentErasuresCreateParams{
			WorkspaceID: idStr(fixtures.InitechID), SegmentID: idStr(fixtures.SegmentErasureEmptyInitechID),
		})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(0), answer.Count)
	assert.False(t, answer.Job.IsSet())
	queued := env.JobRowsOf(t, bulkerasure.RunArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestConcurrentSegmentErasureConfirmationsAdmitOneJob(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	start := func() error {
		_, err := owner.SiteSegmentErasuresCreate(t.Context(),
			&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
		return err
	}
	outcomes := env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.InitechID),
		testhelper.Writer{Name: "first", Run: start},
		testhelper.Writer{Name: "second", Run: start})
	require.NoError(t, outcomes["first"])
	testhelper.SiteRefusal(t, outcomes["second"], http.StatusConflict)
	view, err := owner.SiteSegmentErasurePreviewsGet(t.Context(), siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	job, set := view.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, job.ProgressState)
	assert.EqualValues(t, 2, job.Total)
}

func TestSegmentErasureKeepsChangedAndLateContactsAndRecordsOneOutcome(t *testing.T) {
	receiver := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(receiver.Close)
	env := testhelper.Setup(t, testhelper.Committed(), testhelper.WithWebhookReceiver(receiver.URL))
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	ctx := t.Context()
	view, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(2), view.Count)

	started, err := owner.SiteSegmentErasuresCreate(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, job.ProgressState)

	// test writes: these writes change the Contact population after confirmation, the race the Erasure must account for
	body := testhelper.SiteContactEdit(ctx, t, owner, fixtures.InitechID, fixtures.ContactBystanderID, func(in *siteapi.SiteUpdateContactInput) {
		in.Tags = []string{}
	})
	_, err = owner.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{
		WorkspaceID: erasureParams.WorkspaceID, ContactID: idStr(fixtures.ContactBystanderID),
	})
	require.NoError(t, err)
	late, err := owner.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("late@example.com"), Tags: []string{fixtures.TagInitechName},
	}, siteapi.SiteContactsCreateParams{WorkspaceID: erasureParams.WorkspaceID})
	require.NoError(t, err)

	allowPublication := blockPublications(env.Bus, events.NameAuditEntry, 1)
	env.TryPerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	partial, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	inProgress, set := partial.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateRunning, inProgress.ProgressState)
	assert.EqualValues(t, 1, inProgress.Erased)
	assert.EqualValues(t, 1, inProgress.Kept)
	messages := env.QueuedMessages(t, systemevent.ContactErased)
	requesters := erasedRequesters(messages)
	assert.Equal(t, []string{fmt.Sprintf("user %d", fixtures.InitechOwnerOlgaID)}, requesters)

	allowPublication()
	env.RetryJobs(t, bulkerasure.RunArgs{})
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	finished, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	done, set := finished.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateCompleted, done.ProgressState)
	assert.EqualValues(t, 1, done.Erased)
	assert.EqualValues(t, 1, done.Kept)
	assert.False(t, finished.Active)
	stoppedAfterCompletion, err := owner.SiteContactErasuresStop(ctx, siteapi.SiteContactErasuresStopParams{
		WorkspaceID: erasureParams.WorkspaceID, ErasureID: done.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, done, *stoppedAfterCompletion)

	held := lookup(t, owner, erasureParams.WorkspaceID, fixtures.ContactErasableEmail)
	assert.False(t, held.ContactHeld)
	assert.EqualValues(t, 1, held.Unsubscribes)
	assert.EqualValues(t, 1, held.Suppressions)
	bystander := lookup(t, owner, erasureParams.WorkspaceID, fixtures.ContactBystanderEmail)
	assert.True(t, bystander.ContactHeld)
	_, err = owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: erasureParams.WorkspaceID, ContactID: late.ID})
	require.NoError(t, err)

	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.NotContains(t, auditActions(audit), auditaction.Action("contact.delete"))
	entries := lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == auditaction.SegmentErasure })
	actors := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.InitechOwnerOlgaID)}, actors)
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["kept"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["segment_version"])
	assert.NotContains(t, entries[0].Diff, "condition")
	replayed := env.QueuedMessages(t, systemevent.ContactErased)
	assert.Equal(t, messages, replayed)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	erasedDeliveries := lo.Filter(env.QueuedDeliveries(t), func(delivery testhelper.QueuedDelivery, _ int) bool {
		return delivery.EventName == systemevent.ContactErased
	})
	endpoints := lo.Map(erasedDeliveries, func(delivery testhelper.QueuedDelivery, _ int) int64 { return delivery.EndpointID })
	require.Equal(t, []int64{fixtures.WebhookInitechID}, endpoints)
	env.PerformEnqueuedJobs(t, webhookendpoints.DeliverArgs{})
	attempts, err := owner.SiteWebhookAttemptsList(ctx, siteapi.SiteWebhookAttemptsListParams{
		WorkspaceID: erasureParams.WorkspaceID, WebhookID: idStr(fixtures.WebhookInitechID),
	})
	require.NoError(t, err)
	attempt, found := lo.Find(attempts.Items, func(attempt siteapi.SiteWebhookAttempt) bool {
		return attempt.DeliveryID == erasedDeliveries[0].DeliveryID
	})
	require.True(t, found)
	assert.EqualValues(t, http.StatusNoContent, attempt.HTTPStatus.Value)
}

// blockPublications interrupts a candidate or settlement until the test has observed it.
// River can make a short retry immediately available, so those attempts fail too.
func blockPublications(bus *events.Bus, name string, attempt int) (allow func()) {
	blocked := true
	published := 0
	bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, event events.DomainEvent) bool { return event.EventName() == name },
		Handle: func(context.Context, *ent.Scoped, events.Envelope, events.DomainEvent) error {
			published++
			if blocked && published >= attempt {
				return errors.New("interrupted Bulk erasure publication")
			}
			return nil
		},
	})
	return func() { blocked = false }
}

func TestSegmentErasureStoppedBeforeFirstBatchKeepsEveryCandidate(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	admin := env.SiteActor(t, fixtures.InitechAdminAdaEmail)
	member := env.SiteActor(t, fixtures.InitechMemberMaxEmail)

	started, err := owner.SiteSegmentErasuresCreate(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)

	params := siteapi.SiteContactErasuresStopParams{
		WorkspaceID: erasureParams.WorkspaceID, ErasureID: job.ID,
	}
	_, err = member.SiteContactErasuresStop(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	foreignActor := env.SiteActor(t, fixtures.AdminAliceEmail)
	foreign := params
	foreign.WorkspaceID = idStr(fixtures.AcmeID)
	_, err = foreignActor.SiteContactErasuresStop(ctx, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	read, err := admin.SiteContactErasuresGet(ctx, siteapi.SiteContactErasuresGetParams(params))
	require.NoError(t, err)
	assert.Equal(t, job.ID, read.ID)

	stopped, err := admin.SiteContactErasuresStop(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, stopped.ProgressState)
	assert.Zero(t, stopped.Erased)
	assert.EqualValues(t, 2, stopped.Kept)
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	repeated, err := admin.SiteContactErasuresStop(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, *stopped, *repeated)
	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == auditaction.SegmentErasure })
	actors := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.InitechOwnerOlgaID)}, actors)
	assert.Equal(t, events.Became(float64(0)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(2)), entries[0].Diff["kept"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["segment_version"])
	assert.NotContains(t, entries[0].Diff, "condition")
	messages := env.QueuedMessages(t, systemevent.ContactErased)
	assert.Empty(t, messages)

	replacement, err := owner.SiteSegmentErasuresCreate(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	next, set := replacement.Job.Get()
	require.True(t, set)
	require.NotEqual(t, job.ID, next.ID)
	repeated, err = admin.SiteContactErasuresStop(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, *stopped, *repeated)
}

func TestSegmentErasureStopRecoversADiscardedBatch(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentErasurePreviewsGetParams{
		WorkspaceID: idStr(fixtures.AcmeID), SegmentID: idStr(fixtures.SegmentAllContactsAcmeID),
	}
	initial, err := admin.SiteSegmentErasurePreviewsGet(ctx, params)
	require.NoError(t, err)
	require.Equal(t, siteapi.NewOptInt32(44), initial.Count)
	started, err := admin.SiteSegmentErasuresCreate(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 44}, siteapi.SiteSegmentErasuresCreateParams(params))
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)

	allowPublication := blockPublications(env.Bus, systemevent.ContactErased, 2)
	env.TryPerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	attempts := env.JobRowsOf(t, bulkerasure.RunArgs{}.Kind())
	require.Equal(t, []rivertype.JobState{rivertype.JobStateRetryable}, lo.Map(attempts, func(attempt *rivertype.JobRow, _ int) rivertype.JobState {
		return attempt.State
	}))
	_, err = testhelper.RiverClientOn(t, env.SQLDB).JobCancel(ctx, attempts[0].ID)
	require.NoError(t, err)
	env.EnqueueDiscardedJob(t, bulkerasure.RunArgs{WorkspaceID: fixtures.AcmeID, ErasureID: resources.EntityKey(job.ID)})
	stopParams := siteapi.SiteContactErasuresStopParams{
		WorkspaceID: params.WorkspaceID, ErasureID: job.ID,
	}
	stopping, err := admin.SiteContactErasuresStop(ctx, stopParams)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopping, stopping.ProgressState)
	assert.EqualValues(t, 1, stopping.Erased)
	_, err = admin.SiteSegmentErasuresCreate(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 44}, siteapi.SiteSegmentErasuresCreateParams(params))
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	allowPublication()
	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	view, err := admin.SiteSegmentErasurePreviewsGet(ctx, params)
	require.NoError(t, err)
	stopped, set := view.Job.Get()
	require.True(t, set)
	assert.False(t, view.Active)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, stopped.ProgressState)
	assert.EqualValues(t, 25, stopped.Erased)
	assert.Equal(t, int32(19), stopped.Kept)
	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == auditaction.SegmentErasure })
	actors := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.AdminAliceID)}, actors)
	assert.Equal(t, events.Became(float64(25)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(19)), entries[0].Diff["kept"])
}

// A job erases the Contacts after the request that asked for it, so a Webhook endpoint hears of each as a
// change of the app and not of the member (ADR 0421).
func TestAContactABulkErasureErasedIsDeliveredAsTheSystems(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	// test writes: the Bulk erasure whose deliveries are under test
	_, err := owner.SiteSegmentErasuresCreate(t.Context(), &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{}, jobs.WebhookEventArgs{})

	erased := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool {
		return d.EndpointID == fixtures.WebhookInitechID && d.EventName == systemevent.ContactErased
	})
	sources := lo.Map(erased, func(d testhelper.QueuedDelivery, _ int) any { return d.ChangeSource(t) })
	system := map[string]any{"kind": "system", "apiTokenId": nil}
	assert.Equal(t, []any{system, system}, sources)
}

// A running erasure acts with the access of the Member who confirmed it: without it the erasure
// stops before its next batch and erases nobody.
func TestSegmentErasureStopsOnceItsMemberIsDeactivated(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.InitechAdminAdaEmail)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	_, err := admin.SiteSegmentErasuresCreate(ctx, &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	_, err = owner.SiteMembershipsDeactivate(ctx, deactivateParams(fixtures.InitechID, fixtures.InitechAdminMembershipID))
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	view, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	job, set := view.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, job.ProgressState)
	assert.Zero(t, job.Erased)
	held := lookup(t, owner, erasureParams.WorkspaceID, fixtures.ContactErasableEmail)
	assert.True(t, held.ContactHeld)
}

func TestSegmentErasureStopsOnceItsMemberMayNoLongerErase(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.InitechAdminAdaEmail)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	_, err := admin.SiteSegmentErasuresCreate(ctx, &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	_, err = owner.SiteMembershipsUpdate(ctx, &siteapi.SiteUpdateMembershipInput{Role: siteapi.SiteMembershipRoleMember},
		siteapi.SiteMembershipsUpdateParams{
			WorkspaceID: erasureParams.WorkspaceID, MembershipID: idStr(fixtures.InitechAdminMembershipID),
		})
	require.NoError(t, err)

	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})

	view, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	job, set := view.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, job.ProgressState)
	assert.Zero(t, job.Erased)
	held := lookup(t, owner, erasureParams.WorkspaceID, fixtures.ContactErasableEmail)
	assert.True(t, held.ContactHeld)
}

func TestArchivedSegmentRefusesNewErasureAndCanStopAnAdmittedJob(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	in := &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}
	started, err := owner.SiteSegmentErasuresCreate(ctx, in, erasureParams)
	require.NoError(t, err)
	job, ok := started.Job.Get()
	require.True(t, ok)

	_, err = owner.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams(erasureParams))
	require.NoError(t, err)
	status, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	assert.Equal(t, started.Job, status.Job)

	stopped, err := owner.SiteContactErasuresStop(ctx, siteapi.SiteContactErasuresStopParams{
		WorkspaceID: erasureParams.WorkspaceID, ErasureID: job.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteContactErasureStateStopped, stopped.ProgressState)

	_, err = owner.SiteSegmentErasuresCreate(ctx, in, erasureParams)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSegmentErasureRechecksAfterAnAddressSuppressionCommits(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteSegmentErasuresCreateParams{
		WorkspaceID: erasureParams.WorkspaceID, SegmentID: idStr(fixtures.SegmentErasureUnblockedInitechID),
	}
	started, err := owner.SiteSegmentErasuresCreate(ctx, &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 1}, params)
	require.NoError(t, err)
	job, ok := started.Job.Get()
	require.True(t, ok)

	scope := env.DB.Scoped(fixtures.InitechID)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	outcomes := env.QueueBehindKey(t, suppressions.EmailLockKey(scope, fixtures.ContactBystanderEmail),
		testhelper.Writer{Name: "suppress", Run: func() error {
			_, err := owner.SiteSuppressionsCreate(ctx, &siteapi.SiteCreateSuppressionInput{
				Destination: fixtures.ContactBystanderEmail,
			}, siteapi.SiteSuppressionsCreateParams{WorkspaceID: params.WorkspaceID})
			return err
		}},
		testhelper.Writer{Name: "erase batch", Run: func() error {
			// test writes: run the batch against the held address lock to order it behind Suppression.
			return erasure.RunBulkErasure(ctx, scope, bulkerasure.RunArgs{
				WorkspaceID: fixtures.InitechID, ErasureID: resources.EntityKey(job.ID),
			})
		}},
	)
	require.NoError(t, outcomes["suppress"])
	require.NoError(t, outcomes["erase batch"])
	view, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(params))
	require.NoError(t, err)
	finished, ok := view.Job.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteContactErasureStateCompleted, finished.ProgressState)
	assert.EqualValues(t, 0, finished.Erased)
	assert.EqualValues(t, 1, finished.Kept)
	kept, err := owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{
		WorkspaceID: params.WorkspaceID, ContactID: idStr(fixtures.ContactBystanderID),
	})
	require.NoError(t, err)
	assert.Equal(t, idStr(fixtures.ContactBystanderID), kept.ID)
}

// ADR 0316: the erasure pins the version it started on, so an edit of the Segment while it runs
// widens nothing, and the Tag only that version names stays held until the erasure ends.
func TestSegmentErasureKeepsItsPinnedVersionWhenTheSegmentIsEdited(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	started, err := owner.SiteSegmentErasuresCreate(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)

	untagged, err := owner.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("untagged@example.com"),
	}, siteapi.SiteContactsCreateParams{WorkspaceID: erasureParams.WorkspaceID})
	require.NoError(t, err)
	widened := `{"kind":"group","combinator":"and","entries":[]}`
	_, err = owner.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, widened)),
	}, siteapi.SiteSegmentsUpdateParams(erasureParams))
	require.NoError(t, err)

	// The Tag is named by the pinned version only, and the erasure still runs.
	err = owner.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{
		WorkspaceID: erasureParams.WorkspaceID, TagID: idStr(fixtures.TagInitechID),
	})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.SiteErrorUsedByKind][]string{siteapi.SiteErrorUsedByKindSegmentErasure: {fixtures.SegmentErasureInitechName}}, usedBy(refused))

	env.PerformEnqueuedJobs(t, bulkerasure.RunArgs{})
	finished, err := owner.SiteSegmentErasurePreviewsGet(ctx, siteapi.SiteSegmentErasurePreviewsGetParams(erasureParams))
	require.NoError(t, err)
	done, set := finished.Job.Get()
	require.True(t, set)
	assert.Equal(t, job.ID, done.ID)
	assert.EqualValues(t, 2, done.Erased)
	assert.Zero(t, done.Kept)
	_, err = owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceID: erasureParams.WorkspaceID, ContactID: untagged.ID})
	require.NoError(t, err)
}

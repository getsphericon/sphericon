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
	"github.com/getsphericon/sphericon/internal/domain/contacts/suppressions"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/contacterasure"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

var erasureParams = siteapi.SiteSegmentErasureOperationsStartParams{
	WorkspaceId: idStr(fixtures.InitechID),
	SegmentId:   idStr(fixtures.SegmentErasureInitechID),
}

func TestSiteSegmentErasureRequiresPermissionAndChecksCount(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	member := env.SiteActor(t, fixtures.MemberMaryEmail)
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	own := siteapi.SiteSegmentErasureOperationsStartParams{
		WorkspaceId: idStr(fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentAllContactsAcmeID),
	}
	stale := &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0}

	_, err := member.SiteSegmentErasureOperationsStart(ctx, stale, own)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	foreign := own
	foreign.SegmentId = erasureParams.SegmentId
	_, err = admin.SiteSegmentErasureOperationsStart(ctx, stale, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	view, err := admin.SiteSegmentErasureOperationsStart(ctx, stale, own)
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(44), view.Count)
	assert.False(t, view.Active)
	assert.False(t, view.Job.IsSet())
	queued := env.JobRowsOf(t, contacterasure.RunSegmentErasureArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestEmptySegmentConfirmationStartsNoJob(t *testing.T) {
	env := testhelper.Setup(t)
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	answer, err := owner.SiteSegmentErasureOperationsStart(t.Context(),
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 0},
		siteapi.SiteSegmentErasureOperationsStartParams{
			WorkspaceId: idStr(fixtures.InitechID), SegmentId: idStr(fixtures.SegmentErasureEmptyInitechID),
		})
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(0), answer.Count)
	assert.False(t, answer.Job.IsSet())
	queued := env.JobRowsOf(t, contacterasure.RunSegmentErasureArgs{}.Kind())
	assert.Empty(t, queued)
}

func TestConcurrentSegmentErasureConfirmationsAdmitOneJob(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	start := func() error {
		_, err := owner.SiteSegmentErasureOperationsStart(t.Context(),
			&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
		return err
	}
	outcomes := env.QueueBehindWorkspaceLock(t, env.DB.Scoped(fixtures.InitechID),
		testhelper.Writer{Name: "first", Run: start},
		testhelper.Writer{Name: "second", Run: start})
	require.NoError(t, outcomes["first"])
	testhelper.SiteRefusal(t, outcomes["second"], http.StatusConflict)
	view, err := owner.SiteSegmentErasureOperationsGet(t.Context(), siteapi.SiteSegmentErasureOperationsGetParams(erasureParams))
	require.NoError(t, err)
	job, set := view.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteSegmentErasureStateRunning, job.ProgressState)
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
	view, err := owner.SiteSegmentErasureOperationsGet(ctx, siteapi.SiteSegmentErasureOperationsGetParams(erasureParams))
	require.NoError(t, err)
	assert.Equal(t, siteapi.NewOptInt32(2), view.Count)

	started, err := owner.SiteSegmentErasureOperationsStart(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteSegmentErasureStateRunning, job.ProgressState)

	// test writes: these writes change the Contact population after confirmation, the race the Erasure must account for
	body := testhelper.SiteContactEdit(ctx, t, owner, fixtures.InitechID, fixtures.ContactBystanderID, func(in *siteapi.SiteUpdateContactInput) {
		in.Tags = []string{}
	})
	_, err = owner.SiteContactsUpdate(ctx, body, siteapi.SiteContactsUpdateParams{
		WorkspaceId: erasureParams.WorkspaceId, ID: idStr(fixtures.ContactBystanderID),
	})
	require.NoError(t, err)
	late, err := owner.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("late@example.com"), Tags: []string{fixtures.TagInitechName},
	}, siteapi.SiteContactsCreateParams{WorkspaceId: erasureParams.WorkspaceId})
	require.NoError(t, err)

	allowPublication := blockPublications(env.Bus, events.NameAuditEntry, 1)
	env.TryPerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})
	partial, err := owner.SiteSegmentErasureOperationsGet(ctx, siteapi.SiteSegmentErasureOperationsGetParams(erasureParams))
	require.NoError(t, err)
	inProgress, set := partial.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteSegmentErasureStateRunning, inProgress.ProgressState)
	assert.EqualValues(t, 1, inProgress.Erased)
	assert.EqualValues(t, 1, inProgress.Kept)
	messages := env.QueuedMessages(t, systemevent.ContactErased)
	requesters := erasedRequesters(messages)
	assert.Equal(t, []string{fmt.Sprintf("user %d", fixtures.InitechOwnerOlgaID)}, requesters)

	allowPublication()
	env.RetryJobs(t, contacterasure.RunSegmentErasureArgs{})
	env.PerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})

	finished, err := owner.SiteSegmentErasureOperationsGet(ctx, siteapi.SiteSegmentErasureOperationsGetParams(erasureParams))
	require.NoError(t, err)
	done, set := finished.Job.Get()
	require.True(t, set)
	assert.Equal(t, siteapi.SiteSegmentErasureStateCompleted, done.ProgressState)
	assert.EqualValues(t, 1, done.Erased)
	assert.EqualValues(t, 1, done.Kept)
	assert.False(t, finished.Active)
	stoppedAfterCompletion, err := owner.SiteSegmentErasureOperationsStop(ctx, siteapi.SiteSegmentErasureOperationsStopParams{
		WorkspaceId: erasureParams.WorkspaceId, SegmentId: erasureParams.SegmentId, ErasureId: done.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, done, *stoppedAfterCompletion)

	held := lookup(t, owner, erasureParams.WorkspaceId, fixtures.ContactErasableEmail)
	assert.False(t, held.ContactHeld)
	assert.EqualValues(t, 1, held.Unsubscribes)
	assert.EqualValues(t, 1, held.Suppressions)
	bystander := lookup(t, owner, erasureParams.WorkspaceId, fixtures.ContactBystanderEmail)
	assert.True(t, bystander.ContactHeld)
	_, err = owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: erasureParams.WorkspaceId, ID: late.ID})
	require.NoError(t, err)

	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.NotContains(t, auditActions(audit), "contact.delete")
	entries := lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == events.ActionSegmentErasure })
	actors := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.InitechOwnerOlgaID)}, actors)
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["kept"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["segment_version"])
	assert.NotContains(t, entries[0].Diff, "condition")
	replayed := env.QueuedMessages(t, systemevent.ContactErased)
	assert.Equal(t, messages, replayed)

	env.PerformEnqueuedJobs(t, jobs.WebhookEventArgs{})
	erasedDeliveries := lo.Filter(env.QueuedDeliveries(t), func(delivery jobs.DeliverWebhookArgs, _ int) bool {
		return delivery.EventName == systemevent.ContactErased
	})
	endpoints := lo.Map(erasedDeliveries, func(delivery jobs.DeliverWebhookArgs, _ int) int64 { return delivery.EndpointID })
	require.Equal(t, []int64{fixtures.WebhookInitechID}, endpoints)
	env.PerformEnqueuedJobs(t, jobs.DeliverWebhookArgs{})
	endpoint, err := owner.SiteWebhooksGet(ctx, siteapi.SiteWebhooksGetParams{
		WorkspaceId: erasureParams.WorkspaceId, ID: idStr(fixtures.WebhookInitechID),
	})
	require.NoError(t, err)
	attempt, found := lo.Find(endpoint.RecentAttempts, func(attempt siteapi.SiteWebhookAttempt) bool {
		return attempt.DeliveryId == erasedDeliveries[0].DeliveryID
	})
	require.True(t, found)
	assert.EqualValues(t, http.StatusNoContent, attempt.HttpStatus.Value)
}

// blockPublications interrupts a candidate or settlement until the test has observed it.
// River can make a short retry immediately available, so those attempts fail too.
func blockPublications(bus *events.Bus, name string, attempt int) (allow func()) {
	blocked := true
	published := 0
	bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, event events.DomainEvent) bool { return event.EventName() == name },
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			published++
			if blocked && published >= attempt {
				return errors.New("interrupted Segment Erasure publication")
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

	started, err := owner.SiteSegmentErasureOperationsStart(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)

	params := siteapi.SiteSegmentErasureOperationsStopParams{
		WorkspaceId: erasureParams.WorkspaceId, SegmentId: erasureParams.SegmentId, ErasureId: job.ID,
	}
	_, err = member.SiteSegmentErasureOperationsStop(ctx, params)
	testhelper.SiteRefusal(t, err, http.StatusForbidden)
	wrongSegment := params
	wrongSegment.SegmentId = idStr(fixtures.SegmentAllContactsInitechID)
	_, err = admin.SiteSegmentErasureOperationsStop(ctx, wrongSegment)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)
	foreignActor := env.SiteActor(t, fixtures.AdminAliceEmail)
	foreign := params
	foreign.WorkspaceId = idStr(fixtures.AcmeID)
	foreign.SegmentId = idStr(fixtures.SegmentAllContactsAcmeID)
	_, err = foreignActor.SiteSegmentErasureOperationsStop(ctx, foreign)
	testhelper.SiteRefusal(t, err, http.StatusNotFound)

	stopped, err := admin.SiteSegmentErasureOperationsStop(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSegmentErasureStateStopped, stopped.ProgressState)
	assert.Zero(t, stopped.Erased)
	assert.EqualValues(t, 2, stopped.Kept)
	env.PerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})

	repeated, err := admin.SiteSegmentErasureOperationsStop(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, *stopped, *repeated)
	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == events.ActionSegmentErasure })
	actors := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.InitechOwnerOlgaID)}, actors)
	assert.Equal(t, events.Became(float64(0)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(2)), entries[0].Diff["kept"])
	assert.Equal(t, events.Became(float64(1)), entries[0].Diff["segment_version"])
	assert.NotContains(t, entries[0].Diff, "condition")
	messages := env.QueuedMessages(t, systemevent.ContactErased)
	assert.Empty(t, messages)

	replacement, err := owner.SiteSegmentErasureOperationsStart(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	next, set := replacement.Job.Get()
	require.True(t, set)
	require.NotEqual(t, job.ID, next.ID)
	repeated, err = admin.SiteSegmentErasureOperationsStop(ctx, params)
	require.NoError(t, err)
	assert.Equal(t, *stopped, *repeated)
}

func TestSegmentErasureStopRecoversADiscardedBatch(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	admin := env.SiteActor(t, fixtures.AdminAliceEmail)
	params := siteapi.SiteSegmentErasureOperationsGetParams{
		WorkspaceId: idStr(fixtures.AcmeID), SegmentId: idStr(fixtures.SegmentAllContactsAcmeID),
	}
	initial, err := admin.SiteSegmentErasureOperationsGet(ctx, params)
	require.NoError(t, err)
	require.Equal(t, siteapi.NewOptInt32(44), initial.Count)
	started, err := admin.SiteSegmentErasureOperationsStart(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 44}, siteapi.SiteSegmentErasureOperationsStartParams(params))
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)

	allowPublication := blockPublications(env.Bus, systemevent.ContactErased, 2)
	env.TryPerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})
	attempts := env.JobRowsOf(t, contacterasure.RunSegmentErasureArgs{}.Kind())
	require.Equal(t, []rivertype.JobState{rivertype.JobStateRetryable}, lo.Map(attempts, func(attempt *rivertype.JobRow, _ int) rivertype.JobState {
		return attempt.State
	}))
	_, err = testhelper.RiverClientOn(t, env.SQLDB).JobCancel(ctx, attempts[0].ID)
	require.NoError(t, err)
	env.EnqueueDiscardedJob(t, contacterasure.RunSegmentErasureArgs{WorkspaceID: fixtures.AcmeID, ErasureID: resources.EntityKey(job.ID)})
	stopParams := siteapi.SiteSegmentErasureOperationsStopParams{
		WorkspaceId: params.WorkspaceId, SegmentId: params.SegmentId, ErasureId: job.ID,
	}
	stopping, err := admin.SiteSegmentErasureOperationsStop(ctx, stopParams)
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSegmentErasureStateStopping, stopping.ProgressState)
	assert.EqualValues(t, 1, stopping.Erased)
	_, err = admin.SiteSegmentErasureOperationsStart(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 44}, siteapi.SiteSegmentErasureOperationsStartParams(params))
	testhelper.SiteRefusal(t, err, http.StatusConflict)

	allowPublication()
	env.PerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})
	view, err := admin.SiteSegmentErasureOperationsGet(ctx, params)
	require.NoError(t, err)
	stopped, set := view.Job.Get()
	require.True(t, set)
	assert.False(t, view.Active)
	assert.Equal(t, siteapi.SiteSegmentErasureStateStopped, stopped.ProgressState)
	assert.EqualValues(t, 25, stopped.Erased)
	assert.Equal(t, int32(19), stopped.Kept)
	audit := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	entries := lo.Filter(audit, func(entry *events.AuditEntry, _ int) bool { return entry.Action == events.ActionSegmentErasure })
	actors := lo.Map(entries, func(entry *events.AuditEntry, _ int) string { return entry.Actor.ID })
	require.Equal(t, []string{testhelper.ID(fixtures.AdminAliceID)}, actors)
	assert.Equal(t, events.Became(float64(25)), entries[0].Diff["erased"])
	assert.Equal(t, events.Became(float64(19)), entries[0].Diff["kept"])
}

func TestArchivedSegmentRefusesNewErasureAndCanStopAnAdmittedJob(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	in := &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}
	started, err := owner.SiteSegmentErasureOperationsStart(ctx, in, erasureParams)
	require.NoError(t, err)
	job, ok := started.Job.Get()
	require.True(t, ok)

	_, err = owner.SiteSegmentsArchive(ctx, siteapi.SiteSegmentsArchiveParams{
		WorkspaceId: erasureParams.WorkspaceId, ID: erasureParams.SegmentId,
	})
	require.NoError(t, err)
	status, err := owner.SiteSegmentErasureOperationsGet(ctx, siteapi.SiteSegmentErasureOperationsGetParams(erasureParams))
	require.NoError(t, err)
	assert.Equal(t, started.Job, status.Job)

	stopped, err := owner.SiteSegmentErasureOperationsStop(ctx, siteapi.SiteSegmentErasureOperationsStopParams{
		WorkspaceId: erasureParams.WorkspaceId, SegmentId: erasureParams.SegmentId, ErasureId: job.ID,
	})
	require.NoError(t, err)
	assert.Equal(t, siteapi.SiteSegmentErasureStateStopped, stopped.ProgressState)

	_, err = owner.SiteSegmentErasureOperationsStart(ctx, in, erasureParams)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
}

func TestSegmentErasureRechecksAfterAnAddressSuppressionCommits(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.InitechOwnerOlgaEmail)
	params := siteapi.SiteSegmentErasureOperationsStartParams{
		WorkspaceId: erasureParams.WorkspaceId, SegmentId: idStr(fixtures.SegmentErasureUnblockedInitechID),
	}
	started, err := owner.SiteSegmentErasureOperationsStart(ctx, &siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 1}, params)
	require.NoError(t, err)
	job, ok := started.Job.Get()
	require.True(t, ok)

	scope := env.DB.Scoped(fixtures.InitechID)
	erasure := testhelper.Module[*contacterasure.UseCase](env)
	outcomes := env.QueueBehindKey(t, suppressions.EmailLockKey(scope, fixtures.ContactBystanderEmail),
		testhelper.Writer{Name: "suppress", Run: func() error {
			_, err := owner.SiteSuppressionsCreate(ctx, &siteapi.SiteCreateSuppressionInput{
				Destination: fixtures.ContactBystanderEmail,
			}, siteapi.SiteSuppressionsCreateParams{WorkspaceId: params.WorkspaceId})
			return err
		}},
		testhelper.Writer{Name: "erase batch", Run: func() error {
			// test writes: run the batch against the held address lock to order it behind Suppression.
			return erasure.RunSegmentErasureBatch(ctx, scope, contacterasure.RunSegmentErasureArgs{
				WorkspaceID: fixtures.InitechID, ErasureID: resources.EntityKey(job.ID),
			})
		}},
	)
	require.NoError(t, outcomes["suppress"])
	require.NoError(t, outcomes["erase batch"])
	view, err := owner.SiteSegmentErasureOperationsGet(ctx, siteapi.SiteSegmentErasureOperationsGetParams(params))
	require.NoError(t, err)
	finished, ok := view.Job.Get()
	require.True(t, ok)
	assert.Equal(t, siteapi.SiteSegmentErasureStateCompleted, finished.ProgressState)
	assert.EqualValues(t, 0, finished.Erased)
	assert.EqualValues(t, 1, finished.Kept)
	kept, err := owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{
		WorkspaceId: params.WorkspaceId, ID: idStr(fixtures.ContactBystanderID),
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
	started, err := owner.SiteSegmentErasureOperationsStart(ctx,
		&siteapi.SiteStartSegmentErasureInput{ConfirmedCount: 2}, erasureParams)
	require.NoError(t, err)
	job, set := started.Job.Get()
	require.True(t, set)

	untagged, err := owner.SiteContactsCreate(ctx, &siteapi.SiteCreateContactInput{
		Email: siteapi.NewOptString("untagged@example.com"),
	}, siteapi.SiteContactsCreateParams{WorkspaceId: erasureParams.WorkspaceId})
	require.NoError(t, err)
	widened := `{"kind":"group","combinator":"and","entries":[]}`
	_, err = owner.SiteSegmentsUpdate(ctx, &siteapi.SiteUpdateSegmentInput{
		Condition: siteapi.NewOptSegmentConditionInput(testhelper.ConditionInput[siteapi.SegmentConditionInput](t, widened)),
	}, siteapi.SiteSegmentsUpdateParams{WorkspaceId: erasureParams.WorkspaceId, ID: erasureParams.SegmentId})
	require.NoError(t, err)

	// The Tag is named by the pinned version only, and the erasure still runs.
	err = owner.SiteTagsDelete(ctx, siteapi.SiteTagsDeleteParams{
		WorkspaceId: erasureParams.WorkspaceId, ID: idStr(fixtures.TagInitechID),
	})
	refused := testhelper.SiteRefusal(t, err, http.StatusConflict)
	assert.Equal(t, map[siteapi.UsedByKind][]string{siteapi.UsedByKindSegmentErasure: {fixtures.SegmentErasureInitechName}}, usedBy(refused))

	env.PerformEnqueuedJobs(t, contacterasure.RunSegmentErasureArgs{})
	finished, err := owner.SiteSegmentErasureOperationsGet(ctx, siteapi.SiteSegmentErasureOperationsGetParams(erasureParams))
	require.NoError(t, err)
	done, set := finished.Job.Get()
	require.True(t, set)
	assert.Equal(t, job.ID, done.ID)
	assert.EqualValues(t, 2, done.Erased)
	assert.Zero(t, done.Kept)
	_, err = owner.SiteContactsGet(ctx, siteapi.SiteContactsGetParams{WorkspaceId: erasureParams.WorkspaceId, ID: untagged.ID})
	require.NoError(t, err)
}

package site_test

import (
	"maps"
	"net/http"
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const (
	broadcastCreatedAction = "instance_activity.broadcast_created"
	broadcastStartedAction = "instance_activity.broadcast_sending_started"
)

func TestInstanceActivityRecordsBroadcastDraftCreation(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.GlobexID)
	author := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.OwnerJaneEmail)

	b, err := author.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
		Name: "Draft newsletter",
		Content: testhelper.SiteEmailContent(siteapi.EmailBroadcastContentInput{
			Subject: siteapi.NewOptString("Newsletter subject"),
			Doc:     testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Newsletter text")),
		}),
		SegmentId: siteapi.NewOptEntityId(fixtures.SegmentAllContactsAcmeID),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceId: fixtures.AcmeID})
	require.NoError(t, err)
	require.Equal(t, siteapi.BroadcastStatusDraft, b.Status)

	created := soleActivityEvent(t, reader, fixtures.GlobexID, broadcastCreatedAction)
	assertBroadcastActivity(t, created, int64(b.ID), time.Time(b.CreatedAt))
	assert.Equal(t, strconv.FormatInt(fixtures.OwnerJohnID, 10), created.SubjectId)
	contactID, linked := created.ContactId.Get()
	require.True(t, linked)
	contact, err := reader.SiteContactsGet(t.Context(), siteapi.SiteContactsGetParams{WorkspaceId: fixtures.GlobexID, ID: contactID})
	require.NoError(t, err)
	assert.Equal(t, created.SubjectId, contact.SubjectId.Or(""))
	assert.Empty(t, contact.Email)
	starts := activityEvents(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assert.Empty(t, starts)
}

func assertBroadcastActivity(t *testing.T, e siteapi.SiteEventResource, id int64, occurredAt time.Time) {
	t.Helper()
	require.NotNil(t, e.Properties.Value)
	source := activitySourceWorkspace(t, &e)
	assert.Equal(t, strconv.FormatInt(fixtures.AcmeID, 10), source)
	assert.JSONEq(t, strconv.Quote(strconv.FormatInt(id, 10)), string(e.Properties.Value["broadcastId"]))
	assert.ElementsMatch(t, []string{"sourceWorkspaceId", "broadcastId"}, slices.Collect(maps.Keys(e.Properties.Value)))
	assert.WithinDuration(t, occurredAt.Truncate(time.Second), time.Time(e.OccurredAt), 0)
	assert.True(t, e.Email.IsNull())
	assert.True(t, e.EmailSubject.IsNull())
}
func TestInstanceActivityRecordsBroadcastSendOnceForItsUser(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Second))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.GlobexID)
	sender := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.OwnerJaneEmail)
	id := siteapi.EntityId(fixtures.BroadcastDraftID)
	revision := siteapi.Revision(env.BroadcastRevision(t.Context(), t, int64(id)))
	params := siteapi.SiteBroadcastsSendParams{WorkspaceId: fixtures.AcmeID, ID: id}

	sent, err := sender.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: revision}, params)
	require.NoError(t, err)
	require.Equal(t, siteapi.BroadcastStatusSending, sent.Status)

	started := soleActivityEvent(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assertBroadcastActivity(t, started, int64(id), clock.Now())
	assert.Equal(t, strconv.FormatInt(fixtures.OwnerJohnID, 10), started.SubjectId)
	assert.False(t, started.ContactId.IsNull())

	_, err = sender.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: sent.Revision}, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	env.DeliverQueuedBroadcasts(t)

	after := soleActivityEvent(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assert.Equal(t, started, after)
}

func TestInstanceActivityRecordsOnlyTheCurrentScheduledBroadcastStart(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Minute))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	setActivityDestination(t, activityStaff(t, env, clock.Now()), fixtures.GlobexID)
	sender := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.OwnerJaneEmail)
	id := int64(fixtures.BroadcastDraftID)

	withdrawnAt := clock.Now().Add(time.Hour)
	_, err := scheduleAcmeDraftAt(t, env, sender, testhelper.SiteLocal(withdrawnAt))
	require.NoError(t, err)
	unschedule(t, env, id)
	clock.Set(withdrawnAt)
	env.DeliverQueuedBroadcasts(t)
	afterWithdrawal := activityEvents(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assert.Empty(t, afterWithdrawal)

	supersededAt := clock.Now().Add(time.Hour)
	currentAt := supersededAt.Add(time.Hour)
	_, err = scheduleAcmeDraftAt(t, env, sender, testhelper.SiteLocal(supersededAt))
	require.NoError(t, err)
	_, err = scheduleAcmeDraftAt(t, env, sender, testhelper.SiteLocal(currentAt))
	require.NoError(t, err)
	afterRescheduling := activityEvents(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assert.Empty(t, afterRescheduling)

	clock.Set(supersededAt)
	stale := testhelper.Module[*broadcasts.Delivery](env).RunQueued(t.Context(), env.DB.Scoped(fixtures.AcmeID), broadcasts.SendArgs{
		WorkspaceID: fixtures.AcmeID, BroadcastID: id, ScheduledAt: &supersededAt,
	})
	require.NoError(t, stale.Err)
	afterStaleJob := activityEvents(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assert.Empty(t, afterStaleJob)

	clock.Set(currentAt)
	// Redeliver the plan before any recipient is processed, while the Broadcast is still sending.
	env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: fixtures.AcmeID, BroadcastID: id, ScheduledAt: &currentAt})
	env.DeliverQueuedBroadcasts(t)

	started := soleActivityEvent(t, reader, fixtures.GlobexID, broadcastStartedAction)
	assertBroadcastActivity(t, started, id, currentAt)
	assert.Empty(t, started.SubjectId)
	assert.True(t, started.ContactId.IsNull())
}

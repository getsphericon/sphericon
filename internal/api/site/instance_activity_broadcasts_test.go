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

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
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
	author := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)

	b, err := author.SiteEmailBroadcastsCreate(t.Context(), &siteapi.SiteCreateEmailBroadcastInput{
		Name: "Draft newsletter",
		Variants: testhelper.SiteEmailVariants(siteapi.EmailBroadcastVariantInput{
			Subject: siteapi.NewOptString("Newsletter subject"),
			Doc:     testhelper.Blocks[[]siteapi.EmailBlock](t, testhelper.ParagraphBlocks("Newsletter text")),
		}),
		SegmentID: siteapi.NewOptEntityID(testhelper.EID[siteapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
	}, siteapi.SiteEmailBroadcastsCreateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID)})
	require.NoError(t, err)
	require.Equal(t, siteapi.BroadcastSendStateDraft, b.SendState)

	created := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, broadcastCreatedAction)
	assertBroadcastActivity(t, &created, testhelper.Key(b.ID), time.Time(b.CreatedAt))
	requireInternalContact(t, reader, fixtures.ActivityDestinationID, &created)
	starts := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assert.Empty(t, starts)
}

func assertBroadcastActivity(t *testing.T, e *siteapi.SiteEventResource, id int64, occurredAt time.Time) {
	t.Helper()
	source := activitySourceWorkspace(t, e)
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
	sender := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	id := testhelper.EID[siteapi.EntityID](fixtures.BroadcastDraftID)
	revision := siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(id)))
	params := siteapi.SiteBroadcastsSendParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.AcmeID), BroadcastID: id}

	sent, err := sender.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: revision}, params)
	require.NoError(t, err)
	require.Equal(t, siteapi.BroadcastSendStateSending, sent.SendState)

	started := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assertBroadcastActivity(t, &started, testhelper.Key(id), clock.Now())
	assert.Empty(t, started.SubjectID)
	assert.False(t, started.ContactID.IsNull())

	_, err = sender.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: sent.Revision}, params)
	testhelper.SiteRefusal(t, err, http.StatusConflict)
	env.DeliverQueuedBroadcasts(t)

	after := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assert.Equal(t, started, after)
}

func TestInstanceActivityRecordsOnlyTheCurrentScheduledBroadcastStart(t *testing.T) {
	clock := testhelper.NewClock(time.Now().Truncate(time.Minute))
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now))
	sender := env.SiteActor(t, fixtures.OwnerJohnEmail)
	reader := env.SiteActor(t, fixtures.ActivityDestinationOwnerEmail)
	id := int64(fixtures.BroadcastDraftID)

	withdrawnAt := clock.Now().Add(time.Hour)
	_, err := scheduleAcmeDraftAt(t, env, sender, testhelper.SiteLocal(withdrawnAt))
	require.NoError(t, err)
	unschedule(t, env, id)
	clock.Set(withdrawnAt)
	env.DeliverQueuedBroadcasts(t)
	afterWithdrawal := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assert.Empty(t, afterWithdrawal)

	supersededAt := clock.Now().Add(time.Hour)
	currentAt := supersededAt.Add(time.Hour)
	_, err = scheduleAcmeDraftAt(t, env, sender, testhelper.SiteLocal(supersededAt))
	require.NoError(t, err)
	_, err = scheduleAcmeDraftAt(t, env, sender, testhelper.SiteLocal(currentAt))
	require.NoError(t, err)
	afterRescheduling := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assert.Empty(t, afterRescheduling)

	clock.Set(supersededAt)
	// test writes: the queued run is the stale job under test: it must record no start
	stale := testhelper.Module[*broadcasts.Delivery](env).RunQueued(t.Context(), env.DB.Scoped(fixtures.AcmeID), broadcasts.SendArgs{
		WorkspaceID: fixtures.AcmeID, BroadcastID: id, ScheduledAt: &supersededAt,
	})
	require.NoError(t, stale.Err)
	afterStaleJob := env.ActivityEvents(t, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assert.Empty(t, afterStaleJob)

	clock.Set(currentAt)
	// Redeliver the plan before any recipient is processed, while the Broadcast is still sending.
	env.EnqueueJob(t, broadcasts.SendArgs{WorkspaceID: fixtures.AcmeID, BroadcastID: id, ScheduledAt: &currentAt})
	env.DeliverQueuedBroadcasts(t)

	started := soleActivityEvent(t, env, reader, fixtures.ActivityDestinationID, broadcastStartedAction)
	assertBroadcastActivity(t, &started, id, currentAt)
	assert.Empty(t, started.SubjectID)
	assert.True(t, started.ContactID.IsNull())
}

// unschedule clears the schedule of the Acme Broadcast id, as a person withdraws it.
func unschedule(t *testing.T, env *testhelper.TestEnv, id int64) {
	t.Helper()
	// test writes: the withdrawal of the schedule is the operation under test: its start must record no Instance activity
	_, err := env.ExternalScoped(t, apitokens.ScopeBroadcastsSend).EmailBroadcastsUnschedule(t.Context(), externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: testhelper.EID[externalapi.EntityID](id)})
	require.NoError(t, err)
}

package events_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventjournalentry"
	"github.com/getsphericon/sphericon/ent/scoped"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

type failAfterReplayInsert struct {
	events.JobQueue

	failure error
}

func (q failAfterReplayInsert) InsertManyTx(ctx context.Context, tx *sql.Tx, params []river.InsertManyParams) ([]*rivertype.JobInsertResult, error) {
	if _, err := q.JobQueue.InsertManyTx(ctx, tx, params); err != nil {
		return nil, err
	}
	return nil, q.failure
}

func TestReplayQueueFailureRollsBackEvenAnInsertedPrefix(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	s := scoped.New(env.DB, fixtures.AcmeID)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID}))
	removeReportJobs(t, env, s, jobs.MessageObservationArgs{})
	queue := testhelper.RiverClientOn(t, env.SQLDB)
	boom := errors.New("queue failed after inserting")
	env.Bus.UseJobs(failAfterReplayInsert{JobQueue: queue, failure: boom})
	result, err := env.Bus.Replay(t.Context(), fixtures.AcmeID, events.ReplayRequest{Consumer: jobs.MessageObservationArgs{}.Kind(), From: at, Before: at.Add(time.Minute)})
	require.ErrorIs(t, err, boom)
	assert.Zero(t, result.Enqueued)
	observations := env.JobsOf(t, jobs.MessageObservationArgs{}.Kind())
	assert.Empty(t, observations)
}

// Removing the original jobs simulates River's cleanup, through River's own delete: the jobs of
// kinds that name the Workspace of s.
func removeReportJobs(t *testing.T, env *testhelper.TestEnv, s *scoped.Scoped, kinds ...river.JobArgs) {
	t.Helper()
	var ids []int64
	for _, args := range kinds {
		for _, row := range env.JobRowsOf(t, args.Kind()) {
			var named jobkind.Workspace
			require.NoError(t, json.Unmarshal(row.EncodedArgs, &named))
			if named.WorkspaceID == s.WorkspaceID() {
				ids = append(ids, row.ID)
			}
		}
	}
	if len(ids) == 0 {
		return
	}
	_, err := testhelper.RiverClientOn(t, env.SQLDB).JobDeleteMany(t.Context(), river.NewJobDeleteManyParams().IDs(ids...))
	require.NoError(t, err)
}

func TestReplayReappliesOnlyTheSelectedReportWithItsOriginalObservation(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	now := at
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return now }))
	s := scoped.New(env.DB, fixtures.AcmeID)
	for _, fact := range []events.DomainEvent{
		&sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, ContactID: fixtures.ContactAliceID, Email: fixtures.ContactAliceEmail, ObservedAt: at.Add(-time.Minute)},
		&sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, ObservedAt: at.Add(-2 * time.Minute)},
		&sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, Machine: true},
		&sendingevents.MessageClick{Channel: channels.Email, WorkspaceID: fixtures.InitechID, OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID},
	} {
		require.NoError(t, env.Bus.Publish(t.Context(), fact))
	}
	// A later recording belongs to neither the requested half-open interval nor its replay.
	now = at.Add(time.Hour)
	require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.MessageClick{Channel: channels.Email, WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID}))
	removeReportJobs(t, env, s, jobs.MessageObservationArgs{})
	beforeJournal := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.AcmeID)).Order(eventjournalentry.ByID()).IDsX(t.Context())
	beforeWebhooks := env.JobsOf(t, jobs.WebhookEventArgs{}.Kind())
	in := events.ReplayRequest{Consumer: jobs.MessageObservationArgs{}.Kind(), From: at, Before: at.Add(time.Hour), DryRun: true}
	preview, err := env.Bus.Replay(t.Context(), fixtures.AcmeID, in)
	require.NoError(t, err)
	assert.Equal(t, events.ReplayResult{Matched: 2}, preview)
	workspaces := workspacesOfJobs(t, env, jobs.MessageObservationArgs{}.Kind())
	assert.Equal(t, []int64{fixtures.InitechID}, workspaces, "another Workspace's original job stays")
	in.DryRun = false
	for range 2 {
		result, err := env.Bus.Replay(t.Context(), fixtures.AcmeID, in)
		require.NoError(t, err)
		assert.Equal(t, events.ReplayResult{Matched: 2, Enqueued: 2}, result)
		env.PerformEnqueuedJobsNewestFirst(t, jobs.MessageObservationArgs{})
	}
	msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageTrackingSampleID)
	require.NotNil(t, msg.OpenedAt)
	assert.True(t, at.Add(-2*time.Minute).Equal(*msg.OpenedAt))
	assert.Nil(t, msg.ClickedAt, "the later recording was not replayed")
	assert.Equal(t, beforeJournal, env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.AcmeID)).Order(eventjournalentry.ByID()).IDsX(t.Context()), "replay does not republish")
	afterWebhooks := env.JobsOf(t, jobs.WebhookEventArgs{}.Kind())
	assert.Equal(t, beforeWebhooks, afterWebhooks, "no general fan-out")
	assert.NotContains(t, string(env.DB.EventJournalEntry.Query().Where(eventjournalentry.Name(systemevent.EmailOpened)).FirstX(t.Context()).Inputs), fixtures.ContactAliceEmail)
}

func TestReplayRefusesUnsupportedConsumersVersionsAndOversizedRangesWithoutPartialJobs(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	s := scoped.New(env.DB, fixtures.AcmeID)
	for range 2 {
		require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: fixtures.AcmeID, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID}))
	}
	removeReportJobs(t, env, s, jobs.MessageObservationArgs{})
	in := events.ReplayRequest{Consumer: jobs.MessageObservationArgs{}.Kind(), From: at, Before: at.Add(time.Minute), Limit: 1}
	_, err := env.Bus.Replay(t.Context(), fixtures.AcmeID, in)
	require.ErrorIs(t, err, events.ErrReplayRangeTooLarge)
	consumerJobs := env.JobsOf(t, in.Consumer)
	assert.Empty(t, consumerJobs)
	in.Limit = 2
	in.Consumer = jobs.NoticeEventArgs{}.Kind()
	_, err = env.Bus.Replay(t.Context(), fixtures.AcmeID, in)
	require.ErrorIs(t, err, events.ErrReplayConsumerUnsupported)
	in.Consumer = jobs.MessageObservationArgs{}.Kind()

	// The same consumer after an unsupported input-schema change must refuse the retained
	// history, rather than silently decoding it under the new schema. Dry runs validate too.
	bus := events.New(entclient.Core.New(env.SQLDB), func() time.Time { return at }, registry)
	consumers := jobs.EventConsumers()
	consumers[0].Replay = events.RetainForReplay[jobs.MessageObservationArgs](2)
	bus.UseConsumers(consumers...)
	in.DryRun = true
	_, err = bus.Replay(t.Context(), fixtures.AcmeID, in)
	require.ErrorContains(t, err, "unsupported input version 1")
	consumerJobs = env.JobsOf(t, in.Consumer)
	assert.Empty(t, consumerJobs)

	in.From = in.Before
	_, err = env.Bus.Replay(t.Context(), fixtures.AcmeID, in)
	require.ErrorContains(t, err, "nonempty recorded-time interval")
	in.From = at
	in.Limit = events.MaxReplayEntries + 1
	_, err = env.Bus.Replay(t.Context(), fixtures.AcmeID, in)
	require.ErrorContains(t, err, "replay limit")
}

func TestReplayMeasurementsSurviveContactErasureAndNeverRestoreIdentity(t *testing.T) {
	for name, apply := range map[string]func(erase, replay func()){
		"erasure-before-replay": func(erase, replay func()) { erase(); replay() },
		"replay-before-erasure": func(erase, replay func()) { replay(); erase() },
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
			s := scoped.New(env.DB, fixtures.InitechID)
			require.NoError(t, env.Bus.Publish(t.Context(), &sendingevents.EmailEngagement{Action: systemevent.EmailOpened, WorkspaceID: fixtures.InitechID, ContactID: fixtures.ContactErasableID, Email: fixtures.ContactErasableEmail, OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID}))
			require.NoError(t, env.Bus.Publish(t.Context(), &contactevents.MessageUnsubscribed{WorkspaceID: fixtures.InitechID, OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID, ObservedAt: at}))
			removeReportJobs(t, env, s, jobs.MessageObservationArgs{}, jobs.BroadcastUnsubscribeEventArgs{})
			erase := func() {
				client := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InitechID, apitokens.ScopeContactsErase))
				// test writes: the Contact erasure is the operation under test: the replay measurements must survive it
				require.NoError(t, client.ContactsDelete(t.Context(), externalapi.ContactsDeleteParams{ContactID: testhelper.EID[externalapi.EntityID](fixtures.ContactErasableID)}))
			}
			replay := func() {
				for range 2 {
					// The observation consumer retains the open and the unsubscribe stamp; the Broadcast's, the unsubscribe.
					for _, consumer := range []struct {
						args     river.JobArgs
						retained int
					}{{jobs.MessageObservationArgs{}, 2}, {jobs.BroadcastUnsubscribeEventArgs{}, 1}} {
						args := consumer.args
						result, err := env.Bus.Replay(t.Context(), fixtures.InitechID, events.ReplayRequest{Consumer: args.Kind(), From: at, Before: at.Add(time.Minute)})
						require.NoError(t, err)
						assert.Equal(t, consumer.retained, result.Enqueued)
						env.PerformEnqueuedJobs(t, args)
					}
				}
			}
			apply(erase, replay)
			msg := env.Unscoped.OutboundMessage.GetX(t.Context(), fixtures.OutboundMessageErasableBroadcastID)
			assert.Nil(t, msg.ContactID)
			assert.Empty(t, msg.Destination)
			require.NotNil(t, msg.OpenedAt)
			assert.True(t, at.Equal(*msg.OpenedAt))
			recipient := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientErasableID)
			assert.Zero(t, recipient.ContactID)
			require.NotNil(t, recipient.UnsubscribedAt)
			assert.True(t, at.Equal(*recipient.UnsubscribedAt))
		})
	}
}

func TestReplayAndJournalRespectWorkspacePurge(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
	for _, ws := range []int64{fixtures.AcmeID, fixtures.InitechID} {
		require.NoError(t, env.Bus.Publish(t.Context(), &contactevents.MessageUnsubscribed{WorkspaceID: ws, OutboundMessageID: fixtures.OutboundMessageTrackingSampleID, ObservedAt: at}))
	}
	require.NoError(t, env.Bus.Publish(t.Context(), &identityevents.PasskeyChange{Action: identityevents.NameUserPasskeyAdded, Email: "private@example.com"}))
	require.NoError(t, env.Bus.WithinWorkspacePurgeTx(t.Context(), func(tx *ent.Client) error {
		return env.Bus.PurgeWorkspaceJobsIn(t.Context(), tx, fixtures.InitechID)
	}))
	erased := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.InitechID)).IDsX(t.Context())
	assert.Empty(t, erased)
	acme := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.AcmeID)).AllX(t.Context())
	assert.Contains(t, lo.Map(acme, func(e *ent.EventJournalEntry, _ int) string { return e.Name }), contactevents.NameMessageUnsubscribed)
	instance, err := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceIDIsNil(), eventjournalentry.Name(identityevents.NameUserPasskeyAdded)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, instance.WorkspaceID)
	result, err := env.Bus.Replay(t.Context(), fixtures.InitechID, events.ReplayRequest{Consumer: jobs.BroadcastUnsubscribeEventArgs{}.Kind(), From: at, Before: at.Add(time.Minute)})
	require.NoError(t, err)
	assert.Zero(t, result.Matched)
}

func TestReplayRefusesAWorkspaceInItsDeletionWindow(t *testing.T) {
	at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
	env := testhelper.Setup(t)

	_, err := env.Bus.Replay(t.Context(), fixtures.BluthID, events.ReplayRequest{Consumer: jobs.BroadcastUnsubscribeEventArgs{}.Kind(), From: at, Before: at.Add(time.Minute)})

	require.ErrorIs(t, err, events.ErrReplayWorkspaceUnavailable)
}

func TestReplayBroadcastAttributionConvergesAcrossDistinctFactsInEitherOrder(t *testing.T) {
	for name, perform := range map[string]func(*testing.T, *testhelper.TestEnv){
		"oldest-first": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			env.PerformEnqueuedJobs(t, jobs.BroadcastUnsubscribeEventArgs{})
		},
		"newest-first": func(t *testing.T, env *testhelper.TestEnv) {
			t.Helper()
			env.PerformEnqueuedJobsNewestFirst(t, jobs.BroadcastUnsubscribeEventArgs{})
		},
	} {
		t.Run(name, func(t *testing.T) {
			at := time.Date(2026, 11, 8, 2, 0, 0, 0, time.UTC)
			env := testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at }))
			s := scoped.New(env.DB, fixtures.InitechID)
			for _, observed := range []time.Time{at.Add(-time.Minute), at} {
				require.NoError(t, env.Bus.Publish(t.Context(), &contactevents.MessageUnsubscribed{WorkspaceID: fixtures.InitechID, OutboundMessageID: fixtures.OutboundMessageErasableBroadcastID, ObservedAt: observed}))
			}
			removeReportJobs(t, env, s, jobs.BroadcastUnsubscribeEventArgs{})
			for range 2 {
				result, err := env.Bus.Replay(t.Context(), fixtures.InitechID, events.ReplayRequest{Consumer: jobs.BroadcastUnsubscribeEventArgs{}.Kind(), From: at, Before: at.Add(time.Minute)})
				require.NoError(t, err)
				assert.Equal(t, 2, result.Enqueued)
				perform(t, env)
				recipient := env.Unscoped.BroadcastRecipient.GetX(t.Context(), fixtures.BroadcastRecipientErasableID)
				require.NotNil(t, recipient.UnsubscribedAt)
				assert.True(t, at.Add(-time.Minute).Equal(*recipient.UnsubscribedAt), "attribution keeps the earliest accepted observation")
			}
		})
	}
}

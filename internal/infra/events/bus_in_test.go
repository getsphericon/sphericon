package events_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Every client a bus transaction hands out is one PublishIn and the ways of queuing take.
var (
	_ events.InTx = (*ent.Client)(nil)
	_ events.InTx = (*scoped.Scoped)(nil)
	_ events.InTx = (*scoped.WorkspaceLocked)(nil)
	_ events.InTx = (*scoped.DestinationLocked)(nil)
)

// sendJob is a send job for recipient.
func sendJob(recipient int64) broadcasts.SendRecipientArgs {
	return broadcasts.SendRecipientArgs{WorkspaceID: fixtures.AcmeID, RecipientID: recipient, BroadcastID: 1}
}

// unique makes a job one of a kind by its args.
func unique() *river.InsertOpts {
	return &river.InsertOpts{UniqueOpts: river.UniqueOpts{ByArgs: true}}
}

// waitingSend reports whether a send job for recipient is unfinished, as the transaction in is
// bound to sees it.
func waitingSend(ctx context.Context, bus *events.Bus, in events.InTx, recipient int64) (bool, error) {
	return bus.UnfinishedIn(ctx, in, broadcasts.SendRecipientArgs{}.Kind(), map[string]any{"recipient_id": recipient})
}

// queueEveryWay queues a send job each way the bus offers, for the recipients first to first+4,
// and asks about one of them.
func queueEveryWay(ctx context.Context, t *testing.T, bus *events.Bus, in events.InTx, first int64) {
	t.Helper()
	require.NoError(t, bus.EnqueueIn(ctx, in, sendJob(first), nil))

	added, err := bus.EnqueueNewIn(ctx, in, sendJob(first+1), unique())
	require.NoError(t, err)
	assert.True(t, added, "no job stands for it yet")
	added, err = bus.EnqueueNewIn(ctx, in, sendJob(first+1), unique())
	require.NoError(t, err)
	assert.False(t, added, "a job stands for it")

	require.NoError(t, bus.EnqueueNowIn(ctx, in, sendJob(first+2), unique()))
	require.NoError(t, bus.EnqueueManyIn(ctx, in, []river.JobArgs{sendJob(first + 3), sendJob(first + 4)}))

	found, err := waitingSend(ctx, bus, in, first+4)
	require.NoError(t, err)
	assert.True(t, found, "the transaction sees its own job")
	found, err = waitingSend(ctx, bus, in, first+5)
	require.NoError(t, err)
	assert.False(t, found, "no job was queued for it")
}

// Every way of queuing works with each client a bus transaction hands out, and what it queues
// exists only once that transaction commits.
func TestEveryWayOfQueuingJoinsTheTransactionOfItsClient(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)
	boom := errors.New("producer failed")

	// each opens a transaction of the bus and hands run the client of it
	openers := map[string]func(run func(in events.InTx) error) error{
		"the client": func(run func(events.InTx) error) error {
			return env.Bus.WithinTx(ctx, func(tx *ent.Client) error { return run(tx) })
		},
		"a scope": func(run func(events.InTx) error) error {
			return env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error { return run(ts) })
		},
		"the Workspace lock": func(run func(events.InTx) error) error {
			return env.Bus.WithinWorkspaceLockTx(ctx, scope, func(l *scoped.WorkspaceLocked) error { return run(l) })
		},
		"the Destination lock": func(run func(events.InTx) error) error {
			return env.Bus.WithinDestinationLockTx(ctx, scope, []int64{42}, func(l *scoped.DestinationLocked) error { return run(l) })
		},
	}
	first := int64(1000)
	for name, within := range openers {
		first += 100
		err := within(func(in events.InTx) error {
			queueEveryWay(ctx, t, env.Bus, in, first)
			return boom
		})
		require.ErrorIs(t, err, boom, name)
		for recipient := first; recipient < first+5; recipient++ {
			rolledBack := queuedBroadcastsFor(t, env, recipient)
			assert.Empty(t, rolledBack, "%s: recipient %d", name, recipient)
		}

		require.NoError(t, within(func(in events.InTx) error {
			queueEveryWay(ctx, t, env.Bus, in, first)
			return nil
		}), name)
		for recipient := first; recipient < first+5; recipient++ {
			committed := queuedBroadcastsFor(t, env, recipient)
			assert.Equal(t, []float64{1}, committed, "%s: one job each for recipient %d", name, recipient)
		}
	}
}

// A job that must run now and matches one that was put off makes that one run at once.
func TestEnqueueNowInRunsThePutOffJobAtOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	later := unique()
	later.ScheduledAt = time.Now().Add(time.Hour)

	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		require.NoError(t, env.Bus.EnqueueIn(ctx, tx, sendJob(931), later))
		return env.Bus.EnqueueNowIn(ctx, tx, sendJob(931), unique())
	}))

	rows := env.JobRowsOf(t, broadcasts.SendRecipientArgs{}.Kind())
	states := lo.Map(rows, func(r *rivertype.JobRow, _ int) rivertype.JobState { return r.State })
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateAvailable}, states, "the one job runs now")
}

// publishAndEnqueueIn publishes a ContactCreated for email and queues a send job for recipient in
// the transaction in is bound to.
func publishAndEnqueueIn(ctx context.Context, bus *events.Bus, in events.InTx, email string, recipient int64) error {
	if err := bus.PublishIn(ctx, in, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: email}); err != nil {
		return err
	}
	return bus.EnqueueIn(ctx, in, broadcasts.SendRecipientArgs{WorkspaceID: fixtures.AcmeID, RecipientID: recipient, BroadcastID: 1}, nil)
}

// queuedBroadcastsFor returns the broadcast IDs in send jobs for this recipient.
func queuedBroadcastsFor(t *testing.T, env *testhelper.TestEnv, recipient int64) []float64 {
	t.Helper()
	var broadcastIDs []float64
	for _, args := range env.JobsOf(t, broadcasts.SendRecipientArgs{}.Kind()) {
		if args["recipient_id"] == float64(recipient) {
			id, ok := args["broadcast_id"].(float64)
			require.True(t, ok)
			broadcastIDs = append(broadcastIDs, id)
		}
	}
	return broadcastIDs
}

// The event and the job go in the transaction the scope is bound to: they commit with it and
// roll back with it.
func TestPublishInAndEnqueueInJoinTheScopesTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)
	boom := errors.New("producer failed")

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
		require.NoError(t, publishAndEnqueueIn(ctx, env.Bus, ts, "in-rolled-back@example.com", 901))
		return boom
	})
	require.ErrorIs(t, err, boom)
	matchingCreated := createdFor(t, env, "in-rolled-back@example.com")
	assert.Empty(t, matchingCreated, "the event rolls back with the transaction")
	matchingBroadcasts := queuedBroadcastsFor(t, env, 901)
	assert.Empty(t, matchingBroadcasts, "and so does the job")

	require.NoError(t, env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
		return publishAndEnqueueIn(ctx, env.Bus, ts, "in-committed@example.com", 902)
	}))
	committedCreated := createdFor(t, env, "in-committed@example.com")
	assert.Equal(t, []*contactevents.ContactCreated{{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "in-committed@example.com"}}, committedCreated, "the event commits with the transaction")
	committedBroadcasts := queuedBroadcastsFor(t, env, 902)
	assert.Equal(t, []float64{1}, committedBroadcasts, "and so does the job")
}

// Every client a transaction of the bus hands out reaches its transaction: the tx-bound client,
// both scopes of a hand-over and the scope that holds the Workspace lock.
func TestPublishInReachesEveryClientOfABusTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)

	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		return publishAndEnqueueIn(ctx, env.Bus, tx, "in-client@example.com", 911)
	}))
	require.NoError(t, env.Bus.WithinHandOverTx(ctx, scope, fixtures.InitechID, func(to, from *scoped.Scoped) error {
		if err := publishAndEnqueueIn(ctx, env.Bus, to, "in-to@example.com", 912); err != nil {
			return err
		}
		return publishAndEnqueueIn(ctx, env.Bus, from, "in-from@example.com", 913)
	}))
	require.NoError(t, env.Bus.WithinWorkspaceLockTx(ctx, scope, func(l *scoped.WorkspaceLocked) error {
		return publishAndEnqueueIn(ctx, env.Bus, l, "in-locked@example.com", 914)
	}))

	for email, recipient := range map[string]int64{
		"in-client@example.com": 911, "in-to@example.com": 912, "in-from@example.com": 913, "in-locked@example.com": 914,
	} {
		committedCreated := createdFor(t, env, email)
		assert.Equal(t, []*contactevents.ContactCreated{{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: email}}, committedCreated, email)
		committedBroadcasts := queuedBroadcastsFor(t, env, recipient)
		assert.Equal(t, []float64{1}, committedBroadcasts, email)
	}
}

// PublishIn publishes in the transaction of its client: what the bus runs once an Event is
// stored runs once that transaction committed.
func TestPublishInRunsOnStoredAfterTheCommit(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	var stored []string
	env.Bus.OnStored(func(_ context.Context, ev events.DomainEvent) {
		if c, ok := ev.(*contactevents.ContactCreated); ok {
			stored = append(stored, c.Email)
		}
	})

	require.NoError(t, env.Bus.WithinScopedTx(ctx, scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
		require.NoError(t, env.Bus.PublishIn(ctx, ts, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "in-stored@example.com"}))
		assert.Empty(t, stored, "nothing runs before the commit")
		return nil
	}))
	assert.Equal(t, []string{"in-stored@example.com"}, stored)
}

// A client bound to no transaction of the bus is refused: the bus never opens one for it.
func TestPublishInRefusesAClientOutsideABusTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	other := events.New(entclient.Core.New(env.SQLDB), time.Now, registry)

	refused := func(t *testing.T, in events.InTx) {
		t.Helper()
		require.ErrorIs(t, publishAndEnqueueIn(ctx, env.Bus, in, "in-refused@example.com", 921), events.ErrNotInBusTx)
		require.ErrorIs(t, env.Bus.EnqueueIn(ctx, in, sendJob(921), nil), events.ErrNotInBusTx)
		added, err := env.Bus.EnqueueNewIn(ctx, in, sendJob(921), unique())
		require.ErrorIs(t, err, events.ErrNotInBusTx)
		assert.False(t, added)
		require.ErrorIs(t, env.Bus.EnqueueNowIn(ctx, in, sendJob(921), unique()), events.ErrNotInBusTx)
		require.ErrorIs(t, env.Bus.EnqueueManyIn(ctx, in, []river.JobArgs{sendJob(921)}), events.ErrNotInBusTx)
		require.ErrorIs(t, env.Bus.EnqueueManyIn(ctx, in, nil), events.ErrNotInBusTx)
		found, err := waitingSend(ctx, env.Bus, in, 921)
		require.ErrorIs(t, err, events.ErrNotInBusTx)
		assert.False(t, found)
		many := []events.Publication{{Event: &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "in-refused@example.com"}}}
		require.ErrorIs(t, env.Bus.PublishManyIn(ctx, in, many), events.ErrNotInBusTx)
		require.ErrorIs(t, env.Bus.RecordAuditIn(ctx, in, auditEntry(events.ActorUser)), events.ErrNotInBusTx)
		require.ErrorIs(t, env.Bus.PurgeWorkspaceJobsIn(ctx, in, fixtures.AcmeID), events.ErrNotInBusTx)
	}
	t.Run("the pool's client", func(t *testing.T) { refused(t, env.DB) })
	t.Run("a scope over the pool", func(t *testing.T) { refused(t, scoped.New(env.DB, fixtures.AcmeID)) })
	t.Run("a plain ent.Tx", func(t *testing.T) {
		tx, err := env.DB.Tx(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { _ = tx.Rollback() })
		refused(t, tx.Client())
		refused(t, scoped.New(tx.Client(), fixtures.AcmeID))
	})
	t.Run("a transaction of another bus", func(t *testing.T) {
		require.NoError(t, other.WithinScopedTx(ctx, scoped.New(env.DB, fixtures.AcmeID), func(ts *scoped.Scoped) error {
			refused(t, ts)
			return nil
		}))
	})
	matchingCreated := createdFor(t, env, "in-refused@example.com")
	assert.Empty(t, matchingCreated)
	matchingBroadcasts := queuedBroadcastsFor(t, env, 921)
	assert.Empty(t, matchingBroadcasts)
}

// RecordAuditIn records in the transaction in is bound to: the entry commits and rolls back
// with it, the ingest actor is still skipped, and a client bound to no transaction of the bus is
// refused.
func TestRecordAuditInRecordsInTheTransactionOfItsClient(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)
	boom := errors.New("mutation failed")

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
		require.NoError(t, env.Bus.RecordAuditIn(ctx, ts, auditEntry(events.ActorUser)))
		return boom
	})
	require.ErrorIs(t, err, boom)
	rolledBack := env.QueuedEnvelopes(t, events.NameAuditEntry)
	assert.Empty(t, rolledBack, "the entry rolls back with the transaction")

	require.ErrorIs(t, env.Bus.RecordAuditIn(ctx, scope, auditEntry(events.ActorUser)), events.ErrNotInBusTx)

	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client) error {
		require.NoError(t, env.Bus.RecordAuditIn(ctx, tx, auditEntry(events.ActorIngest)))
		return env.Bus.RecordAuditIn(ctx, tx, auditEntry(events.ActorUser))
	}))
	entries := testhelper.Queued[*events.AuditEntry](t, env, events.NameAuditEntry)
	assert.Equal(t, []*events.AuditEntry{auditEntry(events.ActorUser)}, entries, "the entry commits with it, and the ingest actor's is skipped")
}

// LockIn takes a lock key inside the bus transaction its scope is bound to, and refuses a scope
// the bus did not open a transaction for.
func TestLockInTakesTheKeyInTheScopesTransaction(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
		return env.Bus.LockIn(ctx, ts, 42)
	})
	require.NoError(t, err)
	assert.ErrorIs(t, env.Bus.LockIn(ctx, scope, 42), events.ErrNotInBusTx)
}

// ReserveAndPublishIn reserves the identity of an Event, runs prepare, and publishes the Event
// only when the identity was free and prepare says so.
func TestReserveAndPublishInPublishesAReservedEventOnce(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)
	// stored is the source ids of the Events the log holds for the action.
	stored := func(action string) []string {
		rows, err := scope.Event().Query().Where(event.Action(action)).All(ctx)
		require.NoError(t, err)
		return lo.Map(rows, func(e *ent.Event, _ int) string { return lo.FromPtr(e.SourceID) })
	}
	sourceOf := func(id string) string { return events.NameCollected + ":" + id }
	collected := func(action, id string) *events.CollectedEvent {
		return &events.CollectedEvent{WorkspaceID: fixtures.AcmeID, SubjectID: "reserve-subject", Action: action, DedupID: id}
	}
	run := func(ev *events.CollectedEvent, publish bool, prepareErr error) (availables []bool, err error) {
		err = env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
			return env.Bus.ReserveAndPublishIn(ctx, ts, ev, func(_ context.Context, available bool) (bool, error) {
				availables = append(availables, available)
				return publish, prepareErr
			})
		})
		return availables, err
	}

	got, err := run(collected("reserve.a", "id-1"), true, nil)
	require.NoError(t, err)
	assert.Equal(t, []bool{true}, got)
	assert.Equal(t, []string{sourceOf("id-1")}, stored("reserve.a"))

	got, err = run(collected("reserve.a", "id-1"), true, nil)
	require.NoError(t, err)
	assert.Equal(t, []bool{false}, got, "the identity is taken")
	assert.Equal(t, []string{sourceOf("id-1")}, stored("reserve.a"), "an Event whose identity is taken is not published")

	_, err = run(collected("reserve.b", "id-2"), false, nil)
	require.NoError(t, err)
	assert.Empty(t, stored("reserve.b"), "prepare declined")

	boom := errors.New("prepare failed")
	_, err = run(collected("reserve.c", "id-3"), true, boom)
	require.ErrorIs(t, err, boom)
	assert.Empty(t, stored("reserve.c"))
}

// Many events published at once are stored, journaled and queued as each would be published alone:
// each has its Event row, its envelope's own id and chain, and its consumers' jobs, in the same
// transaction as the scope.
func TestPublishManyInStoresAndQueuesEachEventAsPublishInDoes(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := scoped.New(env.DB, fixtures.AcmeID)
	emails := []string{"many-a@example.com", "many-b@example.com", "many-c@example.com"}
	publications := lo.Map(emails, func(email string, i int) events.Publication {
		return events.Publication{
			Event:   &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: email},
			Passing: []int64{int64(i + 10)},
		}
	})

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
		return env.Bus.PublishManyIn(ctx, ts, publications)
	})

	require.NoError(t, err)
	created := lo.FilterMap(testhelper.Queued[*contactevents.ContactCreated](t, env, systemevent.ContactCreated), func(ev *contactevents.ContactCreated, _ int) (string, bool) {
		return ev.Email, lo.Contains(emails, ev.Email)
	})
	assert.Equal(t, emails, created, "each event is queued, in the order it was published")
	chains := lo.SliceToMap(env.QueuedMessages(t, systemevent.ContactCreated), func(m testhelper.QueuedMessage) (string, []int64) {
		return fmt.Sprint(m.Data["email"]), m.Envelope.Automations
	})
	assert.Equal(t, map[string][]int64{emails[0]: {10}, emails[1]: {11}, emails[2]: {12}}, lo.PickByKeys(chains, emails), "each event carries its own chain")
	boom := errors.New("producer failed")
	err = env.Bus.WithinScopedTx(ctx, scope, func(ts *scoped.Scoped) error {
		require.NoError(t, env.Bus.PublishManyIn(ctx, ts, []events.Publication{{Event: &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "many-rolled-back@example.com"}}}))
		return boom
	})
	require.ErrorIs(t, err, boom)
	rolledBack := createdFor(t, env, "many-rolled-back@example.com")
	assert.Empty(t, rolledBack, "they roll back with the transaction")
}

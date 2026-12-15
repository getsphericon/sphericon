package events_test

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// Every client a bus transaction hands out is one PublishIn and EnqueueIn take.
var (
	_ events.InTx = (*ent.Client)(nil)
	_ events.InTx = (*ent.Scoped)(nil)
	_ events.InTx = (*ent.WorkspaceLocked)(nil)
)

// publishAndEnqueueIn publishes a ContactCreated for email and queues a send job for recipient in
// the transaction in is bound to.
func publishAndEnqueueIn(ctx context.Context, bus *events.Bus, in events.InTx, email string, recipient int64) error {
	if err := bus.PublishIn(ctx, in, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: email}); err != nil {
		return err
	}
	return bus.EnqueueIn(ctx, in, jobs.SendRecipientArgs{WorkspaceID: fixtures.AcmeID, RecipientID: recipient, BroadcastID: 1}, nil)
}

// queuedBroadcastsFor returns the broadcast IDs in send jobs for this recipient.
func queuedBroadcastsFor(t *testing.T, env *testhelper.TestEnv, recipient int64) []float64 {
	t.Helper()
	var broadcastIDs []float64
	for _, args := range env.JobsOf(t, jobkind.SendRecipient.Kind) {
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
	scope := env.DB.Scoped(fixtures.AcmeID)
	boom := errors.New("producer failed")

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *ent.Scoped, _ events.Publisher) error {
		require.NoError(t, publishAndEnqueueIn(ctx, env.Bus, ts, "in-rolled-back@example.com", 901))
		return boom
	})
	require.ErrorIs(t, err, boom)
	matchingCreated := createdFor(t, env, "in-rolled-back@example.com")
	assert.Empty(t, matchingCreated, "the event rolls back with the transaction")
	matchingBroadcasts := queuedBroadcastsFor(t, env, 901)
	assert.Empty(t, matchingBroadcasts, "and so does the job")

	require.NoError(t, env.Bus.WithinScopedTx(ctx, scope, func(ts *ent.Scoped, _ events.Publisher) error {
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
	scope := env.DB.Scoped(fixtures.AcmeID)

	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
		return publishAndEnqueueIn(ctx, env.Bus, tx, "in-client@example.com", 911)
	}))
	require.NoError(t, env.Bus.WithinHandOverTx(ctx, scope, fixtures.InitechID, func(to, from *ent.Scoped, _ events.Publisher) error {
		if err := publishAndEnqueueIn(ctx, env.Bus, to, "in-to@example.com", 912); err != nil {
			return err
		}
		return publishAndEnqueueIn(ctx, env.Bus, from, "in-from@example.com", 913)
	}))
	require.NoError(t, env.Bus.WithinWorkspaceLockTx(ctx, scope, func(l *ent.WorkspaceLocked, _ events.Publisher) error {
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

// PublishIn publishes through the transaction's own publisher: what the bus runs once an Event is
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

	require.NoError(t, env.Bus.WithinScopedTx(ctx, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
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
		require.ErrorIs(t, env.Bus.EnqueueIn(ctx, in, jobs.SendRecipientArgs{WorkspaceID: fixtures.AcmeID, RecipientID: 921, BroadcastID: 1}, nil), events.ErrNotInBusTx)
	}
	t.Run("the pool's client", func(t *testing.T) { refused(t, env.DB) })
	t.Run("a scope over the pool", func(t *testing.T) { refused(t, env.DB.Scoped(fixtures.AcmeID)) })
	t.Run("a plain ent.Tx", func(t *testing.T) {
		tx, err := env.DB.Tx(ctx)
		require.NoError(t, err)
		t.Cleanup(func() { _ = tx.Rollback() })
		refused(t, tx.Client())
		refused(t, tx.Client().Scoped(fixtures.AcmeID))
	})
	t.Run("a transaction of another bus", func(t *testing.T) {
		require.NoError(t, other.WithinScopedTx(ctx, env.DB.Scoped(fixtures.AcmeID), func(ts *ent.Scoped, _ events.Publisher) error {
			refused(t, ts)
			return nil
		}))
	})
	matchingCreated := createdFor(t, env, "in-refused@example.com")
	assert.Empty(t, matchingCreated)
	matchingBroadcasts := queuedBroadcastsFor(t, env, 921)
	assert.Empty(t, matchingBroadcasts)
}

// RecordAuditIn is RecordAudit in the transaction in is bound to: the entry commits and rolls back
// with it, the ingest actor is still skipped, and a client bound to no transaction of the bus is
// refused.
func TestRecordAuditInRecordsInTheTransactionOfItsClient(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	scope := env.DB.Scoped(fixtures.AcmeID)
	boom := errors.New("mutation failed")

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *ent.Scoped, _ events.Publisher) error {
		require.NoError(t, env.Bus.RecordAuditIn(ctx, ts, auditEntry(events.ActorUser)))
		return boom
	})
	require.ErrorIs(t, err, boom)
	rolledBack := env.QueuedEnvelopes(t, events.NameAuditEntry)
	assert.Empty(t, rolledBack, "the entry rolls back with the transaction")

	require.ErrorIs(t, env.Bus.RecordAuditIn(ctx, scope, auditEntry(events.ActorUser)), events.ErrNotInBusTx)

	require.NoError(t, env.Bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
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
	scope := env.DB.Scoped(fixtures.AcmeID)

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *ent.Scoped, _ events.Publisher) error {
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
	scope := env.DB.Scoped(fixtures.AcmeID)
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
		err = env.Bus.WithinCollectionTx(ctx, scope, func(ts *ent.Scoped) error {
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
	scope := env.DB.Scoped(fixtures.AcmeID)
	emails := []string{"many-a@example.com", "many-b@example.com", "many-c@example.com"}
	publications := lo.Map(emails, func(email string, i int) events.Publication {
		return events.Publication{
			Event:   &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: email},
			Passing: []int64{int64(i + 10)},
		}
	})

	err := env.Bus.WithinScopedTx(ctx, scope, func(ts *ent.Scoped, _ events.Publisher) error {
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
	err = env.Bus.WithinScopedTx(ctx, scope, func(ts *ent.Scoped, _ events.Publisher) error {
		require.NoError(t, env.Bus.PublishManyIn(ctx, ts, []events.Publication{{Event: &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Email: "many-rolled-back@example.com"}}}))
		return boom
	})
	require.ErrorIs(t, err, boom)
	rolledBack := createdFor(t, env, "many-rolled-back@example.com")
	assert.Empty(t, rolledBack, "they roll back with the transaction")
}

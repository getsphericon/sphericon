package events_test

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventjournalentry"
	"github.com/getsphericon/sphericon/internal/app/entclient"
	"github.com/getsphericon/sphericon/internal/domain/identity/workspaces/workspacesunchecked"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/logging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

func TestJournalKeepsUnconsumedFactsAndInstanceFactsWithoutTheirPersonalPayload(t *testing.T) {
	env := testhelper.Setup(t)
	at := time.Date(2026, 11, 8, 1, 0, 0, 0, time.UTC)
	bus := events.New(entclient.Core.New(env.SQLDB), func() time.Time { return at }, registry)
	ctx := logging.WithRequestID(t.Context(), "request-with-private-data@example.com")
	for _, fact := range []events.DomainEvent{
		&identityevents.InvitationCreated{WorkspaceID: fixtures.AcmeID, Email: "invitee@example.com", Token: "secret-invitation-token"},
		&identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, Email: "account@example.com", BrowserHash: "private-browser"},
	} {
		require.NoError(t, bus.Publish(ctx, fact), "no consumer and no queue are needed to retain a publication")
	}
	rows := env.DB.EventJournalEntry.Query().Where(eventjournalentry.NameIn(identityevents.NameInvitationCreated, identityevents.NameUserPasswordResetRequested)).Order(eventjournalentry.ByID()).AllX(t.Context())
	names := make([]string, 0, len(rows))
	for _, row := range rows {
		names = append(names, row.Name)
	}
	require.Equal(t, []string{identityevents.NameInvitationCreated, identityevents.NameUserPasswordResetRequested}, names)
	assert.Equal(t, int64(fixtures.AcmeID), *rows[0].WorkspaceID)
	assert.Nil(t, rows[1].WorkspaceID, "an Instance fact is not assigned to an invented Workspace")
	for _, row := range rows {
		assert.True(t, at.Equal(row.OccurredAt))
		assert.True(t, at.Equal(row.RecordedAt))
		assert.Empty(t, row.Inputs)
		encoded, err := json.Marshal(row)
		require.NoError(t, err)
		for _, secret := range []string{"@example.com", "secret-invitation-token", "private-browser", "request-with-private-data"} {
			assert.NotContains(t, string(encoded), secret)
		}
	}
}

func TestJournalSharesDuplicateAndRollbackSemanticsWithPublication(t *testing.T) {
	env := testhelper.Setup(t)
	fact := &internalObservation{WorkspaceID: fixtures.AcmeID, SourceID: "private-source@example.com"}
	boom := errors.New("mandatory failure")
	fail := true
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(_ events.Envelope, ev events.DomainEvent) bool { _, ok := ev.(*internalObservation); return ok },
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			if fail {
				return boom
			}
			return nil
		},
	})
	require.ErrorIs(t, env.Bus.Publish(t.Context(), fact), boom)
	before := env.DB.EventJournalEntry.Query().Where(eventjournalentry.Name(fact.EventName())).IDsX(t.Context())
	assert.Empty(t, before)
	fail = false
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(t.Context(), fact)
	}))
	require.NoError(t, env.Bus.Publish(t.Context(), fact))
	row := env.DB.EventJournalEntry.Query().Where(eventjournalentry.Name(fact.EventName())).OnlyX(t.Context())
	encoded, err := json.Marshal(row)
	require.NoError(t, err)
	assert.NotContains(t, string(encoded), fact.SourceID)

	other := &internalObservation{WorkspaceID: fixtures.AcmeID, SourceID: "another-source"}
	require.ErrorIs(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		if err := pub.Publish(t.Context(), other); err != nil {
			return err
		}
		return boom
	}), boom)
	after := env.DB.EventJournalEntry.Query().Where(eventjournalentry.Name(fact.EventName())).IDsX(t.Context())
	assert.Equal(t, []int64{row.ID}, after)
}

func TestJournalFailureRollsBackTheProducerAndItsQueuedWork(t *testing.T) {
	env := testhelper.Setup(t)
	boom := errors.New("journal unavailable")
	env.DB.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
			if mutation.Type() == "EventJournalEntry" {
				return nil, boom
			}
			return next.Mutate(ctx, mutation)
		})
	})
	before := env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID)
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client, pub events.Publisher) error {
		// test writes: publication's failure must undo its producer's state change
		if err := testhelper.UnscopedOf(tx).Contact.UpdateOneID(fixtures.ContactAliceID).SetFirstName("Rolled back").Exec(t.Context()); err != nil {
			return err
		}
		publishErr := pub.Publish(t.Context(), &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID})
		assert.ErrorIs(t, publishErr, boom)
		return nil
	})
	require.ErrorIs(t, err, boom, "even an ignored publication failure prevents commit")
	assert.Equal(t, before.FirstName, env.Unscoped.Contact.GetX(t.Context(), fixtures.ContactAliceID).FirstName)
	createdEvents := env.QueuedEvents(t, systemevent.ContactCreated)
	assert.Empty(t, createdEvents)
	assert.Empty(t, env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.AcmeID), eventjournalentry.Name(systemevent.ContactCreated)).IDsX(t.Context()))
}

func TestJournalErasureIsBatchedAndConfinedToItsWorkspace(t *testing.T) {
	env := testhelper.Setup(t)
	for range 3 {
		require.NoError(t, env.Bus.Publish(t.Context(), &identityevents.SecondFactorRequired{WorkspaceID: fixtures.AcmeID}))
	}
	require.NoError(t, env.Bus.Publish(t.Context(), &identityevents.SecondFactorRequired{WorkspaceID: fixtures.InitechID}))
	require.NoError(t, env.Bus.Publish(t.Context(), &identityevents.PasskeyChange{Action: identityevents.NameUserPasskeyAdded}))
	for _, want := range []int{2, 1, 0} {
		n, err := env.Bus.EraseWorkspaceJournalBatch(t.Context(), env.DB.Scoped(fixtures.AcmeID), 2)
		require.NoError(t, err)
		assert.Equal(t, want, n)
	}
	initech := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.InitechID)).OnlyX(t.Context())
	assert.Equal(t, identityevents.NameWorkspaceSecondFactorRequired, initech.Name)
	instance, err := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceIDIsNil(), eventjournalentry.Name(identityevents.NameUserPasskeyAdded)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, instance.WorkspaceID)
}

func TestJournalPublicationAndFinalWorkspacePurgeCannotLeaveLateHistory(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	client, bus := env.DB, env.Bus
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	now := time.Now()
	fact := &internalObservation{WorkspaceID: fixtures.RazedSecondID, SourceID: "accepted-before-tombstone"}
	unblock, published := pauseJournalPublication(ctx, t, client, bus, fact)
	results := env.QueueBehind(t, unblock, testhelper.Writer{
		Name: "final purge", Run: func() error {
			return bus.WithinWorkspacePurgeTx(ctx, func(tx *ent.Client, purger events.WorkspacePurger) error {
				if err := purger.PurgeWorkspaceJobs(ctx, fixtures.RazedSecondID); err != nil {
					return err
				}
				// test writes: the tombstone is the final purge under test: it must leave no late history
				_, err := workspacesunchecked.New(env.Bus, func() time.Time { return now }).TombstoneIn(ctx, tx, fixtures.RazedSecondID)
				return err
			})
		},
	})
	require.NoError(t, results["final purge"])
	publicationErr := testhelper.Receive(t, published, "publisher committed")
	require.NoError(t, publicationErr)
	remaining := client.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.RazedSecondID)).IDsX(ctx)
	assert.Empty(t, remaining)
	publishedFacts := env.QueuedEnvelopes(t, fact.EventName())
	assert.Empty(t, publishedFacts)
	fact.SourceID = "arrived-after-tombstone"
	require.ErrorIs(t, bus.Publish(ctx, fact), events.ErrWorkspaceErased)
}

func TestJournalPublicationDoesNotBlockAnOwnersFeedUpdate(t *testing.T) {
	env := testhelper.Setup(t, testhelper.Committed())
	bus := env.Bus
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	unblock, published := pauseJournalPublication(ctx, t, env.DB, bus, &internalObservation{WorkspaceID: fixtures.AcmeID, SourceID: "held-during-owner-update"})
	updated := make(chan error, 1)
	go func() {
		updated <- bus.WithinTx(ctx, func(tx *ent.Client, _ events.Publisher) error {
			// test writes: the owner's update, concurrent with an open publication, must not block on it
			return tx.User.UpdateOneID(fixtures.OwnerJohnID).SetEmail("owner-changed@example.com").Exec(ctx)
		})
	}()
	updateErr := testhelper.Receive(t, updated, "owner email and feed position change while publication is open")
	require.NoError(t, updateErr)
	unblock()
	publicationErr := testhelper.Receive(t, published, "publisher committed")
	require.NoError(t, publicationErr)
}

func pauseJournalPublication(ctx context.Context, t *testing.T, client *ent.Client, bus *events.Bus, fact events.DomainEvent) (resume func(), done <-chan error) {
	t.Helper()
	entered, release := make(chan struct{}), make(chan struct{})
	var once sync.Once
	unblock := func() { once.Do(func() { close(release) }) }
	t.Cleanup(unblock)
	client.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, mutation ent.Mutation) (ent.Value, error) {
			if mutation.Type() == "EventJournalEntry" && mutation.Op().Is(ent.OpCreate) {
				close(entered)
				select {
				case <-release:
				case <-ctx.Done():
					return nil, ctx.Err()
				}
			}
			return next.Mutate(ctx, mutation)
		})
	})
	published := make(chan error, 1)
	go func() { published <- bus.Publish(ctx, fact) }()
	testhelper.Receive(t, entered, "publisher reached its journal write")
	return unblock, published
}

package events_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/eventjournalentry"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/app/entclient"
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
		&identityevents.LinkRequested{Action: identityevents.NameUserPasswordResetRequested, Email: "account@example.com"},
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
		encoded := row.String()
		for _, secret := range []string{"@example.com", "secret-invitation-token", "request-with-private-data"} {
			assert.NotContains(t, encoded, secret)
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
		Handle: func(context.Context, *scoped.Scoped, events.Envelope, events.DomainEvent) error {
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
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		return env.Bus.PublishIn(t.Context(), tx, fact)
	}))
	require.NoError(t, env.Bus.Publish(t.Context(), fact))
	row := env.DB.EventJournalEntry.Query().Where(eventjournalentry.Name(fact.EventName())).OnlyX(t.Context())
	encoded := row.String()
	assert.NotContains(t, encoded, fact.SourceID)

	other := &internalObservation{WorkspaceID: fixtures.AcmeID, SourceID: "another-source"}
	require.ErrorIs(t, env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		if err := env.Bus.PublishIn(t.Context(), tx, other); err != nil {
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
	err := env.Bus.WithinTx(t.Context(), func(tx *ent.Client) error {
		// test writes: publication's failure must undo its producer's state change
		if err := testhelper.UnscopedOf(tx).Contact.UpdateOneID(fixtures.ContactAliceID).SetFirstName("Rolled back").Exec(t.Context()); err != nil {
			return err
		}
		publishErr := env.Bus.PublishIn(t.Context(), tx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID})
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
		n, err := env.Bus.EraseWorkspaceJournalBatch(t.Context(), scoped.New(env.DB, fixtures.AcmeID), 2)
		require.NoError(t, err)
		assert.Equal(t, want, n)
	}
	initech := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceID(fixtures.InitechID)).OnlyX(t.Context())
	assert.Equal(t, identityevents.NameWorkspaceSecondFactorRequired, initech.Name)
	instance, err := env.DB.EventJournalEntry.Query().Where(eventjournalentry.WorkspaceIDIsNil(), eventjournalentry.Name(identityevents.NameUserPasskeyAdded)).Only(t.Context())
	require.NoError(t, err)
	assert.Nil(t, instance.WorkspaceID)
}

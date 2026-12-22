package events_test

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/infra/events/contactevents"
	"github.com/getsphericon/sphericon/internal/infra/events/identityevents"
	"github.com/getsphericon/sphericon/internal/infra/events/sendingevents"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// dataFor marshals a typed event into the envelope Data, as the publisher does.
func dataFor(t *testing.T, ev events.DomainEvent) []byte {
	t.Helper()
	b, err := json.Marshal(ev)
	require.NoError(t, err)
	return b
}

// The load-bearing requirement: the state row and the event commit together.
func TestBusWithinTxCommitsStateAndEvent(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	var created *ent.Contact
	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		// test writes: transaction commit and rollback through the bus is the subject
		c, err := testhelper.UnscopedOf(tx).Contact.Create().SetSource(contactsource.Manual).
			SetWorkspaceID(fixtures.AcmeID).
			SetEmail("bus-commit@example.com").
			Save(ctx)
		if err != nil {
			return err
		}
		created = c
		return pub.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, ContactID: c.ID, Email: c.Email.String()})
	})
	require.NoError(t, err)

	// State row committed (visible through the shared txdb connection)...
	got, err := env.Unscoped.Contact.Query().Where(contact.Email("bus-commit@example.com")).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, created.ID, got.ID)
	// ...and exactly one event was published in the same transaction.
	published := testhelper.Queued[*contactevents.ContactCreated](t, env, systemevent.ContactCreated)
	assert.Equal(t, []*contactevents.ContactCreated{{WorkspaceID: fixtures.AcmeID, ContactID: created.ID, Email: "bus-commit@example.com"}}, published)
}

// If the unit of work fails, neither the state nor the event is published.
func TestBusWithinTxRollsBackBoth(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	before := env.QueuedEnvelopes(t)

	boom := errors.New("boom")
	err := env.Bus.WithinTx(ctx, func(tx *ent.Client, pub events.Publisher) error {
		// test writes: transaction commit and rollback through the bus is the subject
		if _, err := testhelper.UnscopedOf(tx).Contact.Create().SetSource(contactsource.Manual).
			SetWorkspaceID(fixtures.AcmeID).
			SetEmail("bus-rollback@example.com").
			Save(ctx); err != nil {
			return err
		}
		if err := pub.Publish(ctx, &contactevents.ContactCreated{WorkspaceID: fixtures.AcmeID, Email: "bus-rollback@example.com"}); err != nil {
			return err
		}
		return boom
	})
	require.ErrorIs(t, err, boom)

	exists, err := env.Unscoped.Contact.Query().Where(contact.Email("bus-rollback@example.com")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, exists, "contact must not be committed when the unit of work fails")
	after := env.QueuedEnvelopes(t)
	assert.Equal(t, before, after, "no event published on rollback")
	stored, err := env.Unscoped.Event.Query().Where(event.Email("bus-rollback@example.com")).Exist(ctx)
	require.NoError(t, err)
	assert.False(t, stored, "no Event stored on rollback")
}

// publishAlone publishes ev in a bus transaction of its own.
func publishAlone(t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) {
	t.Helper()
	require.NoError(t, env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(t.Context(), ev)
	}))
}

// Publishing an Event writes its row in the producer's transaction: every column, the resolved
// contact_id, visitor_id, phone, a non-now OccurredAt and the opaque Properties included. A
// CollectedEvent exercises them all.
func TestPublishStoresTheEvent(t *testing.T) {
	env := testhelper.Setup(t)
	occurred := time.Date(2026, 6, 28, 10, 0, 0, 0, time.UTC)

	publishAlone(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID,
		ContactID:   fixtures.ContactAliceID,
		VisitorID:   "visitor-abc",
		SubjectID:   "visitor:abc",
		Action:      "page_view",
		Email:       "persist@example.com",
		Phone:       "+15550100",
		Properties:  map[string]any{"path": "/pricing"},
		OccurredAt:  occurred,
		DedupID:     "store-projection",
	})

	row, err := env.Unscoped.Event.Query().Where(event.SourceID(events.NameCollected + ":store-projection")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, "page_view", row.Action)
	assert.Equal(t, "visitor:abc", row.SubjectID)
	require.NotNil(t, row.Email)
	assert.Equal(t, "persist@example.com", row.Email.String())
	require.NotNil(t, row.Phone)
	assert.Equal(t, "+15550100", *row.Phone)
	require.NotNil(t, row.ContactID)
	assert.EqualValues(t, fixtures.ContactAliceID, *row.ContactID)
	require.NotNil(t, row.VisitorID)
	assert.Equal(t, "visitor-abc", *row.VisitorID)
	require.NotNil(t, row.OccurredAt)
	assert.Equal(t, occurred, row.OccurredAt.UTC())
	assert.Equal(t, "/pricing", row.Properties["path"])
}

// A producer may only link its Event to a Contact it holds in the publishing transaction.
func TestPublishRefusesAnEventLinkedToAForeignContact(t *testing.T) {
	env := testhelper.Setup(t)
	err := env.Bus.WithinTx(t.Context(), func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(t.Context(), &events.CollectedEvent{
			WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactGlobexID, Action: "page_view",
		})
	})
	require.True(t, ent.IsConstraintError(err), "the Event's Contact foreign key must hold: %v", err)
}

// Deleting a Contact unlinks its Events and keeps them.
func TestDeletingAContactKeepsItsEvents(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()

	ev, err := env.Unscoped.Event.Query().Where(event.ContactID(fixtures.ContactAliceID)).First(ctx)
	require.NoError(t, err, "the fixtures hold Events of Alice")

	env.Feed(t, func(tx *ent.Client) error {
		// test writes: the Contact delete is the operation under test, which unlinks its Events and keeps them
		return testhelper.UnscopedOf(tx).Contact.DeleteOneID(fixtures.ContactAliceID).Exec(ctx)
	})

	kept, err := env.Unscoped.Event.Get(ctx, ev.ID)
	require.NoError(t, err)
	assert.Nil(t, kept.ContactID)
}

// An event whose source id is already stored (a provider's redelivery) is a repeat: it is not an
// error, and it is neither stored nor published again.
func TestARepeatedEventIsStoredAndPublishedOnce(t *testing.T) {
	env := testhelper.Setup(t)
	bounce := &sendingevents.MessageDelivery{
		Action: systemevent.EmailBounced, WorkspaceID: fixtures.AcmeID, Email: "repeat@example.com",
		BounceKind: systemevent.BounceKindHard, DedupID: "sns-1/repeat@example.com",
	}

	publishAlone(t, env, bounce)
	publishAlone(t, env, bounce)

	stored, err := env.Unscoped.Event.Query().Where(event.WorkspaceID(fixtures.AcmeID), event.SourceID(systemevent.EmailBounced+":sns-1/repeat@example.com")).Only(t.Context())
	require.NoError(t, err)
	assert.Equal(t, bounce.Action, stored.Action)
	published := testhelper.Queued[*sendingevents.MessageDelivery](t, env, systemevent.EmailBounced)
	assert.Equal(t, []*sendingevents.MessageDelivery{bounce}, published)
	recorded := testhelper.Queued[*contactevents.EmailSuppressionRecorded](t, env, contactevents.NameEmailSuppressionRecorded)
	addresses := lo.Map(recorded, func(e *contactevents.EmailSuppressionRecorded, _ int) string { return e.Email })
	assert.Equal(t, []string{bounce.Email}, addresses)
}

// An event of the Instance (a password reset asked for) belongs to no Workspace: its envelope names
// none, it has no Event row, and no Webhook endpoint receives it, but a consumer that wants it gets
// its job.
func TestAnEventOfTheInstanceNamesNoWorkspaceAndHasNoEventRow(t *testing.T) {
	env := testhelper.Setup(t)
	before := logIDs(env.StoredEvents(t))

	require.NoError(t, env.Bus.Publish(t.Context(), &identityevents.LinkRequested{
		Action: identityevents.NameUserPasswordResetRequested, UserID: fixtures.OwnerJohnID, Email: fixtures.OwnerJohnEmail, Deliver: true,
	}))

	published := env.QueuedEnvelopes(t, identityevents.NameUserPasswordResetRequested)
	workspaces := lo.Map(published, func(envelope events.Envelope, _ int) int64 { return envelope.WorkspaceID })
	require.Equal(t, []int64{0}, workspaces)
	stored := logIDs(env.StoredEvents(t))
	assert.Equal(t, before, stored)
	webhooks := env.EventJobs(t, jobs.WebhookEventArgs{}.Kind())
	assert.Empty(t, webhooks)
	notices := env.EventJobs(t, jobs.NoticeEventArgs{}.Kind())
	assert.Equal(t, published, notices)
}

func logIDs(rows []*ent.Event) []int64 {
	return lo.Map(rows, func(row *ent.Event, _ int) int64 { return row.ID })
}

// deliveryBody publishes ev through the real bus and works the webhooks job it inserted, so the
// body is exactly what dispatch hands to a queued delivery.
func deliveryBody(t *testing.T, env *testhelper.TestEnv, ev events.DomainEvent) []byte {
	t.Helper()
	ctx := t.Context()
	require.NoError(t, env.Bus.WithinTx(ctx, func(_ *ent.Client, pub events.Publisher) error {
		return pub.Publish(ctx, ev)
	}))
	envelopes := env.QueuedEnvelopes(t, ev.EventName())
	var matches []events.Envelope
	for i := range envelopes {
		queued, err := registry.Decode(envelopes[i])
		require.NoError(t, err)
		if reflect.DeepEqual(queued, ev) {
			matches = append(matches, envelopes[i])
		}
	}
	names := lo.Map(matches, func(e events.Envelope, _ int) string { return e.Name })
	require.Equal(t, []string{ev.EventName()}, names)
	envelope := matches[0]
	env.PerformEventJobOf(t, jobs.WebhookEventArgs{}, envelope)
	deliveries := lo.Filter(env.QueuedDeliveries(t), func(d testhelper.QueuedDelivery, _ int) bool { return d.DeliveryID == envelope.SourceID() })
	endpoints := lo.Map(deliveries, func(d testhelper.QueuedDelivery, _ int) int64 { return d.WorkspaceID })
	require.Equal(t, []int64{envelope.WorkspaceID}, endpoints)
	return deliveries[0].Body
}

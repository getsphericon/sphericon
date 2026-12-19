package outboundmessages_test

import (
	"context"
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/event"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A Skipped send records why in its Skipped reason and a Failed one what it failed with in its
// failure, each on its own message only (ADR 0178).
func TestASkippedSendRecordsItsReasonAndAFailedOneItsFailure(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	s := env.DB.Scoped(fixtures.AcmeID)

	_, err := m.Send(ctx, s, transactional("tx:skip", suppressd))
	require.NoError(t, err)
	broken := transactional("tx:broken", "a@example.com")
	broken.Content = outboundmessages.EmailContent{Subject: "{% if %}broken", Body: htmlBody}
	_, err = m.Send(ctx, s, broken)
	require.NoError(t, err)

	skipped := byKey(t, env, "tx:skip")
	assert.Equal(t, deliverystate.Skipped, skipped.DeliveryState)
	assert.Equal(t, skipreason.Suppressed, lo.FromPtr(skipped.SkippedReason))
	assert.Nil(t, skipped.Failure)
	failed := byKey(t, env, "tx:broken")
	assert.Equal(t, deliverystate.Failed, failed.DeliveryState)
	assert.NotEmpty(t, lo.FromPtr(failed.Failure))
	assert.Nil(t, failed.SkippedReason)
	env.QueuedOne(t, systemevent.MessageSkipped, map[string]any{"outboundMessageId": skipped.ID, "channel": "email", "surface": "transactional", "reason": "suppressed"})
	env.QueuedOne(t, systemevent.MessageFailed, map[string]any{"outboundMessageId": failed.ID, "channel": "email", "surface": "transactional", "reason": "invalid_content"})
}

func TestARejectedOutcomePublicationRollsBackTheSkippedSend(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	m := newModule(env)
	scope := env.DB.Scoped(fixtures.AcmeID)
	req := transactional("tx:skip-rollback", suppressd)
	rejection := errors.New("test rejection of outcome")
	reject := true
	env.Bus.UseSubscribers(events.Subscriber{
		Wants: func(env events.Envelope, _ events.DomainEvent) bool { return env.Name == systemevent.MessageSkipped },
		Handle: func(context.Context, *ent.Scoped, events.Publisher, events.Envelope, events.DomainEvent) error {
			if reject {
				return rejection
			}
			return nil
		},
	})

	_, err := m.Send(ctx, scope, req)
	require.ErrorIs(t, err, rejection)
	assert.False(t, scope.OutboundMessage().Query().Where(outboundmessage.IdempotencyKey(req.Key)).ExistX(ctx))
	queuedAfterRollback := env.QueuedEnvelopes(t, systemevent.MessageSkipped)
	assert.Empty(t, queuedAfterRollback)

	reject = false
	final, err := m.Send(ctx, scope, req)
	require.NoError(t, err)
	assert.Equal(t, outboundmessages.Skipped, final.Outcome)
	queued := env.QueuedOne(t, systemevent.MessageSkipped, map[string]any{"outboundMessageId": final.MessageID})
	row, err := scope.Event().Query().Where(event.SourceID(queued.Envelope.SourceID())).Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, "email", row.Properties["channel"])
	assert.Equal(t, "suppressed", row.Properties["reason"])
}

// The Outbound message's Skipped reason column takes exactly the closed list of Skipped reasons.
func TestTheSkippedReasonColumnIsEverySkippedReason(t *testing.T) {
	for _, reason := range skipreason.Reason("").Values() {
		assert.NoError(t, outboundmessage.SkippedReasonValidator(skipreason.Reason(reason)), reason)
	}
}

func TestASkippedReasonOutsideTheListIsRefused(t *testing.T) {
	env := testhelper.Setup(t)

	// test writes: the write is the operation under test: the column's validator refuses a reason outside the list.
	err := env.Unscoped.OutboundMessage.UpdateOneID(fixtures.OutboundMessageStaleClaimID).
		SetDeliveryState(deliverystate.Skipped).SetSkippedReason("contact unsubscribed").Exec(t.Context())

	require.Error(t, err)
	assert.True(t, ent.IsValidationError(err), "got %v", err)
}

package broadcasts_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/messaging"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The figures of several Broadcasts come from their rows in one read; a Broadcast with no
// recipients has zero figures rather than no entry.
func TestStatsOfReadsEachBroadcastsRows(t *testing.T) {
	d := newDelivery(t, time.Now)

	got, err := d.broadcasts().StatsOf(d.t.Context(), d.s, fixtures.BroadcastSentID, fixtures.BroadcastDraftID, fixtures.BroadcastFailedID, fixtures.BroadcastCancelledID)
	require.NoError(t, err)

	// Fixtures: 11 recipients, all sent, 5 opened and 2 clicked; the delivery result is stamped
	// on three messages (3 delivered, 1 bounced, 1 complained).
	assert.Equal(t, broadcasts.Stats{Recipients: 11, Sent: 11, Opened: 5, Clicked: 2, Delivered: 3, Bounced: 1, Complained: 1}, counts(got[fixtures.BroadcastSentID]))
	assert.Equal(t, broadcasts.Stats{Recipients: 5, Failed: 3, Skipped: 2, SkippedBy: map[skipreason.Reason]int{skipreason.Suppressed: 1, skipreason.UnsubscribedSource: 1}}, counts(got[fixtures.BroadcastFailedID]))
	// The cancelled one left both its recipients unsent.
	assert.Equal(t, broadcasts.Stats{Recipients: 2, Cancelled: 2}, counts(got[fixtures.BroadcastCancelledID]))
	assert.Zero(t, counts(got[fixtures.BroadcastDraftID]))
}

func TestStatsOfNoBroadcastsIsEmpty(t *testing.T) {
	d := newDelivery(t, time.Now)

	got, err := d.broadcasts().StatsOf(d.t.Context(), d.s)

	require.NoError(t, err)
	assert.Empty(t, got)
}

// The figures are live: while the Broadcast is sending, what has gone out is already counted
// and the rest is pending, not zero until it finishes.
func TestFiguresAreLiveWhileSending(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchABID)
	first := d.recipient(fixtures.ContactDispatchAliceID)
	d.recipient(fixtures.ContactDispatchBobID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, first))

	assert.Equal(t, broadcasts.Stats{Recipients: 2, Sent: 1, Pending: 1}, d.stats())
	assert.Equal(t, 1, d.stats().Processed())
	assert.Equal(t, sendstate.Sending, d.broadcastRow().SendState)
}

// A recipient is pending until its message leaves pending: no message, or one still claimed.
func TestPendingMatchesRecipientsWhoseSendHasNotEnded(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchABCID)
	unsent := d.recipient(fixtures.ContactDispatchAliceID)
	claimed := d.recipient(fixtures.ContactDispatchBobID) // Bob's message in this Broadcast is pending, claimed
	sent := d.recipient(fixtures.ContactDispatchCarolID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, sent))

	ids, err := d.s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(d.broadcastID), broadcasts.Pending()).
		IDs(d.t.Context())

	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{unsent, claimed}, ids)
}

func TestBroadcastSettlesOnlyWhenNoSendIsPending(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	d := newDispatchDelivery(t, clock.Now, fixtures.BroadcastDispatchABID)
	first := d.recipient(fixtures.ContactDispatchAliceID)
	second := d.recipient(fixtures.ContactDispatchBobID)
	d.atBobsClaim(clock)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, first))
	assert.Equal(t, sendstate.Sending, d.broadcastRow().SendState, "a claimed send is still pending")

	clock.Advance(time.Hour) // the claimed send's lease runs out, and its send ends (Bob opted out: skipped)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, second))
	require.NoError(t, d.broadcasts().Finalize(d.t.Context(), d.s, d.broadcastID))
	assert.Equal(t, sendstate.Sent, d.broadcastRow().SendState)
	assert.NotNil(t, d.broadcastRow().SentAt)
}

// Opens, clicks and unsubscribes each count once: a repeat of one changes no figure. The call that
// records an unsubscribe reports it, so the event is published once. Bob's message in BobSent is sent
// and tracked.
func TestEngagementIsRecordedOnce(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchBobSentID)
	id := d.recipient(fixtures.ContactDispatchBobID)
	messageID := d.messageOf(id).ID

	// An open and a click are stamps of the recipient's Outbound message (ADR 0053), read by the
	// Broadcast's figures from there.
	for _, action := range []string{systemevent.EmailOpened, systemevent.EmailOpened, systemevent.MessageClicked, systemevent.MessageClicked} {
		// test writes: the stamps are the operations under test: the Broadcast's figures count each once
		err := outboundmessages.NewMessages().RecordObservation(d.t.Context(), d.s, outboundmessages.Observation{MessageID: messageID, Action: action, ObservedAt: time.Now()})
		require.NoError(t, err, action)
	}
	first, err := d.broadcasts().RecordUnsubscribe(d.t.Context(), d.s, messageID, time.Now())
	require.NoError(t, err)
	again, err := d.broadcasts().RecordUnsubscribe(d.t.Context(), d.s, messageID, time.Now())
	require.NoError(t, err)
	assert.True(t, first, "an unsubscribe is recorded by the first call")
	assert.False(t, again, "an unsubscribe is not recorded twice")

	// BobSent's other two recipients are pending.
	assert.Equal(t, broadcasts.Stats{Recipients: 3, Sent: 1, Pending: 2, Opened: 1, Clicked: 1, Unsubscribed: 1}, d.stats())
}

func TestEngagementOfAnUnknownMessageIsNothing(t *testing.T) {
	d := newDelivery(t, time.Now)

	// test writes: the stamp of an unknown message is the operation under test: it records nothing
	err := outboundmessages.NewMessages().RecordObservation(d.t.Context(), d.s, outboundmessages.Observation{MessageID: 424242, Action: systemevent.EmailOpened, ObservedAt: time.Now()})
	require.NoError(t, err)

	recorded, err := d.broadcasts().RecordUnsubscribe(d.t.Context(), d.s, 424242, time.Now())
	require.NoError(t, err)
	assert.False(t, recorded, "a Contact that is not a recipient of the Broadcast matches nothing")
}

// A recipient whose message the provider never answered for is Unconfirmed (ADR 0245): its send has
// ended, it is counted apart from Sent and Failed, and it is not pending, so the Broadcast does not
// wait for it and nothing sends it again.
func TestAnUnconfirmedMessageIsItsOwnFigureAndEndsTheRecipientsSend(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchABID)
	d.box.err = fmt.Errorf("%w: i/o timeout", messaging.ErrAmbiguous)
	id := d.recipient(fixtures.ContactDispatchAliceID)
	d.recipient(fixtures.ContactDispatchBobID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))

	assert.Equal(t, broadcasts.Stats{Recipients: 2, Unconfirmed: 1, Pending: 1}, d.stats())
	assert.False(t, d.pending(id))
	assert.Equal(t, deliverystate.Unconfirmed, d.messageOf(id).DeliveryState)
}

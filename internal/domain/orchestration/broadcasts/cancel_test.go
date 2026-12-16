package broadcasts_test

import (
	"context"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/knownhosts"
	"github.com/getsphericon/sphericon/internal/domain/sending/linkclick"
	"github.com/getsphericon/sphericon/internal/domain/sending/providerlimit"
	"github.com/getsphericon/sphericon/internal/domain/sending/reputation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/skipreason"
)

// module is the Broadcasts module over the delivery's Outbound send.
func (d *delivery) module() *broadcasts.Module {
	return broadcasts.New(d.env.Bus, d.out, linkclick.New(), testhelper.Module[*providerlimit.Module](d.env), testhelper.Module[*knownhosts.Module](d.env), testhelper.Module[*orders.Revenues](d.env), testhelper.Module[*reputation.Module](d.env))
}

// cancel cancels the Broadcast through the module.
func (d *delivery) cancel(id int64) (broadcasts.Cancelled, error) {
	// test writes: Cancel is the operation under test: every caller asserts the answer and the state it leaves
	return d.module().Cancel(d.t.Context(), d.s, id)
}

// messages are the ids of the Outbound messages of a recipient's send.
func (d *delivery) messages(recipientID int64) []int64 {
	ids, err := d.env.Unscoped.OutboundMessage.Query().
		Where(outboundmessage.BroadcastRecipientID(recipientID)).IDs(d.t.Context())
	require.NoError(d.t, err)
	return ids
}

// A sending Broadcast with one Recipient sent: Cancel ends it, and the send jobs already queued for
// the others send nothing and write nothing, on any attempt. The report counts them cancelled, with
// nothing pending.
func TestCancelStopsTheRecipientsNotSentYet(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchACID)
	alice := d.recipient(fixtures.ContactDispatchAliceID)
	carol := d.recipient(fixtures.ContactDispatchCarolID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, alice))

	cancelled, err := d.cancel(d.broadcastID)
	require.NoError(t, err)

	assert.Equal(t, broadcast.SendStateCancelled, cancelled.Broadcast.SendState)
	assert.Equal(t, 1, cancelled.Unsent)
	first := d.deliver(carol, firstAttempt)
	last := d.deliver(carol, lastAttempt)
	assert.Equal(t, jobrun.Outcome{}, first, "a queued job of a cancelled Broadcast is done")
	assert.Equal(t, jobrun.Outcome{}, last, "its last attempt gives nothing up")
	sentTo := d.box.recipients()
	assert.Equal(t, []string{fixtures.ContactDispatchAliceEmail}, sentTo, "only the message sent before Cancel went out")
	sent := d.messages(carol)
	assert.Empty(t, sent)
	assert.Equal(t, broadcast.SendStateCancelled, d.status(d.broadcastID))
	assert.Equal(t, broadcasts.Stats{Recipients: 2, Sent: 1, Cancelled: 1}, d.stats())
}

// A plan job that runs after Cancel is stale: it plans nothing.
func TestAPlanOfACancelledBroadcastIsDone(t *testing.T) {
	d := newDelivery(t, time.Now)
	_, err := d.cancel(fixtures.BroadcastSendingID)
	require.NoError(t, err)

	out, sched := d.runQueued(fixtures.BroadcastSendingID, nil)

	assert.Equal(t, jobrun.Outcome{}, out)
	assert.Empty(t, sched.sends)
	planned := d.recipientIDs(fixtures.BroadcastSendingID)
	assert.Empty(t, planned)
	assert.Equal(t, broadcast.SendStateCancelled, d.status(fixtures.BroadcastSendingID))
}

// A claim racing the move loses: Cancel lands after the send job read the Broadcast as sending and
// right after its claim was written, and the message still does not go out.
func TestAClaimRacingCancelLoses(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	alice := d.recipient(fixtures.ContactDispatchAliceID)
	cancelled := make(chan broadcasts.Cancelled, 1)
	cancelOnceTheClaimCommits(d, cancelled)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, alice))

	answer := testhelper.Receive(t, cancelled, "Cancel landed after the claim")
	assert.Equal(t, broadcast.SendStateCancelled, answer.Broadcast.SendState)
	assert.Empty(t, d.box.sent, "the claim lost: the Recipient was left unsent")
	sent := d.messages(alice)
	assert.Empty(t, sent)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Cancelled: 1}, d.stats())
}

// A Skipped that races Cancel loses too: a Recipient Send-eligibility forbids (Dan opted out of
// Broadcasts) or with no address to send to is Skipped before any claim, and a Cancel that lands right after its row is written
// withdraws it.
func TestASkippedRacingCancelLoses(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchDID)
	dan := d.recipient(fixtures.ContactDispatchDanID)
	cancelled := make(chan broadcasts.Cancelled, 1)
	d.env.Unscoped.OutboundMessage.Use(cancelAfterTheClaim(d, cancelled))

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, dan))

	answer := testhelper.Receive(t, cancelled, "Cancel landed after the Skipped row")
	assert.Equal(t, broadcast.SendStateCancelled, answer.Broadcast.SendState)
	sent := d.messages(dan)
	assert.Empty(t, sent)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Cancelled: 1}, d.stats())
}

// A plan that Cancel overtakes while it writes the Recipients schedules none of them: they read as
// cancelled.
func TestAPlanRacingCancelSchedulesNothing(t *testing.T) {
	d := newDelivery(t, time.Now)
	cancelled := make(chan broadcasts.Cancelled, 1)
	d.env.Unscoped.BroadcastRecipient.Use(cancelAfterTheClaim(d, cancelled))

	out, sched := d.runQueued(fixtures.BroadcastSendingID, nil)

	testhelper.Receive(t, cancelled, "Cancel landed after the first Recipients were written")
	assert.Equal(t, jobrun.Outcome{}, out, "the plan job is stale")
	assert.Empty(t, sched.sends)
	rows := d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastSendingID)).Order(ent.Asc(broadcastrecipient.FieldContactID)).
		AllX(d.t.Context())
	planned := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID })
	assert.Subset(t, planned, []int64{fixtures.ContactAliceID, fixtures.ContactCarolID, fixtures.ContactLiamID},
		"the plan wrote the audience's recipients before Cancel landed")
	recipientIDs := lo.Map(rows, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	messages := d.env.Unscoped.OutboundMessage.Query().Where(outboundmessage.BroadcastRecipientIDIn(recipientIDs...)).IDsX(d.t.Context())
	assert.Empty(t, messages, "a cancelled recipient has no message")
	stats := d.stats()
	// The fixtures give Acme's sending Broadcast an audience of 31 eligible Contacts.
	assert.Equal(t, broadcasts.Stats{Recipients: 31, Cancelled: 31}, stats)
}

// cancelAfterTheClaim cancels the sending Broadcast once, right after the first row the hooked
// client creates (an Outbound message, a Recipient), and hands over what Cancel answered.
func cancelAfterTheClaim(d *delivery, cancelled chan<- broadcasts.Cancelled) ent.Hook {
	done := false
	return func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			if err != nil || done || !m.Op().Is(ent.OpCreate) {
				return v, err
			}
			done = true
			// test writes: Cancel is the writer raced against the claim: the test asserts the answer it gets
			answer, cerr := d.module().Cancel(ctx, d.s, d.broadcastID)
			if cerr != nil {
				return v, cerr
			}
			cancelled <- answer
			return v, nil
		})
	}
}

// cancelOnceTheClaimCommits cancels the sending Broadcast once, right after the transaction that
// writes the claim (under its Destination locks) commits, from that transaction's commit hook. It
// hands over what Cancel answered.
func cancelOnceTheClaimCommits(d *delivery, cancelled chan<- broadcasts.Cancelled) {
	done := false
	d.env.DB.Use(func(next ent.Mutator) ent.Mutator {
		return ent.MutateFunc(func(ctx context.Context, m ent.Mutation) (ent.Value, error) {
			v, err := next.Mutate(ctx, m)
			claim, ok := m.(*ent.OutboundMessageMutation)
			if err != nil || done || !ok || !m.Op().Is(ent.OpCreate) {
				return v, err
			}
			// A claim written outside a transaction is not the one this waits for.
			tx, terr := claim.Tx()
			if terr == nil {
				done = true
				onCommitCancel(d, tx, cancelled)
			}
			return v, err
		})
	})
}

// onCommitCancel cancels the sending Broadcast right after tx commits and hands over the answer.
func onCommitCancel(d *delivery, tx *ent.Tx, cancelled chan<- broadcasts.Cancelled) {
	tx.OnCommit(func(commit ent.Committer) ent.Committer {
		return ent.CommitFunc(func(ctx context.Context, tx *ent.Tx) error {
			if err := commit.Commit(ctx, tx); err != nil {
				return err
			}
			// test writes: Cancel is the writer raced against the commit: the test asserts the answer it gets
			answer, err := d.module().Cancel(ctx, d.s, d.broadcastID)
			if err != nil {
				return err
			}
			cancelled <- answer
			return nil
		})
	})
}

// A message claimed before Cancel goes on: a provider cannot be called back, and the claim is the
// point of no return. Cancel does not count it among the unsent, and its send ends it as any other
// (Bob opted out of Broadcasts, so it ends skipped, not withdrawn).
func TestAMessageClaimedBeforeCancelGoesOn(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchBID)
	bob := d.recipient(fixtures.ContactDispatchBobID) // Bob's message holds a claim a day old: its lease has run out

	cancelled, err := d.cancel(d.broadcastID)
	require.NoError(t, err)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, bob))

	assert.Zero(t, cancelled.Unsent)
	assert.Equal(t, outboundmessage.DeliveryStateSkipped, d.messageOf(bob).DeliveryState)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Skipped: 1, SkippedBy: map[skipreason.Reason]int{skipreason.UnsubscribedSource: 1}}, d.stats())
}

// A claim written after Cancel whose withdrawal never finished (its attempt died between the claim
// and the question) is not taken over once its lease runs out: it is withdrawn, and the Recipient
// reads as cancelled.
func TestAClaimLeftBehindAfterCancelIsWithdrawn(t *testing.T) {
	clock := testhelper.NewClock(time.Now())
	d := newDispatchDelivery(t, clock.Now, fixtures.BroadcastDispatchBID)
	bob := d.recipient(fixtures.ContactDispatchBobID)
	clock.Set(d.env.FixturesNow().Add(-2 * dispatchClaimedAgo)) // Cancel comes a day before Bob's fixture claim was taken
	_, err := d.cancel(d.broadcastID)
	require.NoError(t, err)
	clock.Set(d.env.FixturesNow()) // the claim is after Cancel, and its lease has run out

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, bob))

	assert.Empty(t, d.box.sent)
	sent := d.messages(bob)
	assert.Empty(t, sent)
	assert.Equal(t, broadcasts.Stats{Recipients: 1, Cancelled: 1}, d.stats())
}

// A held Broadcast is sending: Cancel ends it like any other, and drops the hold reason, which no
// later job writes back.
func TestAHeldBroadcastIsCancelled(t *testing.T) {
	d := newFrozenDelivery(t)
	alice := int64(fixtures.BroadcastRecipientFrozenPendingID)
	held := d.deliver(alice, firstAttempt)
	require.NotZero(t, held.Wait, "the suspension holds the send")

	cancelled, err := d.cancel(fixtures.BroadcastFrozenSendingID)
	require.NoError(t, err)
	after := d.deliver(alice, firstAttempt)

	assert.Equal(t, broadcast.SendStateCancelled, cancelled.Broadcast.SendState)
	assert.Equal(t, 1, cancelled.Unsent)
	assert.Equal(t, jobrun.Outcome{}, after, "the job of a cancelled Broadcast is done, held or not")
	assert.Nil(t, d.broadcastRow().HoldReason)
}

// Only a sending Broadcast is cancelled: a draft, a scheduled, a sent, a failed and a cancelled one
// are refused, and keep their status.
func TestCancelIsRefusedOutsideSending(t *testing.T) {
	d := newDelivery(t, time.Now)
	_, err := d.cancel(fixtures.BroadcastSendingID)
	require.NoError(t, err)
	refused := map[int64]broadcast.SendState{
		fixtures.BroadcastDraftID:     broadcast.SendStateDraft,
		fixtures.BroadcastScheduledID: broadcast.SendStateScheduled,
		fixtures.BroadcastSentID:      broadcast.SendStateSent,
		fixtures.BroadcastFailedID:    broadcast.SendStateFailed,
		fixtures.BroadcastSendingID:   broadcast.SendStateCancelled,
	}

	for id, status := range refused {
		_, err := d.cancel(id)

		require.ErrorIs(t, err, broadcasts.ErrNotSending, "broadcast %d", id)
		assert.Equal(t, status, d.status(id), "broadcast %d", id)
	}
}

// A cancelled Broadcast is finished: it can be archived, as a sent or failed one can.
func TestACancelledBroadcastIsArchived(t *testing.T) {
	d := newDelivery(t, time.Now)
	_, err := d.cancel(fixtures.BroadcastSendingID)
	require.NoError(t, err)

	archived, err := d.module().Archive(d.t.Context(), d.s, fixtures.BroadcastSendingID)
	require.NoError(t, err)

	assert.NotNil(t, archived.ArchivedAt)
}

// The Recipients left unsent are counted, never written: a cancelled Broadcast has no row for them.
func TestCancelWritesNoRowForTheUnsent(t *testing.T) {
	d := newDispatchDelivery(t, time.Now, fixtures.BroadcastDispatchAID)
	alice := d.recipient(fixtures.ContactDispatchAliceID)

	_, err := d.cancel(d.broadcastID)
	require.NoError(t, err)

	rows, err := d.env.Unscoped.BroadcastRecipient.Query().
		Where(broadcastrecipient.BroadcastID(d.broadcastID)).IDs(d.t.Context())
	require.NoError(t, err)
	assert.Equal(t, []int64{alice}, rows)
	sent := d.messages(alice)
	assert.Empty(t, sent)
}

package broadcasts_test

import (
	"reflect"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/skipreason"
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

// everyCount is Stats with every count set, each to a value of its own, Skipped for every reason
// of the closed list included: a count or a reason added is set here too, without an edit.
func everyCount() broadcasts.Stats {
	var st broadcasts.Stats
	v := reflect.ValueOf(&st).Elem()
	for i := range v.NumField() {
		if f := v.Field(i); f.Kind() == reflect.Int {
			f.SetInt(int64(i + 1))
		}
	}
	st.SkippedBy = lo.SliceToMap(skipreason.All(), func(r skipreason.Reason) (skipreason.Reason, int) {
		return r, 100 + lo.IndexOf(skipreason.All(), r)
	})
	return st
}

// A frozen Broadcast reports every count its figures row was written with: a count Frozen, Skips or the
// read back leaves out comes back as zero.
func TestAFrozenFiguresRowKeepsEveryCount(t *testing.T) {
	d := newDelivery(t, time.Now)
	want := everyCount()
	lastTrackedSentAt := time.Date(2026, 3, 10, 9, 30, 0, 0, time.UTC)
	want.LastTrackedSentAt = &lastTrackedSentAt
	// test writes: the frozen row is the subject: every count of Stats goes into it and comes back.
	figure, err := want.Frozen(d.s.BroadcastFigure().Create().SetBroadcastID(fixtures.BroadcastDraftID)).Save(d.t.Context())
	require.NoError(t, err)
	require.NoError(t, want.Skips(d.s, figure.ID).Exec(d.t.Context()))

	got, err := d.broadcasts().StatsOf(d.t.Context(), d.s, fixtures.BroadcastDraftID)
	require.NoError(t, err)

	frozen := got[fixtures.BroadcastDraftID]
	assert.Equal(t, counts(want), counts(frozen))
	require.NotNil(t, frozen.LastTrackedSentAt)
	assert.WithinDuration(t, lastTrackedSentAt, *frozen.LastTrackedSentAt, time.Microsecond, "the moment comes back too")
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
	d := newDelivery(t, time.Now)
	first := d.recipient(fixtures.ContactAliceID)
	d.recipient(fixtures.ContactBobID)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, first))

	assert.Equal(t, broadcasts.Stats{Recipients: 2, Sent: 1, Pending: 1}, d.stats())
	assert.Equal(t, 1, d.stats().Processed())
	assert.Equal(t, broadcast.StatusSending, d.broadcastRow().Status)
}

// A recipient is pending until its message leaves pending: no message, or one still claimed.
func TestPendingMatchesRecipientsWhoseSendHasNotEnded(t *testing.T) {
	d := newDelivery(t, time.Now)
	unsent := d.recipient(fixtures.ContactAliceID)
	claimed := d.recipient(fixtures.ContactBobID)
	d.claim(claimed, 0)
	sent := d.recipient(fixtures.ContactCarolID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, sent))

	ids, err := d.s.BroadcastRecipient().Query().
		Where(broadcastrecipient.BroadcastID(fixtures.BroadcastSendingID), broadcasts.Pending()).
		IDs(d.t.Context())

	require.NoError(t, err)
	assert.ElementsMatch(t, []int64{unsent, claimed}, ids)
}

func TestBroadcastSettlesOnlyWhenNoSendIsPending(t *testing.T) {
	d := newDelivery(t, time.Now)
	first := d.recipient(fixtures.ContactAliceID)
	second := d.recipient(fixtures.ContactBobID)
	d.claim(second, 0)

	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, first))
	assert.Equal(t, broadcast.StatusSending, d.broadcastRow().Status, "a claimed send is still pending")

	d.env.DB.OutboundMessage.Update().Where(outboundmessage.BroadcastRecipientID(second)).SetStatus(outboundmessage.StatusSent).ExecX(d.t.Context()) // the claimed send ends
	require.NoError(t, d.broadcasts().Finalize(d.t.Context(), d.s, fixtures.BroadcastSendingID))
	assert.Equal(t, broadcast.StatusSent, d.broadcastRow().Status)
	assert.NotNil(t, d.broadcastRow().SentAt)
}

// Opens, clicks and unsubscribes each count once: the call that sets one reports it, a repeat
// does not, so the event is published once.
func TestEngagementIsRecordedOnce(t *testing.T) {
	d := newDelivery(t, time.Now)
	id := d.recipient(fixtures.ContactAliceID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, id))
	messageID := d.messageOf(id).ID

	// An open and a click are stamps of the recipient's Outbound message (ADR 0053), read by the
	// Broadcast's figures from there.
	for name, record := range map[string]func() (bool, error){
		"open":  func() (bool, error) { return d.out.StampOpened(d.t.Context(), d.s, messageID, time.Now()) },
		"click": func() (bool, error) { return d.out.StampClicked(d.t.Context(), d.s, messageID, time.Now()) },
		"unsubscribe": func() (bool, error) {
			return d.broadcasts().RecordUnsubscribe(d.t.Context(), d.s, messageID, time.Now())
		},
	} {
		first, err := record()
		require.NoError(t, err, name)
		again, err := record()
		require.NoError(t, err, name)
		assert.True(t, first, name+" is recorded by the first call")
		assert.False(t, again, name+" is not recorded twice")
	}

	assert.Equal(t, broadcasts.Stats{Recipients: 1, Sent: 1, Opened: 1, Clicked: 1, Unsubscribed: 1}, d.stats())
}

func TestEngagementOfAnUnknownMessageIsNothing(t *testing.T) {
	d := newDelivery(t, time.Now)

	recorded, err := d.out.StampOpened(d.t.Context(), d.s, 424242, time.Now())
	require.NoError(t, err)
	assert.False(t, recorded)

	recorded, err = d.broadcasts().RecordUnsubscribe(d.t.Context(), d.s, 424242, time.Now())
	require.NoError(t, err)
	assert.False(t, recorded, "a Contact that is not a recipient of the Broadcast matches nothing")
}

func TestRatio(t *testing.T) {
	assert.InDelta(t, 0.25, broadcasts.Ratio(1, 4), 1e-9)
	assert.Zero(t, broadcasts.Ratio(3, 0), "a zero denominator is 0, not Inf")
}

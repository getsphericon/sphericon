package broadcasts_test

import (
	"slices"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/identity/suspension"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/kernel/jobrun"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/contactsource"
)

func utc(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// dueOf is when each Contact of the Workspace is sent at, from what the plan left: its Recipient's job,
// else the moment its row waits in the backlog for.
func (d *delivery) dueOf(sched *queuedSends) map[int64]time.Time {
	d.t.Helper()
	rows, err := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(d.broadcastID)).All(d.t.Context())
	require.NoError(d.t, err)
	at := lo.SliceToMap(sched.sends, func(s queuedSend) (int64, time.Time) { return s.RecipientID, s.At })
	due := map[int64]time.Time{}
	for _, r := range rows {
		moment, queued := at[r.ID]
		if r.QueueAt != nil {
			moment, queued = *r.QueueAt, true
		}
		if queued {
			due[r.ContactID] = moment.UTC()
		}
	}
	return due
}

// Each Recipient of a Broadcast scheduled for a local time is sent at that time where it is (ADR 0157):
// in its Contact's time zone, else the Workspace's (Berlin) when it has none or the zone database does
// not know it. Without a Provider limit each send waits for its due moment, the Recipients are
// created in the order they fall due, and the first and last due moments are frozen on the Broadcast.
func TestEachRecipientIsSentAtTheLocalTimeInItsZone(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2026, time.November, 20, 20, 0) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)

	sched, err := d.run(fixtures.BroadcastBcZonedLocalID)

	require.NoError(t, err)
	due := d.dueOf(sched)
	assert.Equal(t, map[int64]time.Time{
		fixtures.ContactBcZonedKiritimatiID:  utc(2026, time.November, 20, 20, 0), // 10:00 at UTC+14, the start
		fixtures.ContactBcZonedTokyoID:       utc(2026, time.November, 21, 1, 0),
		fixtures.ContactBcZonedBerlinID:      utc(2026, time.November, 21, 9, 0),
		fixtures.ContactBcZonedUnknownZoneID: utc(2026, time.November, 21, 9, 0),  // a zone the database does not know: Berlin's
		fixtures.ContactBcZonedNoZoneID:      utc(2026, time.November, 21, 9, 0),  // no zone: Berlin's
		fixtures.ContactBcZonedKolkataID:     utc(2026, time.November, 21, 4, 30), // a half-hour zone
		fixtures.ContactBcZonedNewYorkID:     utc(2026, time.November, 21, 15, 0),
	}, due)
	created := d.env.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(d.broadcastID)).
		Order(ent.Asc(broadcastrecipient.FieldID)).AllX(t.Context())
	assert.IsNonDecreasing(t, lo.Map(created, func(r *ent.BroadcastRecipient, _ int) int64 { return r.DueAt.UnixNano() }), "the Recipients are created in the order they fall due")
	b := d.broadcastRow()
	require.NotNil(t, b.FirstDueAt)
	require.NotNil(t, b.LastDueAt)
	assert.True(t, utc(2026, time.November, 20, 20, 0).Equal(*b.FirstDueAt))
	assert.True(t, utc(2026, time.November, 21, 15, 0).Equal(*b.LastDueAt))
	require.NotNil(t, b.LastScheduledAt, "the last send is recorded though nothing limits the route")
	assert.True(t, b.LastDueAt.Equal(*b.LastScheduledAt))
}

// On the day the clocks go forward in Berlin 02:30 does not exist, and the Recipient is sent at 03:00,
// the first moment after the gap; on the day they go back it occurs twice and it is sent at the first.
func TestALocalTimeADaylightSavingChangeSkipsOrRepeatsIsTheFirstMomentThatReadsAsIt(t *testing.T) {
	cases := []struct {
		name        string
		broadcastID int64
		now         time.Time
		want        time.Time
	}{
		{"forward: 02:30 on 28 March 2027 is 03:00 CEST", fixtures.BroadcastBcZonedSpringID, utc(2027, time.March, 27, 12, 30), utc(2027, time.March, 28, 1, 0)},
		{"back: 02:30 on 25 October 2026 is its first, in CEST", fixtures.BroadcastBcZonedFallID, utc(2026, time.October, 24, 12, 30), utc(2026, time.October, 25, 0, 30)},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			d := newDeliveryOf(t, func() time.Time { return c.now }, fixtures.BcZonedID, c.broadcastID)

			sched, err := d.run(c.broadcastID)

			require.NoError(t, err)
			berlin := d.dueOf(sched)[fixtures.ContactBcZonedBerlinID]
			assert.True(t, c.want.Equal(berlin), "got %v", berlin)
		})
	}
}

// The due moments are frozen with the Recipients: a Contact whose zone changes after the freeze is sent
// at the moment frozen, and a plan that runs again reads the stored one.
func TestAZoneChangedAfterTheFreezeMovesNothing(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2026, time.November, 20, 20, 0) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)
	first, err := d.run(fixtures.BroadcastBcZonedLocalID)
	require.NoError(t, err)
	before := d.dueOf(first)[fixtures.ContactBcZonedBerlinID]
	require.NoError(t, d.env.Bus.WithinScopedTx(t.Context(), d.s, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the change of zone between the freeze and the replan is what the replan is asked about, and no fixture holds a Recipient frozen by a plan that ran here
		return ts.Contact().UpdateOneID(fixtures.ContactBcZonedBerlinID).SetTimeZone("Asia/Tokyo").Exec(t.Context())
	}))

	again, err := d.run(fixtures.BroadcastBcZonedLocalID)

	require.NoError(t, err)
	assert.True(t, before.Equal(d.dueOf(again)[fixtures.ContactBcZonedBerlinID]), "Berlin's Bea is still sent at Berlin's 10:00")
	assert.True(t, utc(2026, time.November, 21, 9, 0).Equal(before))
	assert.Equal(t, d.dueOf(first), d.dueOf(again), "no Recipient is added, lost or moved")
}

// A Contact added to the Segment after Schedule and before the start is a Recipient, due at the time in
// its zone, as with any Broadcast resolved at the start.
func TestAContactAddedBeforeTheStartIsARecipient(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2026, time.November, 20, 20, 0) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)
	var late *ent.Contact
	require.NoError(t, d.env.Bus.WithinScopedTx(t.Context(), d.s, func(ts *ent.Scoped, _ events.Publisher) (err error) {
		// test writes: the Contact that joins the Segment after Schedule is the operation under test: the plan resolves its audience at the start, no fixture can hold a Contact that did not exist at Schedule
		late, err = ts.Contact().Create().SetSource(contactsource.Manual).SetEmail("late@bczoned.example.com").SetTimeZone("Australia/Adelaide").Save(t.Context())
		return err
	}))

	sched, err := d.run(fixtures.BroadcastBcZonedLocalID)

	require.NoError(t, err)
	assert.True(t, utc(2026, time.November, 20, 23, 30).Equal(d.dueOf(sched)[late.ID]), "10:00 in Adelaide, UTC+10:30 in November")
}

// A Hold at the start keeps the plan from running: no Recipient exists until it lifts, and then the
// Recipients already due go at once and the rest at their due moments.
func TestAHoldAtTheStartFreezesNothingUntilItLifts(t *testing.T) {
	clock := testhelper.NewClock(utc(2026, time.November, 20, 20, 0))
	d := newDeliveryOf(t, clock.Now, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)
	// test writes: the Hold at the start is part of the behaviour under test: the same plan holds before the lift and goes through after it, and no fixture Workspace holds a Local-time Broadcast
	_, err := testhelper.Module[*suspension.Suspender](d.env).Suspend(d.t.Context(), fixtures.BcZonedID, suspension.SuspendInput{By: suspension.System, Reason: "abuse report"})
	require.NoError(t, err)

	_, err = d.run(fixtures.BroadcastBcZonedLocalID)

	var held *broadcasts.HeldError
	require.ErrorAs(t, err, &held)
	assert.Empty(t, d.recipientIDs(fixtures.BroadcastBcZonedLocalID), "no Recipient exists while it is held")
	now := utc(2026, time.November, 21, 2, 0)
	clock.Set(now)
	// test writes: the lift of the Hold is the operation under test: the same plan holds before it and goes through after it
	_, err = testhelper.Module[*suspension.Suspender](d.env).Unsuspend(d.t.Context(), fixtures.BcZonedID, suspension.System)
	require.NoError(t, err)

	sched, err := d.run(fixtures.BroadcastBcZonedLocalID)

	require.NoError(t, err)
	due := d.dueOf(sched)
	assert.True(t, now.Equal(due[fixtures.ContactBcZonedKiritimatiID]), "due since 20:00 the day before: at once")
	assert.True(t, now.Equal(due[fixtures.ContactBcZonedTokyoID]), "due at 01:00: at once")
	assert.True(t, utc(2026, time.November, 21, 9, 0).Equal(due[fixtures.ContactBcZonedBerlinID]))
	assert.True(t, utc(2026, time.November, 21, 15, 0).Equal(due[fixtures.ContactBcZonedNewYorkID]))
}

// A plan that starts after some Recipients' due moments sends them at once and the rest at their due
// moments: the plan of the Broadcast scheduled for 20:00 UTC on the 20th runs at 02:00 on the 21st.
func TestAPlanThatStartsLateSendsTheRecipientsAlreadyDueAtOnce(t *testing.T) {
	now := utc(2026, time.November, 21, 2, 0)
	d := newDeliveryOf(t, func() time.Time { return now }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)

	sched, err := d.run(fixtures.BroadcastBcZonedLocalID)

	require.NoError(t, err)
	due := d.dueOf(sched)
	assert.True(t, now.Equal(due[fixtures.ContactBcZonedKiritimatiID]), "due since 20:00 the day before: at once")
	assert.True(t, now.Equal(due[fixtures.ContactBcZonedTokyoID]), "due at 01:00: at once")
	assert.True(t, utc(2026, time.November, 21, 4, 30).Equal(due[fixtures.ContactBcZonedKolkataID]))
	assert.True(t, utc(2026, time.November, 21, 9, 0).Equal(due[fixtures.ContactBcZonedBerlinID]))
	assert.True(t, utc(2026, time.November, 21, 15, 0).Equal(due[fixtures.ContactBcZonedNewYorkID]))
}

// Under a Provider limit the Recipients share one timeline: with 10 due together and 1 due a second
// later, the eleventh goes one step after the tenth, not at its own due moment.
func TestTheProviderLimitHoldsAcrossDueMoments(t *testing.T) {
	d := newDeliveryOf(t, atFixedNow(), fixtures.BcZonedID, fixtures.BroadcastBcZonedPacedID) // through an Integration of 1 a second
	ids := d.recipientIDs(fixtures.BroadcastBcZonedPacedID)
	slices.Sort(ids) // the plan hands them over in the order they fall due: by id among those due together, as the fixtures place them

	// test writes: Pace is the operation under test: the test asserts the times it assigns and the last scheduled time it stores
	times, err := d.del.Pace(d.t.Context(), d.s, fixtures.BroadcastBcZonedPacedID, ids)

	require.NoError(t, err)
	due := utc(2030, time.March, 4, 11, 0)
	expected := make([]time.Duration, 11)
	for i := range expected {
		expected[i] = time.Duration(i) * time.Second
	}
	require.Equal(t, expected, sinceStart(times, due), "the eleventh, due at +1s, goes one step after the tenth (+9s)")
	last := d.broadcastRow().LastScheduledAt
	require.NotNil(t, last)
	assert.True(t, times[10].Equal(*last))
}

// A Recipient deferred by the Provider limit waits behind only the Recipients that are awake and due:
// Tomo, not yet due at 11:30, is not ahead of Nia although he has the lower id.
func TestARecipientNotYetDueIsNotInTheBacklogAheadOfADeferredOne(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2030, time.March, 4, 11, 30) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedBacklogID)
	bea := d.recipient(fixtures.ContactBcZonedBerlinID)
	nia := d.recipient(fixtures.ContactBcZonedNewYorkID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, bea)) // spends the second's one token

	var deferred *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, nia), &deferred)

	// Nobody is ahead of Nia: about a second plus jitter, not the two tokens' worth Tomo would make.
	assert.LessOrEqual(t, deferred.Delay, 1300*time.Millisecond)
}

// A Recipient deferred by the Send cap waits behind only the Recipients that are awake and due, as
// under a Provider limit. BcZonedCap's bucket is empty at 11:30, and one token takes 86.4 seconds:
// Bea, due and pending, is ahead of Nia, Tomo (the lowest id, due at 18:00) is not, so the wait is two
// tokens' worth, 172.8 seconds and its jitter, and not the three tokens' worth Tomo would make.
func TestARecipientNotYetDueIsNotInTheBacklogAheadOfOneDeferredBySendCap(t *testing.T) {
	d := newDeliveryWith(t, func() time.Time { return utc(2030, time.March, 4, 11, 30) }, fixtures.BcZonedCapID, fixtures.BroadcastBcZonedCapBacklogID, outboundmessages.Config{SendCaps: true})
	nia := d.recipient(fixtures.ContactBcZonedCapNiaID)

	var deferred *broadcasts.DeferredError
	require.ErrorAs(t, d.del.SendRecipient(d.t.Context(), d.s, nia), &deferred)

	assert.GreaterOrEqual(t, deferred.Delay, 172*time.Second)
	assert.LessOrEqual(t, deferred.Delay, 210*time.Second)
}

// Cancel in the middle of the span counts the Recipients not yet due as cancelled with the rest of the
// unsent, and none of their jobs sends.
func TestCancelInTheMiddleOfTheSpanStopsTheRecipientsNotYetDue(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2026, time.November, 20, 20, 0) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)
	_, err := d.run(fixtures.BroadcastBcZonedLocalID)
	require.NoError(t, err)
	kai := d.recipient(fixtures.ContactBcZonedKiritimatiID)
	nia := d.recipient(fixtures.ContactBcZonedNewYorkID)
	require.NoError(t, d.del.SendRecipient(d.t.Context(), d.s, kai))

	cancelled, err := d.cancel(fixtures.BroadcastBcZonedLocalID)

	require.NoError(t, err)
	assert.Equal(t, 6, cancelled.Unsent, "Kai's 10:00 was sent; the six not yet due are cancelled")
	assert.Equal(t, jobrun.Outcome{}, d.deliver(nia, firstAttempt), "the job of a Recipient not yet due sends nothing")
	assert.Equal(t, []string{fixtures.ContactBcZonedKiritimatiEmail}, d.box.recipients())
	assert.Equal(t, broadcasts.Stats{Recipients: 7, Sent: 1, Cancelled: 6}, d.stats())
}

// The report gives the first and the last due moment and, while it sends, how many Recipients are not
// yet due; the progress estimate is the last due moment, named as set by the Recipients' local time when
// nothing else is later.
func TestTheReportGivesTheSpanAndTheEstimateIsTheLastDueMoment(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2026, time.November, 20, 20, 0) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)
	_, err := d.run(fixtures.BroadcastBcZonedLocalID)
	require.NoError(t, err)

	detail, err := d.detail()

	require.NoError(t, err)
	require.NotNil(t, detail.Due.FirstDueAt)
	require.NotNil(t, detail.Due.LastDueAt)
	assert.True(t, utc(2026, time.November, 20, 20, 0).Equal(*detail.Due.FirstDueAt))
	assert.True(t, utc(2026, time.November, 21, 15, 0).Equal(*detail.Due.LastDueAt))
	assert.Equal(t, 6, detail.Due.NotYetDueCount, "all but Kai, due at the start, are not yet due")
	require.NotNil(t, detail.Progress)
	require.NotNil(t, detail.Progress.EstimatedCompletion)
	assert.True(t, utc(2026, time.November, 21, 15, 0).Equal(*detail.Progress.EstimatedCompletion))
	assert.Equal(t, broadcasts.LimitLocalTime, detail.Progress.LimitedBy)
}

func TestReplanningKeepsTheFrozenAudience(t *testing.T) {
	d := newDeliveryOf(t, func() time.Time { return utc(2026, time.November, 20, 20, 0) }, fixtures.BcZonedID, fixtures.BroadcastBcZonedLocalID)
	first, err := d.del.Plan(t.Context(), d.s, d.broadcastID)
	require.NoError(t, err)
	require.NotEmpty(t, first)
	require.NoError(t, d.env.Bus.WithinScopedTx(t.Context(), d.s, func(ts *ent.Scoped, _ events.Publisher) error {
		// test writes: the Contact joins after the first plan has frozen its audience and before the retry
		return ts.Contact().Create().SetSource(contactsource.Manual).SetEmail("later@bczoned.example.com").SetTimeZone("Australia/Adelaide").Exec(t.Context())
	}))
	again, err := d.del.Plan(t.Context(), d.s, d.broadcastID)
	require.NoError(t, err)
	assert.Equal(t, first, again)
}

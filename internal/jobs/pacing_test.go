package jobs_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// recipientJobTimes returns the scheduled time of every queued recipient job, in
// scheduled order.
func (e *riverEnv) recipientJobTimes(t *testing.T) []time.Time {
	t.Helper()
	res, err := e.queue.JobList(e.workCtx(),
		river.NewJobListParams().Kinds(broadcasts.SendRecipientArgs{}.Kind()).
			OrderBy(river.JobListOrderByScheduledAt, river.SortOrderAsc).First(1000))
	require.NoError(t, err)
	times := make([]time.Time, 0, len(res.Jobs))
	for _, j := range res.Jobs {
		times = append(times, j.ScheduledAt)
	}
	return times
}

// recipientJobRecipients returns the recipient of every queued recipient job, in scheduled order.
func (e *riverEnv) recipientJobRecipients(t *testing.T) []int64 {
	t.Helper()
	res, err := e.queue.JobList(e.workCtx(),
		river.NewJobListParams().Kinds(broadcasts.SendRecipientArgs{}.Kind()).
			OrderBy(river.JobListOrderByScheduledAt, river.SortOrderAsc).First(1000))
	require.NoError(t, err)
	return lo.Map(res.Jobs, func(j *rivertype.JobRow, _ int) int64 {
		var args broadcasts.SendRecipientArgs
		require.NoError(t, json.Unmarshal(j.EncodedArgs, &args))
		return args.RecipientID
	})
}

// broadcastRecipients are the recipient rows of the Broadcast.
func (e *riverEnv) broadcastRecipients(t *testing.T, id int64) []*ent.BroadcastRecipient {
	t.Helper()
	return e.Unscoped.BroadcastRecipient.Query().Where(broadcastrecipient.BroadcastID(id)).AllX(t.Context())
}

func (e *riverEnv) planBroadcast(t *testing.T, id int64) {
	t.Helper()
	w := jobs.NewSendBroadcastWorker(e.Unscoped, deliveryOf(e.TestEnv, newMod(e.TestEnv, resolvingTo(e.sender.sender))))
	require.NoError(t, w.Work(e.workCtx(), job(broadcasts.SendArgs{BroadcastID: id})))
}

// The plan starts at Outbound send's clock (the Instance clock), not the wall: through a limited
// Integration, the second recipient job is due one step after that clock's time (the first goes at once).
func TestThePlanStartsAtOutboundSendsClock(t *testing.T) {
	at := time.Now().Add(time.Hour)
	e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at })))

	e.planBroadcast(t, fixtures.BroadcastPacedTwoID)

	times := e.recipientJobTimes(t)
	require.NotEmpty(t, times)
	assert.WithinDuration(t, at.Add(500*time.Millisecond), times[1], time.Millisecond, "the second send is due one step after the clock's time")
}

// Each recipient job a plan queues through a limited route is scheduled one step after the one
// before it.
func TestRecipientJobsAreQueuedAStepApart(t *testing.T) {
	e := newRiverEnv(t)

	e.planBroadcast(t, fixtures.BroadcastPacedTwoID)

	recipients := e.broadcastRecipients(t, fixtures.BroadcastPacedTwoID)
	planned := e.recipientJobRecipients(t)
	require.ElementsMatch(t, lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID }), planned, "one job per recipient")
	require.Subset(t, lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }),
		[]int64{fixtures.ContactPacedAnnID, fixtures.ContactPacedBenID, fixtures.ContactPacedCatID}, "three recipients at least, so two gaps")
	times := e.recipientJobTimes(t)
	// The first goes at once, on the database's clock, a little after the app's read of its own.
	assert.LessOrEqual(t, times[1].Sub(times[0]), 505*time.Millisecond, "the second is due a step after the plan")
	for i := 2; i < len(times); i++ {
		assert.InDelta(t, 500*time.Millisecond, times[i].Sub(times[i-1]), float64(5*time.Millisecond), "one over the rate")
	}
}

// A plan job that runs again after it queued recipient jobs plans the same recipients: a queued
// Recipient's row says it has its job, so each has exactly one.
func TestARetriedPlanLeavesOneJobPerRecipient(t *testing.T) {
	e := newRiverEnv(t)

	e.planBroadcast(t, fixtures.BroadcastPacedPlainID)
	first := e.recipientJobRecipients(t)
	e.planBroadcast(t, fixtures.BroadcastPacedPlainID)

	recipients := e.broadcastRecipients(t, fixtures.BroadcastPacedPlainID)
	recipientIDs := lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	require.NotEmpty(t, recipientIDs)
	require.ElementsMatch(t, recipientIDs, first, "the first plan queues one job per recipient")
	retried := e.recipientJobRecipients(t)
	assert.ElementsMatch(t, recipientIDs, retried)
}

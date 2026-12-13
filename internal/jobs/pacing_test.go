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
	"github.com/getsphericon/sphericon/ent/broadcast"
	"github.com/getsphericon/sphericon/ent/broadcastrecipient"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// recipientJobTimes returns the scheduled time of every queued recipient job, in
// scheduled order.
func (e *riverEnv) recipientJobTimes(t *testing.T) []time.Time {
	t.Helper()
	res, err := e.queue.JobList(e.workCtx(),
		river.NewJobListParams().Kinds(jobkind.SendRecipient.Kind).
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
		river.NewJobListParams().Kinds(jobkind.SendRecipient.Kind).
			OrderBy(river.JobListOrderByScheduledAt, river.SortOrderAsc).First(1000))
	require.NoError(t, err)
	return lo.Map(res.Jobs, func(j *rivertype.JobRow, _ int) int64 {
		var args jobs.SendRecipientArgs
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
	require.NoError(t, armed(e.workCtx(), e.Unscoped, id))
	e.Unscoped.Broadcast.UpdateOneID(id).SetSendState(broadcast.SendStateSending).SetSendingStartedAt(time.Now()).ExecX(e.workCtx())
	w := jobs.NewSendBroadcastWorker(e.Unscoped, deliveryOf(e.TestEnv, newMod(e.TestEnv, resolvingTo(e.sender))))
	require.NoError(t, w.Work(e.workCtx(), job(broadcasts.SendArgs{BroadcastID: id})))
}

// The plan starts at Outbound send's clock (the Instance clock), not the wall: through a limited
// Integration, the first recipient job is due at that clock's time.
func TestThePlanStartsAtOutboundSendsClock(t *testing.T) {
	at := time.Now().Add(time.Hour)
	e := riverEnvOf(t, testhelper.Setup(t, testhelper.WithClock(func() time.Time { return at })))
	e.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(2).ExecX(e.workCtx())

	e.planBroadcast(t, fixtures.BroadcastDraftID)

	times := e.recipientJobTimes(t)
	require.NotEmpty(t, times)
	assert.WithinDuration(t, at, times[0], time.Millisecond, "the first send is due at the clock's time")
}

// The river adapter inserts each recipient job at the time the module computed for it.
func TestRiverAdapterSchedulesRecipientJobsAtTheModulesTimes(t *testing.T) {
	e := newRiverEnv(t)
	ctx := e.workCtx()
	e.Unscoped.Integration.UpdateOneID(fixtures.IntegrationAcmeDefaultID).SetMaxPerSecond(2).ExecX(ctx)

	e.planBroadcast(t, fixtures.BroadcastDraftID)

	recipients := e.broadcastRecipients(t, fixtures.BroadcastDraftID)
	planned := e.recipientJobRecipients(t)
	require.ElementsMatch(t, lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID }), planned, "one job per recipient")
	require.Subset(t, lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ContactID }),
		[]int64{fixtures.ContactAliceID, fixtures.ContactCarolID, fixtures.ContactLiamID}, "three recipients at least, so two gaps")
	times := e.recipientJobTimes(t)
	for i := 1; i < len(times); i++ {
		assert.InDelta(t, 500*time.Millisecond, times[i].Sub(times[i-1]), float64(5*time.Millisecond), "one over the rate")
	}
}

// A plan job that fails after inserting some recipient jobs is retried, and the retry plans the
// same recipients again: river refuses the second job of a recipient, so each has exactly one.
func TestARetriedPlanLeavesOneJobPerRecipient(t *testing.T) {
	e := newRiverEnv(t)

	e.planBroadcast(t, fixtures.BroadcastDraftID)
	first := e.recipientJobRecipients(t)
	e.planBroadcast(t, fixtures.BroadcastDraftID)

	recipients := e.broadcastRecipients(t, fixtures.BroadcastDraftID)
	recipientIDs := lo.Map(recipients, func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	require.NotEmpty(t, recipientIDs)
	require.ElementsMatch(t, recipientIDs, first, "the first plan queues one job per recipient")
	retried := e.recipientJobRecipients(t)
	assert.ElementsMatch(t, recipientIDs, retried)
}

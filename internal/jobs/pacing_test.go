package jobs_test

import (
	"encoding/json"
	"slices"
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
	row := e.Unscoped.Broadcast.GetX(t.Context(), id)
	plan := job(broadcasts.SendArgs{WorkspaceID: row.WorkspaceID, BroadcastID: id})
	require.NoError(t, w.Work(e.workCtx(), plan))
}

// A plan through a limited route queues the account's window, every job due at once: the Provider
// limit is kept where each send spends it, so no job has a moment of its own for the pace.
func TestAPlanThroughALimitedRouteQueuesItsWindowDueAtOnce(t *testing.T) {
	e := newRiverEnv(t)

	e.planBroadcast(t, fixtures.BroadcastPacedTwoID)

	rows := lo.Map(e.broadcastRecipients(t, fixtures.BroadcastPacedTwoID), func(r *ent.BroadcastRecipient, _ int) int64 { return r.ID })
	queued := e.recipientJobRecipients(t)
	require.ElementsMatch(t, slices.Sorted(slices.Values(rows))[:2], queued, "two a second")
	times := e.recipientJobTimes(t)
	assert.WithinDuration(t, times[0], times[1], 100*time.Millisecond)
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

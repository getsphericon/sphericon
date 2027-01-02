package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcastseriesoccurrence"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// The scheduler's tick (ADR 0135) queues the decision of each active series, the decision makes an issue,
// and the issue's own jobs send it. The ticks after it make no second issue.
func TestTheSeriesTickMakesAndSendsAnIssueOnce(t *testing.T) {
	clock := testhelper.NewClock(time.Date(2026, time.October, 26, 13, 1, 0, 0, time.UTC))
	blog := testhelper.NewBlog(t)
	blog.Post("new")
	env := testhelper.Setup(t, testhelper.WithClock(clock.Now), testhelper.WithWebhookReceiver(blog.URL))
	env.EnqueueJob(t, jobs.SeriesTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.SeriesTickArgs{})
	decisions := env.JobsOf(t, jobs.DecideSeriesArgs{}.Kind())
	env.PerformEnqueuedJobs(t, jobs.DecideSeriesArgs{})
	env.DeliverQueuedBroadcasts(t)
	clock.Advance(time.Minute)
	env.EnqueueJob(t, jobs.SeriesTickArgs{})
	env.PerformEnqueuedJobs(t, jobs.SeriesTickArgs{}, jobs.DecideSeriesArgs{})

	decided := lo.Map(decisions, func(args map[string]any, _ int) any { return args["broadcast_series_id"] })
	assert.Contains(t, decided, any(float64(fixtures.SeriesAlmanacWeeklyID)))
	assert.NotContains(t, decided, any(float64(fixtures.SeriesAlmanacDraftID)), "an inactive series is not decided")
	made := env.Unscoped.BroadcastSeriesOccurrence.Query().
		Where(broadcastseriesoccurrence.BroadcastSeriesID(fixtures.SeriesAlmanacWeeklyID)).
		WithBroadcast().AllX(t.Context())
	states := lo.Map(made, func(o *ent.BroadcastSeriesOccurrence, _ int) sendstate.State { return o.Edges.Broadcast.SendState })
	assert.Equal(t, []sendstate.State{sendstate.Sent}, states)
}

// A tick that comes round while a series' decision waits or runs queues none beside it.
func TestADecisionOfASeriesIsQueuedOnce(t *testing.T) {
	assert.Equal(t, jobkind.QueuedOnce(), jobs.DecideSeriesArgs{}.InsertOpts().UniqueOpts)
}

package jobs_test

import (
	"database/sql"
	"testing"
	"time"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver"
	"github.com/riverqueue/river/riverdriver/riverdatabasesql"
	"github.com/riverqueue/river/rivertype"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/broadcasts"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/cleanup"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper/metricstest"
)

// Queue depth counts the jobs ready to run per queue, and the oldest available age is how long
// the oldest of them has waited. A job scheduled for later is not ready and a running job is no
// longer waiting, so neither counts: their queues, like every empty queue, report 0.
func TestQueueMetricsReportDepthAndOldestAge(t *testing.T) {
	e := newRiverEnvWithRealQueue(t)
	metricstest.StartMetrics(t)
	unregister, err := jobs.RegisterQueueMetrics(e.pool)
	require.NoError(t, err)
	t.Cleanup(func() { cleanup.Report("unregister the gauge", unregister()) })

	ctx := t.Context()
	waiting := time.Now().Add(-time.Minute)
	insertJob(t, e.pool, river.QueueDefault, rivertype.JobStateAvailable, waiting)
	e.insert(t, jobs.SendNoticeArgs{EventID: "01METRICS", To: "b@example.com", Subject: "Welcome", Text: "B"})
	later := time.Now().Add(time.Hour)
	_, err = e.queue.Insert(ctx, broadcasts.SendArgs{WorkspaceID: fixtures.AcmeID, BroadcastID: fixtures.BroadcastDraftID, ScheduledAt: &later},
		&river.InsertOpts{ScheduledAt: later})
	require.NoError(t, err)
	insertJob(t, e.pool, jobkind.QueueWebhooks, rivertype.JobStateRunning, waiting)
	insertJob(t, e.pool, jobkind.QueueWebhooks, rivertype.JobStateDiscarded, waiting)
	insertJob(t, e.pool, jobkind.QueueWebhooks, rivertype.JobStateDiscarded, time.Now().Add(-time.Hour))

	scrape := metricstest.ScrapeMetrics(t)
	queue := map[string]string{"queue": river.QueueDefault}
	depth := scrape.Value(t, "river_queue_depth", queue)
	assert.InDelta(t, 2, depth, 0)
	age := scrape.Value(t, "river_queue_oldest_available_age_seconds", queue)
	assert.InDelta(t, time.Minute.Seconds(), age, 30, "the age is the oldest available job's wait")
	webhooks := map[string]string{"queue": jobkind.QueueWebhooks}
	running := scrape.Value(t, "river_queue_oldest_running_age_seconds", webhooks)
	assert.InDelta(t, time.Minute.Seconds(), running, 30)
	idleRunning := scrape.Value(t, "river_queue_oldest_running_age_seconds", queue)
	assert.Zero(t, idleRunning)
	discarded := scrape.Value(t, "river_queue_discarded", webhooks)
	assert.InDelta(t, 1, discarded, 0)
	idleDiscarded := scrape.Value(t, "river_queue_discarded", queue)
	assert.Zero(t, idleDiscarded)
	for _, idle := range []string{broadcasts.Queue, jobkind.QueueWebhooks} {
		q := map[string]string{"queue": idle}
		idleDepth := scrape.Value(t, "river_queue_depth", q)
		assert.Zero(t, idleDepth, "queue %s has nothing ready", idle)
		idleAge := scrape.Value(t, "river_queue_oldest_available_age_seconds", q)
		assert.Zero(t, idleAge, "queue %s has nothing waiting", idle)
	}
}

// insertJob puts a job in state into queue, due since scheduled. river's insert API makes a job
// with a time of its own scheduled, however long ago, so this goes through the driver's full
// insert, which takes a state.
func insertJob(t *testing.T, pool *sql.DB, queue string, state rivertype.JobState, scheduled time.Time) {
	t.Helper()
	var attempted, finalized *time.Time
	if state == rivertype.JobStateRunning || state == rivertype.JobStateDiscarded {
		attempted = new(scheduled)
		if state == rivertype.JobStateRunning {
			scheduled = scheduled.Add(-time.Hour)
		}
	}
	if state == rivertype.JobStateDiscarded {
		finalized = &scheduled
	}
	_, err := riverdatabasesql.New(pool).GetExecutor().JobInsertFull(t.Context(), &riverdriver.JobInsertFullParams{
		AttemptedAt: attempted,
		FinalizedAt: finalized,
		EncodedArgs: []byte(`{}`),
		Kind:        "waiting_for_the_gauge",
		MaxAttempts: river.MaxAttemptsDefault,
		Priority:    river.PriorityDefault,
		Queue:       queue,
		ScheduledAt: &scheduled,
		State:       state,
	})
	require.NoError(t, err)
}

package jobs_test

import (
	"testing"
	"time"

	"github.com/riverqueue/river"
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

	err = fixtures.LoadKeepingSequences(t.Context(), e.pool, e.cipher, "testdata/queue")
	require.NoError(t, err)

	scrape := metricstest.ScrapeMetrics(t)
	queue := map[string]string{"queue": river.QueueDefault}
	depth := scrape.Value(t, "river_queue_depth", queue)
	assert.InDelta(t, 2, depth, 0)
	hour := time.Hour.Seconds()
	age := scrape.Value(t, "river_queue_oldest_available_age_seconds", queue)
	assert.InDelta(t, hour, age, 30, "the age is the oldest available job's wait")
	webhooks := map[string]string{"queue": jobkind.QueueWebhooks}
	running := scrape.Value(t, "river_queue_oldest_running_age_seconds", webhooks)
	assert.InDelta(t, hour, running, 30)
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

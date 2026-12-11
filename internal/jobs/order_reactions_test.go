package jobs_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// queuedKinds are the kinds of the waiting jobs of kinds, one entry for each job.
func queuedKinds(t *testing.T, env *testhelper.TestEnv, kinds ...string) []string {
	t.Helper()
	var out []string
	for _, kind := range kinds {
		for range env.JobRowsOf(t, kind) {
			out = append(out, kind)
		}
	}
	return out
}

var (
	ruleJob    = jobkind.RuleEvaluate.Kind
	triggerJob = jobkind.EvaluateTrigger.Kind
)

// An order Event's Rule and Trigger jobs wait for the orders job (ADR 0235): the publish queues the
// orders job, the Webhooks and the rest, and performing the orders job queues them.
func TestAnOrderEventsRuleAndTriggerJobsAreQueuedByTheOrdersJob(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-1", "total": 20.0, "currency": "USD"}))

	atPublish := queuedKinds(t, env, jobs.OrderEventArgs{}.Kind(), jobs.WebhookEventArgs{}.Kind(), ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{jobs.OrderEventArgs{}.Kind(), jobs.WebhookEventArgs{}.Kind()}, atPublish,
		"the webhooks job is still the producer's, the Rule and Trigger jobs wait")

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	afterOrders := queuedKinds(t, env, ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{ruleJob, triggerJob}, afterOrders)
}

// Whatever the outcome of the orders job, the Event's Rules and Triggers are queued: an Event held
// for its Order Completed.
func TestTheOrdersJobQueuesReactionsForAHeldEvent(t *testing.T) {
	env := testhelper.Setup(t)
	held := orderEvent(orders.ActionUpdated, map[string]any{"order_id": "R-2", "total": 30.0, "currency": "USD"})
	publishEvent(t, env, held)
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	queued := queuedKinds(t, env, ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{ruleJob, triggerJob}, queued, "held until its Order Completed")
}

// An Order Completed that repeats an Order queues its reactions too.
func TestTheOrdersJobQueuesReactionsForAnIdenticalRepeat(t *testing.T) {
	env := testhelper.Setup(t)
	for i := range 2 {
		ev := orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-3", "total": 20.0, "currency": "USD"})
		ev.DedupID = []string{"first", "again"}[i]
		publishEvent(t, env, ev)
	}
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	queued := queuedKinds(t, env, ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{ruleJob, ruleJob, triggerJob, triggerJob}, queued, "recorded, then an identical repeat")
}

// An orders job that is discarded past its attempts still queues them, through River's end-of-job
// hook.
func TestADiscardedOrdersJobStillQueuesReactions(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-4", "total": 20.0, "currency": "USD"}))
	row := *env.JobRowsOf(t, jobs.OrderEventArgs{}.Kind())[0]
	hook := jobs.NewOrderReactions(env.DB, env.Bus)

	// A failed attempt with attempts left is retried: nothing is queued yet.
	row.Attempt = row.MaxAttempts - 1
	require.Error(t, hook.WorkEnd(t.Context(), &row, errors.New("boom")))
	retried := queuedKinds(t, env, ruleJob, triggerJob)
	assert.Empty(t, retried)

	row.Attempt = row.MaxAttempts
	require.Error(t, hook.WorkEnd(t.Context(), &row, errors.New("boom")), "the hook leaves the job's error as it is")
	discarded := queuedKinds(t, env, ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{ruleJob, triggerJob}, discarded)
}

// A Backfill of order Events starts no Rule and no Automation, though its Orders are recorded.
func TestABackfilledOrderEventQueuesNoReactions(t *testing.T) {
	env := testhelper.Setup(t)
	publishIn(events.WithCause(t.Context(), events.Backfill()), t, env,
		orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-5", "total": 20.0, "currency": "USD"}))

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	queued := queuedKinds(t, env, ruleJob, triggerJob)
	assert.Empty(t, queued)
}

// An Event that is no order Event keeps ADR 0101's fan-out: its Rule and Trigger jobs are queued at
// publish.
func TestANonOrderEventQueuesItsReactionsAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent("page_view", nil))

	queued := queuedKinds(t, env, ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{ruleJob, triggerJob}, queued)
}

// River redelivers a job, so the orders job of one Event can run more than once: its Rule and Trigger
// jobs are queued once all the same.
func TestARetriedOrdersJobQueuesItsReactionsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-6", "total": 20.0, "currency": "USD"}))

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	queued := queuedKinds(t, env, ruleJob, triggerJob)
	assert.ElementsMatch(t, []string{ruleJob, triggerJob}, queued)
}

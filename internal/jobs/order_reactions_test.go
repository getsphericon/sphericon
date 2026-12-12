package jobs_test

import (
	"errors"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	eejobs "github.com/getsphericon/sphericon/ee/jobs"
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// sourcesOf are the source ids of the stored Events of an action, which the Rule and Trigger jobs
// of those Events carry.
func sourcesOf(t *testing.T, env *testhelper.TestEnv, action string) []string {
	t.Helper()
	rows := env.StoredEvents(t, action)
	// A fixture Event has no source id: only an Event a test publishes has one.
	return lo.FilterMap(rows, func(row *ent.Event, _ int) (string, bool) { return lo.FromPtr(row.SourceID), row.SourceID != nil })
}

// ruleSources and triggerSources are the Events, by source id, whose Rule and Trigger jobs wait for
// Alice, the Contact of the order Events of these tests.
func ruleSources(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	queued := queuedArgs[jobs.EvaluateRulesArgs](t, env, jobs.EvaluateRulesArgs{}.Kind())
	forAlice := lo.Filter(queued, func(a jobs.EvaluateRulesArgs, _ int) bool { return a.ContactID == fixtures.ContactAliceID })
	return lo.Map(forAlice, func(a jobs.EvaluateRulesArgs, _ int) string { return a.SourceID })
}

func triggerSources(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	queued := queuedArgs[jobs.EvaluateTriggerArgs](t, env, jobs.EvaluateTriggerArgs{}.Kind())
	forAlice := lo.Filter(queued, func(a jobs.EvaluateTriggerArgs, _ int) bool { return a.ContactID == fixtures.ContactAliceID })
	return lo.Map(forAlice, func(a jobs.EvaluateTriggerArgs, _ int) string { return a.SourceID })
}

// An order Event's Rule and Trigger jobs wait for the orders job (ADR 0235): the publish queues the
// orders job and the Webhooks, and performing the orders job queues the rest. The Audit log's and the
// Erasures stream's consumers want no collected Event, so none of their jobs is queued either.
func TestAnOrderEventsRuleAndTriggerJobsAreQueuedByTheOrdersJob(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-1", "total": 20.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionCompleted)

	orderJobs := queuedArgs[jobs.OrderEventArgs](t, env, jobs.OrderEventArgs{}.Kind())
	webhooks := queuedArgs[jobs.WebhookEventArgs](t, env, jobs.WebhookEventArgs{}.Kind())
	audit := queuedArgs[eejobs.EntryEventArgs](t, env, eejobs.EntryEventArgs{}.Kind())
	export := queuedArgs[eejobs.ErasureEventArgs](t, env, eejobs.ErasureEventArgs{}.Kind())
	rulesAtPublish, triggersAtPublish := ruleSources(t, env), triggerSources(t, env)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	assert.Equal(t, []string{orders.ActionCompleted}, lo.Map(orderJobs, func(a jobs.OrderEventArgs, _ int) string { return a.Action }))
	assert.Equal(t, stored, lo.Map(webhooks, func(a jobs.WebhookEventArgs, _ int) string { return a.SourceID() }))
	assert.Empty(t, audit)
	assert.Empty(t, export)
	assert.Empty(t, rulesAtPublish)
	assert.Empty(t, triggersAtPublish)
	rules := ruleSources(t, env)
	assert.Equal(t, stored, rules)
	triggers := triggerSources(t, env)
	assert.Equal(t, stored, triggers)
}

// Whatever the outcome of the orders job, the Event's Rules and Triggers are queued: an Event held
// for its Order Completed.
func TestTheOrdersJobQueuesReactionsForAHeldEvent(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionUpdated, map[string]any{"order_id": "R-2", "total": 30.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionUpdated)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	rules := ruleSources(t, env)
	assert.Equal(t, stored, rules, "held until its Order Completed")
	triggers := triggerSources(t, env)
	assert.Equal(t, stored, triggers)
}

// An Order Completed that repeats an Order queues its reactions too.
func TestTheOrdersJobQueuesReactionsForAnIdenticalRepeat(t *testing.T) {
	env := testhelper.Setup(t)
	props := map[string]any{"order_id": "R-3", "total": 20.0, "currency": "USD"}
	first := orderEvent(orders.ActionCompleted, props)
	first.DedupID = "first"
	again := orderEvent(orders.ActionCompleted, props)
	again.DedupID = "again"
	publishEvent(t, env, first)
	publishEvent(t, env, again)
	stored := sourcesOf(t, env, orders.ActionCompleted)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	rules := ruleSources(t, env)
	assert.ElementsMatch(t, stored, rules, "recorded, then an identical repeat")
	triggers := triggerSources(t, env)
	assert.ElementsMatch(t, stored, triggers)
}

// A conflicting repeat of an Order Completed is refused by the Orders module, which ends the job; its
// Event is still stored, so its Rule and Trigger jobs are queued, as the first one's are.
func TestTheOrdersJobQueuesReactionsForARefusedConflictingRepeat(t *testing.T) {
	env := testhelper.Setup(t)
	first := orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-7", "total": 20.0, "currency": "USD"})
	first.DedupID = "first"
	conflicting := orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-7", "total": 99.0, "currency": "USD"})
	conflicting.DedupID = "conflicting"
	publishEvent(t, env, first)
	publishEvent(t, env, conflicting)
	stored := sourcesOf(t, env, orders.ActionCompleted)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	rules := ruleSources(t, env)
	assert.ElementsMatch(t, stored, rules, "the refused Event reaches its Rules")
	triggers := triggerSources(t, env)
	assert.ElementsMatch(t, stored, triggers)
}

// An orders job that is discarded past its attempts still queues them, through River's end-of-job
// hook.
func TestADiscardedOrdersJobStillQueuesReactions(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-4", "total": 20.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionCompleted)
	row := *env.JobRowsOf(t, jobs.OrderEventArgs{}.Kind())[0]
	hook := jobs.NewOrderReactions(env.DB, env.Bus)

	// A failed attempt with attempts left is retried: nothing is queued yet.
	row.Attempt = row.MaxAttempts - 1
	retriedErr := hook.WorkEnd(t.Context(), &row, errors.New("boom"))
	rulesWhileRetried := ruleSources(t, env)

	row.Attempt = row.MaxAttempts
	discardedErr := hook.WorkEnd(t.Context(), &row, errors.New("boom"))

	require.Error(t, retriedErr)
	assert.Empty(t, rulesWhileRetried)
	require.Error(t, discardedErr, "the hook leaves the job's error as it is")
	rules := ruleSources(t, env)
	assert.Equal(t, stored, rules)
	triggers := triggerSources(t, env)
	assert.Equal(t, stored, triggers)
}

// A Backfill of order Events starts no Rule and no Automation, though its Orders are recorded.
func TestABackfilledOrderEventQueuesNoReactions(t *testing.T) {
	env := testhelper.Setup(t)
	publishIn(events.WithCause(t.Context(), events.Backfill()), t, env,
		orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-5", "total": 20.0, "currency": "USD"}))

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	rules := ruleSources(t, env)
	assert.Empty(t, rules)
	triggers := triggerSources(t, env)
	assert.Empty(t, triggers)
}

// An Event that is no order Event keeps ADR 0101's fan-out: its Rule and Trigger jobs are queued at
// publish.
func TestANonOrderEventQueuesItsReactionsAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent("page_view", nil))
	stored := sourcesOf(t, env, "page_view")

	rules := ruleSources(t, env)
	assert.Equal(t, stored, rules)
	triggers := triggerSources(t, env)
	assert.Equal(t, stored, triggers)
}

// River redelivers a job, so the orders job of one Event can run more than once: its Rule and Trigger
// jobs are queued once all the same.
func TestARetriedOrdersJobQueuesItsReactionsOnce(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-6", "total": 20.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionCompleted)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})
	env.RetryJobs(t, jobs.OrderEventArgs{})
	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	rules := ruleSources(t, env)
	assert.Equal(t, stored, rules)
	triggers := triggerSources(t, env)
	assert.Equal(t, stored, triggers)
}

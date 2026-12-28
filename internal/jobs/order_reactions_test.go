package jobs_test

import (
	"context"
	"testing"

	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/internal/domain/contacts/orders"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/orderrecording"
)

// sourcesOf are the source ids of the stored Events of an action, which the Rule and Trigger jobs
// of those Events carry.
func sourcesOf(t *testing.T, env *testhelper.TestEnv, action string) []string {
	t.Helper()
	rows := env.StoredEvents(t, action)
	// A fixture Event has no source id: only an Event a test publishes has one.
	return lo.FilterMap(rows, func(row *ent.Event, _ int) (string, bool) { return lo.FromPtr(row.SourceID), row.SourceID != nil })
}

// aliceSources are the Events, by source id, whose jobs of one kind wait for Alice, the Contact of
// the order Events of these tests.
func aliceSources(t *testing.T, env *testhelper.TestEnv, kind string) []string {
	t.Helper()
	return lo.FilterMap(env.EvaluatedEvents(t, kind), func(row *ent.Event, _ int) (string, bool) {
		return lo.FromPtr(row.SourceID), lo.FromPtr(row.ContactID) == fixtures.ContactAliceID
	})
}

func ruleSources(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return aliceSources(t, env, jobs.EvaluateRulesArgs{}.Kind())
}

func triggerSources(t *testing.T, env *testhelper.TestEnv) []string {
	t.Helper()
	return aliceSources(t, env, jobs.EvaluateTriggerArgs{}.Kind())
}

// requireReactionsQueued is that the Rule and Trigger jobs of exactly the stored Events wait.
func requireReactionsQueued(t *testing.T, env *testhelper.TestEnv, stored []string, msgAndArgs ...any) {
	t.Helper()
	rules, triggers := ruleSources(t, env), triggerSources(t, env)
	assert.ElementsMatch(t, stored, rules, msgAndArgs...)
	assert.ElementsMatch(t, stored, triggers)
}

// An order Event's Rule and Trigger jobs wait for the orders job (ADR 0235): the publish queues the
// orders job and the Webhooks, and performing the orders job queues the rest.
func TestAnOrderEventsRuleAndTriggerJobsAreQueuedByTheOrdersJob(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-1", "total": 20.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionCompleted)

	orderJobs := queuedArgs[jobs.OrderEventArgs](t, env, jobs.OrderEventArgs{}.Kind())
	webhooks := queuedArgs[jobs.WebhookEventArgs](t, env, jobs.WebhookEventArgs{}.Kind())
	rulesAtPublish, triggersAtPublish := ruleSources(t, env), triggerSources(t, env)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	assert.Equal(t, []string{orders.ActionCompleted}, lo.Map(orderJobs, func(a jobs.OrderEventArgs, _ int) string { return a.Action }))
	assert.Equal(t, stored, lo.Map(webhooks, func(a jobs.WebhookEventArgs, _ int) string { return a.SourceID() }))
	assert.Empty(t, rulesAtPublish)
	assert.Empty(t, triggersAtPublish)
	requireReactionsQueued(t, env, stored)
}

// Whatever the outcome of the orders job, the Event's Rules and Triggers are queued: an Event held
// for its Order Completed.
func TestTheOrdersJobQueuesReactionsForAHeldEvent(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionUpdated, map[string]any{"order_id": "R-2", "total": 30.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionUpdated)

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	requireReactionsQueued(t, env, stored, "held until its Order Completed")
}

// A repeat of an Order Completed queues its reactions too. An identical repeat is recorded; a
// conflicting one is refused by the Orders module, which ends the job, but its Event is still
// stored, so its Rule and Trigger jobs are queued, as the first one's are.
func TestTheOrdersJobQueuesReactionsForARepeat(t *testing.T) {
	for name, tc := range map[string]struct {
		orderID     string
		repeatTotal float64
		msg         string
	}{
		"an identical repeat":          {orderID: "R-3", repeatTotal: 20.0, msg: "recorded, then an identical repeat"},
		"a refused conflicting repeat": {orderID: "R-7", repeatTotal: 99.0, msg: "the refused Event reaches its Rules"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			first := orderEvent(orders.ActionCompleted, map[string]any{"order_id": tc.orderID, "total": 20.0, "currency": "USD"})
			first.DedupID = "first"
			repeat := orderEvent(orders.ActionCompleted, map[string]any{"order_id": tc.orderID, "total": tc.repeatTotal, "currency": "USD"})
			repeat.DedupID = "repeat"
			publishEvent(t, env, first)
			publishEvent(t, env, repeat)
			stored := sourcesOf(t, env, orders.ActionCompleted)

			env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

			requireReactionsQueued(t, env, stored, tc.msg)
		})
	}
}

// recordingAttempt is one attempt of the orders job of args, worked by hand: the attempt's number
// decides what a failure queues.
func recordingAttempt(ctx context.Context, t *testing.T, env *testhelper.TestEnv, args jobs.OrderEventArgs, number int) error {
	t.Helper()
	worker := jobs.NewOrderEventWorker(env.DB, testhelper.Module[*orderrecording.UseCase](env), env.Bus)
	row := &rivertype.JobRow{Attempt: number, MaxAttempts: 3}
	return worker.Work(ctx, &river.Job[jobs.OrderEventArgs]{JobRow: row, Args: args})
}

// An orders job whose recording keeps failing queues them on its last attempt, not on one that is
// retried, and not on one a stopping client interrupted, which spends no attempt.
func TestARecordingThatKeepsFailingQueuesReactionsOnItsLastAttempt(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-4", "total": 20.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionCompleted)
	queued := queuedArgs[jobs.OrderEventArgs](t, env, jobs.OrderEventArgs{}.Kind())
	queuedActions := lo.Map(queued, func(a jobs.OrderEventArgs, _ int) string { return a.Action })
	require.Equal(t, []string{orders.ActionCompleted}, queuedActions)
	failing := queued[0]
	// The database stores no NUL byte, so the Order cannot be inserted: a failure and no refusal.
	failing.OrderID = "R-4\x00"
	stopped, stop := context.WithCancel(t.Context())
	stop()

	retriedErr := recordingAttempt(t.Context(), t, env, failing, 2)
	interruptedErr := recordingAttempt(stopped, t, env, failing, 3)
	rulesBeforeTheLast, triggersBeforeTheLast := ruleSources(t, env), triggerSources(t, env)
	lastErr := recordingAttempt(t.Context(), t, env, failing, 3)

	require.ErrorContains(t, retriedErr, "create order")
	require.ErrorIs(t, interruptedErr, context.Canceled)
	require.ErrorContains(t, lastErr, "create order")
	refused := validation.IsRefusal(lastErr)
	assert.False(t, refused)
	assert.Empty(t, rulesBeforeTheLast)
	assert.Empty(t, triggersBeforeTheLast)
	requireReactionsQueued(t, env, stored)
	credits := env.JobRowsOf(t, jobs.ResultCreditEventArgs{}.Kind())
	assert.Empty(t, credits)
}

// A Backfill of order Events starts no Rule and no Automation, though its Orders are recorded.
func TestABackfilledOrderEventQueuesNoReactions(t *testing.T) {
	env := testhelper.Setup(t)
	publishIn(events.WithCause(t.Context(), events.Backfill()), t, env,
		orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-5", "total": 20.0, "currency": "USD"}))

	env.PerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	rules, triggers := ruleSources(t, env), triggerSources(t, env)
	assert.Empty(t, rules)
	assert.Empty(t, triggers)
}

// An order Event of the tracker reports no Order (ADR 0355): no orders job waits for it, and its Rule
// and Trigger jobs are queued at publish as any other Event's.
func TestAnOrderEventOfTheTrackerQueuesItsReactionsAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	ev := orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-8", "total": 20.0, "currency": "USD"})
	ev.VisitorID = "alice-laptop"
	publishEvent(t, env, ev)
	stored := sourcesOf(t, env, orders.ActionCompleted)

	orderJobs := env.JobRowsOf(t, jobs.OrderEventArgs{}.Kind())
	assert.Empty(t, orderJobs)
	requireReactionsQueued(t, env, stored)
}

// An Event that is no order Event keeps ADR 0101's fan-out: its Rule and Trigger jobs are queued at
// publish.
func TestANonOrderEventQueuesItsReactionsAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent("page_view", nil))
	stored := sourcesOf(t, env, "page_view")

	requireReactionsQueued(t, env, stored)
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

	requireReactionsQueued(t, env, stored)
}

// A recording the Orders module refuses ends its job on the first attempt, and the Event's Rules
// and Triggers are queued all the same, with no Result credit.
func TestARefusedRecordingStillQueuesReactions(t *testing.T) {
	env := testhelper.Setup(t)
	publishEvent(t, env, orderEvent(orders.ActionCompleted, map[string]any{"order_id": "R-9", "total": 20.0, "currency": "USD"}))
	stored := sourcesOf(t, env, orders.ActionCompleted)
	queued := queuedArgs[jobs.OrderEventArgs](t, env, jobs.OrderEventArgs{}.Kind())
	queuedActions := lo.Map(queued, func(a jobs.OrderEventArgs, _ int) string { return a.Action })
	require.Equal(t, []string{orders.ActionCompleted}, queuedActions)
	// Publication checks an order Event as the recording does, so the refused job is made by hand:
	// an Order Completed must name its currency.
	refused := queued[0]
	refused.Currency = ""
	env.DeleteJobs(t, jobs.OrderEventArgs{})
	env.EnqueueJob(t, refused)

	env.TryPerformEnqueuedJobs(t, jobs.OrderEventArgs{})

	ended := env.JobRowsOf(t, jobs.OrderEventArgs{}.Kind())
	states := lo.Map(ended, func(row *rivertype.JobRow, _ int) rivertype.JobState { return row.State })
	assert.Equal(t, []rivertype.JobState{rivertype.JobStateCancelled}, states)
	requireReactionsQueued(t, env, stored)
	credits := env.JobRowsOf(t, jobs.ResultCreditEventArgs{}.Kind())
	assert.Empty(t, credits)
}

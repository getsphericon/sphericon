package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// Loaded history and a backfilled Event that pass a Trigger's filter still enroll no one, while a
// live one of the same properties does (ADR 0133): the filter adds to what triggers, it never
// lifts the rule that history starts nothing.
func TestAHistoricEventPassingTheTriggerFilterEnrollsNoOne(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	// Capped's Automation "Paid orders" starts on order.completed Events whose status is paid.
	paidOrder := func(contactID int64) *events.CollectedEvent {
		return &events.CollectedEvent{WorkspaceID: fixtures.CappedID, ContactID: contactID, Action: "order.completed",
			Properties: map[string]any{"status": "paid"}, OccurredAt: time.Now()}
	}

	publishIn(events.WithCause(ctx, events.Backfill()), t, env, paidOrder(fixtures.ContactCappedEliID))
	historyTriggers := triggersOn(t, env, "order.completed")
	publishEvent(t, env, paidOrder(fixtures.ContactCappedDanID))
	live := triggersOn(t, env, "order.completed")
	liveContacts := lo.Map(live, func(args jobs.EvaluateTriggerArgs, _ int) int64 { return args.ContactID })
	require.Equal(t, []int64{fixtures.ContactCappedDanID}, liveContacts)
	require.NoError(t, jobs.NewEvaluateTriggerWorker(env.Unscoped, testhelper.Module[*automations.StepExecution](env)).Work(ctx, job(live[0])))

	assert.Empty(t, historyTriggers, "a backfilled Event queues no evaluation")
	run, err := env.Unscoped.AutomationRun.Query().Where(automationrun.AutomationID(fixtures.AutomationCappedPaidOrdersID)).Only(ctx)
	require.NoError(t, err)
	assert.EqualValues(t, fixtures.ContactCappedDanID, run.ContactID)
}

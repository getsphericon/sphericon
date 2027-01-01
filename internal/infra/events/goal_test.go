package events_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"
)

// The goal Event is evaluated before the trigger's evaluation has run: its own evaluation finds no
// Enrollment to end, but its row was stored when it was published, so the trigger's evaluation
// then makes the Enrollment already at its goal (#751).
func TestAGoalEventConsumedBeforeTheTriggerEndsTheEnrollmentWhenItIsMade(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := scoped.New(env.DB, fixtures.AcmeID)
	failed := time.Now().Add(-time.Hour)
	paid := failed.Add(30 * time.Minute)
	publishAlone(t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: fixtures.ContactAliceID, Action: "payment_succeeded", OccurredAt: paid,
	})

	// test writes: the goal event consumed before the trigger is the operation under test
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, acme, automations.OnEventInput{ContactID: fixtures.ContactAliceID, Event: automations.Event{Action: "payment_succeeded", OccurredAt: paid}}))
	// test writes: the trigger event is the operation under test: the enrollment must end when it is made
	occurrence := testhelper.PublishedAutomationOccurrence(t.Context(), t, env, fixtures.AcmeID, automations.OnEventInput{
		ContactID: fixtures.ContactAliceID, Event: automations.Event{Action: "payment_failed", OccurredAt: failed},
	})
	// test writes: run the trigger that must record the goal already met before any step.
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, acme, occurrence))

	run, err := env.Unscoped.AutomationRun.Query().
		Where(automationrun.AutomationID(fixtures.AutomationPaymentRecoveryID), automationrun.ContactID(fixtures.ContactAliceID)).
		Only(ctx)
	require.NoError(t, err)
	assert.Equal(t, runstate.ProgressStateGoalReached, run.ProgressState)
}

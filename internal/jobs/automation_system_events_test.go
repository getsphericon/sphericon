package jobs_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/kernel/jobkind"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// enrollmentEvents counts the System events of the Contact's Enrollment in the Automation, by
// action (#897).
func enrollmentEvents(t *testing.T, env *testhelper.TestEnv, automationID, contactID int64) map[string]int {
	t.Helper()
	out := map[string]int{}
	messages := env.QueuedMessages(t,
		systemevent.AutomationEnrolled, systemevent.AutomationCompleted,
		systemevent.AutomationGoalReached, systemevent.AutomationExited, systemevent.AutomationFailed)
	for i := range messages {
		m := &messages[i]
		if m.Data["automationId"] == jsonID(automationID) && m.Data["contactId"] == jsonID(contactID) {
			out[m.Envelope.Name]++
		}
	}
	return out
}

// jsonID is an id as a published payload decodes it.
func jsonID(id int64) json.Number { return json.Number(strconv.FormatInt(id, 10)) }

func TestAnEnrollmentRecordsItsBeginningAndItsCompletion(t *testing.T) {
	env := testhelper.Setup(t)
	enrollVia(t, env, fixtures.AutomationJobsGreetingID, fixtures.ContactAliceID)
	began := enrollmentEvents(t, env, fixtures.AutomationJobsGreetingID, fixtures.ContactAliceID)

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(acceptingSender())))
	ended := enrollmentEvents(t, env, fixtures.AutomationJobsGreetingID, fixtures.ContactAliceID)

	assert.Equal(t, map[string]int{systemevent.AutomationEnrolled: 1}, began)
	assert.Equal(t, map[string]int{systemevent.AutomationEnrolled: 1, systemevent.AutomationCompleted: 1}, ended)
}

// The Payment recovery fixture's live version: trigger payment_failed, exit event account_closed,
// goal event payment_succeeded.
func TestAnEnrollmentRecordsReachingItsGoalAndLeaving(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	acme := env.DB.Scoped(fixtures.AcmeID)
	on := func(contactID int64, action string) {
		t.Helper()
		// test writes: each Event the helper hands the engine is the input under test: the test asserts the goal and the exit are recorded as the Enrollment reaches them
		occurrence := testhelper.PublishedAutomationOccurrence(ctx, t, env, fixtures.AcmeID, automations.OnEventInput{
			ContactID: contactID,
			Event:     automations.Event{Action: action, OccurredAt: time.Now()},
		})
		// test writes: apply the occurrence whose effect on Enrollment is asserted below.
		require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(ctx, acme, occurrence))
	}

	on(fixtures.ContactAliceID, "payment_failed")
	on(fixtures.ContactAliceID, "payment_succeeded")
	on(fixtures.ContactBobID, "payment_failed")
	on(fixtures.ContactBobID, "account_closed")
	alice := enrollmentEvents(t, env, fixtures.AutomationPaymentRecoveryID, fixtures.ContactAliceID)
	bob := enrollmentEvents(t, env, fixtures.AutomationPaymentRecoveryID, fixtures.ContactBobID)
	exits := triggersOn(t, env, systemevent.AutomationExited)
	assert.Equal(t, []int64{fixtures.ContactBobID}, triggerContacts(exits))

	assert.Equal(t, map[string]int{systemevent.AutomationEnrolled: 1, systemevent.AutomationGoalReached: 1}, alice)
	assert.Equal(t, map[string]int{systemevent.AutomationEnrolled: 1, systemevent.AutomationExited: 1}, bob)
}

func TestAFailedEnrollmentRecordsOneNonreactiveOutcome(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.respond(http.StatusNotFound, "gone", "")

	require.Error(t, h.attempt(h.worker(h.rcv.allow), runID, 1))
	recorded := enrollmentEvents(t, h.TestEnv, fixtures.AutomationQuahogHookID, fixtures.ContactQuahogQuinnID)

	require.NoError(t, h.attempt(h.worker(h.rcv.allow), runID, 2))
	assert.Equal(t, map[string]int{systemevent.AutomationFailed: 1}, recorded)
	messages := h.QueuedMessages(t, systemevent.AutomationFailed)
	require.NotEmpty(t, messages)
	assert.Equal(t, strconv.FormatInt(runID, 10), messages[0].Data["enrollmentId"])
	assert.Equal(t, "http_status", messages[0].Data["failureKind"])
	assert.NotContains(t, messages[0].Data, "excerpt")
}

func TestDeactivationPublishesExitsWithoutQueueingReactions(t *testing.T) {
	env := testhelper.Setup(t)
	scope := env.DB.Scoped(fixtures.AcmeID)
	// test writes: deactivation must publish exits without starting further reactions.
	result, err := testhelper.Module[*automations.Module](env).Deactivate(t.Context(), scope, fixtures.AutomationWelcomeSeriesID)
	require.NoError(t, err)
	require.Positive(t, result.Ended)
	exits := env.QueuedMessages(t, systemevent.AutomationExited)
	reasons := make(map[any]any)
	for _, exit := range exits {
		reasons[exit.Data["enrollmentId"]] = exit.Data["reason"]
	}
	assert.Equal(t, map[any]any{
		strconv.FormatInt(fixtures.AutomationRunWelcomeWaitingID, 10):      "deactivated",
		strconv.FormatInt(fixtures.AutomationRunWelcomeWaitingLaterID, 10): "deactivated",
		strconv.FormatInt(fixtures.AutomationRunFenceWelcomeAliceID, 10):   "deactivated",
	}, reasons)
	triggers := triggersOn(t, env, systemevent.AutomationExited)
	assert.Empty(t, triggers)
	evaluations := queuedArgs[jobs.EvaluateRulesArgs](t, env, jobkind.RuleEvaluate.Kind)
	assert.False(t, lo.ContainsBy(evaluations, func(args jobs.EvaluateRulesArgs) bool {
		return args.Action == systemevent.AutomationExited
	}))
}

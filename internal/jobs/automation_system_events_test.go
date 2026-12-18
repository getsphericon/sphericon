package jobs_test

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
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
		systemevent.AutomationGoalReached, systemevent.AutomationExited)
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

	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(&fakeSender{})))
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

	assert.Equal(t, map[string]int{systemevent.AutomationEnrolled: 1, systemevent.AutomationGoalReached: 1}, alice)
	assert.Equal(t, map[string]int{systemevent.AutomationEnrolled: 1, systemevent.AutomationExited: 1}, bob)
}

// A failed Enrollment is an operational failure, not something the Contact did: it records no
// System event of its end.
func TestAFailedEnrollmentRecordsNoEnd(t *testing.T) {
	h := newHTTPStepHarness(t)
	runID := int64(fixtures.AutomationRunQuahogHookID)
	h.rcv.respond(http.StatusNotFound, "gone", "")

	require.Error(t, h.attempt(h.worker(h.rcv.allow), runID, 1))
	recorded := enrollmentEvents(t, h.TestEnv, fixtures.AutomationQuahogHookID, fixtures.ContactQuahogQuinnID)

	assert.Empty(t, recorded, "the fixture Enrollment's failure publishes no System event")
}

package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// storedEventOf is a stored fixture Event as its trigger job hands it on (#752).
func storedEventOf(t *testing.T, env *testhelper.TestEnv, id int64) automations.Event {
	t.Helper()
	stored, err := env.Unscoped.Event.Get(t.Context(), id)
	require.NoError(t, err)
	return automations.Event{Action: stored.Action, SourceID: *stored.SourceID, OccurredAt: stored.OccurredAt}
}

// An Automation's email renders the properties of the Event that started the Enrollment (#752):
// "your payment of €49 failed". A value is HTML-escaped as a Contact's is, and a property the Event
// lacks (card_hint) renders empty.
func TestAnAutomationEmailRendersTheTriggeringEventsProperties(t *testing.T) {
	env := testhelper.Setup(t)
	ev := storedEventOf(t, env, fixtures.EventPaymentFailedID)

	// test writes: the payment_failed Event reaching the engine is what the test asserts: the email the Enrollment sends renders that Event's properties
	require.NoError(t, testhelper.Module[*automations.StepExecution](env).OnEvent(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.OnEventInput{ContactID: fixtures.ContactPaymentFailedID, Event: ev}))
	fs := &fakeSender{}
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs)))

	subjects := subjectsOf(fs)
	require.Equal(t, []string{"Your payment did not go through", "Last reminder"}, subjects)
	assert.Contains(t, fs.sent[0].Text, `Your payment of €49 for <b>Pro</b> "annual" did not go through. Please update your card.`)
	assert.NotContains(t, fs.sent[0].HTML, "<b>Pro</b>", "the value is escaped, not markup")
}

// An Enrollment no Event began (a Rule's whose Event is no longer stored) renders every `event` tag
// empty.
func TestAnAutomationEmailOfAnEnrollmentNoEventBeganRendersTheEventEmpty(t *testing.T) {
	env := testhelper.Setup(t)
	in := automations.EnrollOnRuleInput{AutomationID: fixtures.AutomationPaymentRecoveryID, ContactID: fixtures.ContactPaymentFailedID}
	// test writes: enrolling Alice on a Rule's firing with no stored Event is the entry under test: the email of an Enrollment no Event began renders every event tag empty
	made, err := testhelper.Module[*automations.StepExecution](env).EnrollOnRule(t.Context(), env.DB.Scoped(fixtures.AcmeID), in)
	require.NoError(t, err)
	require.True(t, made.Enrolled)

	fs := &fakeSender{}
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs)))

	subjects := subjectsOf(fs)
	require.Equal(t, []string{"Your payment did not go through", "Last reminder"}, subjects)
	assert.Contains(t, fs.sent[0].Text, "Your payment of for did not go through. Please update your card.", "the text part collapses the spaces")
}

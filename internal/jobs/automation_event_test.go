package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Automation's email renders the properties of the Event that started the Enrollment (#752):
// "your payment of €49 failed". A value is HTML-escaped as a Contact's is, and a property the Event
// lacks (card_hint) renders empty. Fixture: Dana's Enrollment, which keeps the properties of the
// payment_failed Event that began it.
func TestAnAutomationEmailRendersTheTriggeringEventsProperties(t *testing.T) {
	env := testhelper.Setup(t)
	queueStep(t, env, fixtures.AutomationRunPgRecoveryEventDanaID)

	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	subjects := subjectsOf(fs)
	require.Equal(t, []string{"Your payment did not go through", "Last reminder"}, subjects)
	assert.Contains(t, fs.sent()[0].Text, `Your payment of €49 for <b>Pro</b> "annual" did not go through. Please update your card.`)
	assert.NotContains(t, fs.sent()[0].HTML, "<b>Pro</b>", "the value is escaped, not markup")
}

// An Enrollment no Event began (a Rule's whose Event is no longer stored) renders every `event` tag
// empty. Fixture: Dora's Enrollment, which keeps no Event.
func TestAnAutomationEmailOfAnEnrollmentNoEventBeganRendersTheEventEmpty(t *testing.T) {
	env := testhelper.Setup(t)
	queueStep(t, env, fixtures.AutomationRunPgRecoveryNoEventDoraID)

	fs := newMailbox()
	env.RunQueuedSteps(t, stepperOf(env, resolvingTo(fs.sender)))

	subjects := subjectsOf(fs)
	require.Equal(t, []string{"Your payment did not go through", "Last reminder"}, subjects)
	assert.Contains(t, fs.sent()[0].Text, "Your payment of for did not go through. Please update your card.", "the text part collapses the spaces")
}

package jobs_test

import (
	"encoding/json"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/contact"
	"github.com/getsphericon/sphericon/ent/rulefiring"
	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/rules"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/db"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// An Event's copies (an Enrollment's `event`, a Wait for event's `awaited`, a Firing's properties)
// hold its numbers with the digits they were sent with, and so does everything made from a copy.

const (
	longID     = json.Number("9007199254740993")
	longAmount = json.Number("1234567890.123456789")
	// coursesField is a number Custom field of Acme.
	coursesField = "courses_completed"
)

// longNumbers are properties that hold numbers a float64 has no room for, at their top and inside.
func longNumbers() map[string]any {
	return map[string]any{
		"orderId": longID, "price": json.Number("19.90"),
		"order": map[string]any{"amount": longAmount, "ids": []any{longID, longAmount}},
	}
}

// numbersIn is a text that prints and compares the numbers of the copy named by path.
func numbersIn(path string) string {
	p := "{{ " + path + ".properties."
	return p + "orderId }} / " + p + "order.amount }} / " + p + "order.ids[0] }} / " + p + "price }} / " +
		"{% if " + path + ".properties.price > 9 %}over nine{% endif %}"
}

const numbersPrinted = "9007199254740993 / 1234567890.123456789 / 9007199254740993 / 19.90 / over nine"

// exactFieldOf is what the Contact's Custom field key holds, a number as it is stored.
func exactFieldOf(t *testing.T, env *testhelper.TestEnv, contactID int64, key string) any {
	t.Helper()
	fields, err := db.ExactDocuments[map[string]any](t.Context(), env.Unscoped.Contact.Query().Where(contact.ID(contactID)).Modify, contact.FieldCustomFields)
	require.NoError(t, err)
	return fields[contactID][key]
}

// The Enrollment a Trigger begins copies the numbers unchanged, and a Set field and a Notice take them
// from there.
func TestATriggeredEnrollmentKeepsTheDigitsOfItsEventsNumbers(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Long numbers",
		setFieldStep(coursesField, fromEvent("orderId")),
		notifyStep(notifyMembers[:1], numbersIn("event")))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	demoRequestedBy(t, env, contactID, longNumbers())

	run := env.Unscoped.AutomationRun.GetX(t.Context(), enrollmentOf(t, env, auto, contactID))
	assert.EqualValues(t, longNumbers(), run.EventProperties)
	field := exactFieldOf(t, env, contactID, coursesField)
	assert.Equal(t, longID, field)
	notices := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, notices)
	assert.Contains(t, notices[0].Text, numbersPrinted)
}

// An Enroll step passes the numbers of the Enrollment's Event on to the Enrollment it makes.
func TestAnEnrollStepPassesOnTheDigitsOfItsEventsNumbers(t *testing.T) {
	env := testhelper.Setup(t)

	startsEnrollStep(t, env, "en_go", longNumbers())

	enrolled := env.Unscoped.AutomationRun.GetX(t.Context(), enrollmentOf(t, env, fixtures.AutomationEnrollTargetID, fixtures.ContactEnrollStepUmaID))
	assert.EqualValues(t, longNumbers(), enrolled.EventProperties)
}

// The Event a Wait for event arrived on is kept with its numbers unchanged, for a Set field and a
// Notice after it.
func TestAWaitForEventKeepsTheDigitsOfItsEventsNumbers(t *testing.T) {
	env, clock, auto, contactID := purchaseFlow(t,
		setFieldStep(coursesField, fromAwaited("purchase", "orderId")),
		notifyStep(notifyMembers[:1], numbersIn("awaited.purchase")),
		automationstep.New(automationstep.Wait{Seconds: 3600}))

	publishIn(t.Context(), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: contactID, Action: purchaseAction, OccurredAt: clock.Now(), Properties: longNumbers(),
	})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})

	record := recordOfStep(t, env, enrollmentOf(t, env, auto, contactID), 0)
	assert.EqualValues(t, longNumbers(), record.AwaitedProperties)
	field := exactFieldOf(t, env, contactID, coursesField)
	assert.Equal(t, longID, field)
	notices := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, notices)
	assert.Contains(t, notices[0].Text, numbersPrinted)
}

// A Rule's Firing keeps the numbers of its Event unchanged, its Set field and its Notice take them
// from there, and the Enrollment its Enroll begins copies them from the Event.
func TestARuleKeepsTheDigitsOfItsEventsNumbers(t *testing.T) {
	env := testhelper.Setup(t)
	rule := setFieldRule(t, env,
		setField(coursesField, fromEvent("orderId")),
		ruleaction.Action{Type: ruleaction.Notify, MembershipIDs: notifyMembers[:1], Text: numbersIn("event")},
		ruleaction.Action{Type: ruleaction.Enroll, AutomationID: fixtures.AutomationJobsGreetingID})
	contactID := notifyContact(t, env, "lead@example.org", "Lena")

	publishIn(t.Context(), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: contactID, Action: "plan_chosen", Properties: longNumbers(),
	})
	env.PerformEnqueuedJobs(t, jobs.EvaluateRulesArgs{}, rules.ActionsArgs{})

	firing := env.Unscoped.RuleFiring.Query().Where(rulefiring.RuleID(rule.ID), rulefiring.ContactID(contactID)).OnlyX(t.Context())
	enrolled := env.Unscoped.AutomationRun.GetX(t.Context(), enrollmentOf(t, env, fixtures.AutomationJobsGreetingID, contactID))
	assert.EqualValues(t, longNumbers(), firing.Properties)
	assert.EqualValues(t, longNumbers(), enrolled.EventProperties)
	field := exactFieldOf(t, env, contactID, coursesField)
	assert.Equal(t, longID, field)
	notices := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, notices)
	assert.Contains(t, notices[0].Text, numbersPrinted)
}

// A Rule's HTTP request carries a number of its Event with the digits it was sent with.
func TestARulesHTTPRequestCarriesTheDigitsOfItsEventsNumber(t *testing.T) {
	env := testhelper.Setup(t)
	h := pendingHTTPRule(t, env, fixtures.RuleFiringQuahogHookLongNumberPendingID)

	require.NoError(t, h.attempt(h.allowing(), 1))

	bodies := callBodies(h.rcv.received())
	assert.Equal(t, []string{`{"n":9007199254740993}`}, bodies)
}

// The path preview prints the text the real Enrollment sends for the same Event, a comparison of its
// numbers included.
func TestThePathPreviewReadsTheEventsNumbersAsTheEnrollmentDoes(t *testing.T) {
	env := testhelper.Setup(t)
	auto := effectAutomation(t, env, "Previewed numbers", notifyStep(notifyMembers[:1], numbersIn("event")))
	contactID := notifyContact(t, env, "lead@example.org", "Lena")
	m := testhelper.Module[*automations.Module](env)

	preview, err := m.PathPreview(t.Context(), scoped.New(env.DB, fixtures.AcmeID), auto,
		automations.PathPreviewInput{ContactID: contactID, EventProperties: longNumbers()})
	require.NoError(t, err)
	demoRequestedBy(t, env, contactID, longNumbers())

	notified, found := lo.Find(preview.Steps, func(step automations.PathPreviewStep) bool { return step.Kind == automationstep.KindNotify })
	require.True(t, found)
	assert.Equal(t, new(numbersPrinted), notified.Notification)
	notices := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, notices)
	assert.Contains(t, notices[0].Text, numbersPrinted)
}

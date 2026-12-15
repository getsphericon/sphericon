package jobs_test

import (
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/automationsteprecord"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/infra/events"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
)

// The `awaited` subject of Set field and Notify (ADR 0125, ADR 0136): the copy a Wait for event
// keeps of the Event it arrived on, read by the Steps after it.

const (
	purchaseAction = "purchase.made"
	purchaseWait   = time.Hour
)

// fromAwaited is a Set field value that copies the property key of the Event the Wait for event name
// arrived on.
func fromAwaited(name, key string) ruleaction.Value {
	return ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceAwaited, Name: name, Key: key}
}

// waitForPurchase is a Wait for event named `purchase` that waits an hour for a purchase.made, both
// its paths empty.
func waitForPurchase() automationstep.Step {
	return automationstep.New(automationstep.WaitForEvent{
		Name: "purchase", TimeoutSeconds: int(purchaseWait / time.Second),
		Awaits:  automationstep.AwaitedEvent{Matchers: []eventmatcher.Matcher{{Action: purchaseAction}}},
		Arrived: automationstep.Root(), TimedOut: automationstep.Root(),
	})
}

// purchaseFlow publishes an Automation on `demo.requested` whose Steps are a Wait for event for a
// purchase and then the steps given, on an env whose clock the test moves, and enrolls a Contact in it.
func purchaseFlow(t *testing.T, steps ...automationstep.Step) (env *testhelper.TestEnv, clock *testhelper.Clock, auto, contactID int64) {
	t.Helper()
	clock = testhelper.NewClock(time.Now().UTC().Truncate(time.Second))
	env = testhelper.Setup(t, testhelper.WithClock(clock.Now))
	auto = effectAutomation(t, env, "Purchases", append([]automationstep.Step{waitForPurchase()}, steps...)...)
	contactID = notifyContact(t, env, "lead@example.org", "Lena")
	demoRequestedBy(t, env, contactID, nil)
	return env, clock, auto, contactID
}

// purchased records the Contact's purchase of product, and runs the jobs it queues.
func purchased(t *testing.T, env *testhelper.TestEnv, clock *testhelper.Clock, contactID int64, product string) {
	t.Helper()
	publishIn(t.Context(), t, env, &events.CollectedEvent{
		WorkspaceID: fixtures.AcmeID, ContactID: contactID, Action: purchaseAction, OccurredAt: clock.Now(), Properties: map[string]any{"product": product},
	})
	env.PerformEnqueuedJobs(t, jobs.EvaluateTriggerArgs{}, automations.RunStepArgs{})
}

// A Set field after a Wait for event copies a property of the Event the wait arrived on to the
// Contact; the Notice of a Notify names it.
func TestASetFieldAndANotifyAfterAWaitForEventReadTheEventItArrivedOn(t *testing.T) {
	env, clock, auto, contactID := purchaseFlow(t,
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromAwaited("purchase", "product")),
		notifyStep(notifyMembers[:1], "Bought: {{ awaited.purchase.properties.product }}"))

	purchased(t, env, clock, contactID, "Lamp")

	runID := enrollmentOf(t, env, auto, contactID)
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	outcome := lo.FromPtr(recordOfStep(t, env, runID, 1).Outcome)
	assert.Equal(t, "Lamp", plan)
	assert.Equal(t, automationsteprecord.OutcomeDone, outcome)
	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNotifyNoticeArgs{})
	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	assert.Contains(t, got[0].Text, "Bought: Lamp")
}

// After the wait timed out there is no copy: the Set field is skipped as `no_property`, the Notice
// renders the tag empty, and the Enrollment goes on.
func TestASetFieldAndANotifyAfterAWaitThatTimedOutFindNoCopy(t *testing.T) {
	env, clock, auto, contactID := purchaseFlow(t,
		setFieldStep(fixtures.CustomFieldAcmePlanKey, fromAwaited("purchase", "product")),
		notifyStep(notifyMembers[:1], "Bought: [{{ awaited.purchase.properties.product }}]"))

	clock.Advance(purchaseWait + time.Minute)
	env.RunQueuedSteps(t, stepperAt(env, testhelper.Module[*outboundmessages.Module](env), clock.Now))

	runID := enrollmentOf(t, env, auto, contactID)
	record := recordOfStep(t, env, runID, 1)
	assert.Equal(t, automationsteprecord.OutcomeSkipped, lo.FromPtr(record.Outcome))
	assert.Equal(t, automationsteprecord.EffectSkipReasonNoProperty, lo.FromPtr(record.EffectSkipReason))
	plan := customFieldOf(t, env, contactID, fixtures.CustomFieldAcmePlanKey)
	assert.Nil(t, plan)
	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(t.Context(), runID).ProgressState)
	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNotifyNoticeArgs{})
	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	assert.Contains(t, got[0].Text, "Bought: []")
}

// What the Event carried is inert in the Notice: a link in the product is no link.
func TestTheAwaitedEventInANoticeIsInert(t *testing.T) {
	env, clock, _, contactID := purchaseFlow(t, notifyStep(notifyMembers[:1], "Bought: {{ awaited.purchase.properties.product }}"))

	purchased(t, env, clock, contactID, "see https://evil.example/x")

	env.PerformEnqueuedJobs(t, jobs.NoticeEventArgs{}, jobs.SendNotifyNoticeArgs{})
	got := env.SystemMail.To(ownerAddress)
	require.NotEmpty(t, got)
	assert.NotContains(t, got[0].Text, "https://evil.example")
}

// A Set field's `awaited` subject names a Wait for event that comes before it, in a Wait for event
// that keeps a copy; a save naming another is refused.
func TestASetFieldNamingNoWaitForEventBeforeItIsRefusedAtSave(t *testing.T) {
	env := testhelper.Setup(t)
	s := env.DB.Scoped(fixtures.AcmeID)
	m := testhelper.Module[*automations.Module](env)
	save := func(steps ...automationstep.Step) error {
		// test writes: the Create under test
		_, err := m.Create(t.Context(), s, automations.CreateInput{
			Name: "Save", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: demoRequested}}, Steps: new(automationstep.Root(steps...)),
		})
		return err
	}
	set := func(name string) automationstep.Step {
		return setFieldStep(fixtures.CustomFieldAcmePlanKey, fromAwaited(name, "product"))
	}

	require.NoError(t, save(waitForPurchase(), set("purchase")))
	require.ErrorIs(t, save(set("purchase"), waitForPurchase()), automations.ErrInvalidStep, "a Wait for event after the Step")
	require.ErrorIs(t, save(waitForPurchase(), set("refund")), automations.ErrInvalidStep, "no such Wait for event")
	require.ErrorIs(t, save(waitForPurchase(), set("")), automations.ErrInvalidStep, "no name")
	require.ErrorIs(t, save(waitForPurchase(), setFieldStep(fixtures.CustomFieldAcmePlanKey, fromAwaited("purchase", ""))), automations.ErrInvalidStep, "no key")
	trigger := setFieldStep(fixtures.CustomFieldAcmePlanKey, fromEvent("product"))
	trigger.Payload = automationstep.SetField{Field: fixtures.CustomFieldAcmePlanKey, Value: ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger, Name: "purchase", Key: "product"}}
	require.NoError(t, save(trigger), "a name beside the trigger subject is dropped, not read")
}

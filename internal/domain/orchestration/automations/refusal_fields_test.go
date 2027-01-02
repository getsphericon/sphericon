package automations_test

import (
	"errors"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/datetrigger"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
	"github.com/getsphericon/sphericon/internal/vocabulary/ruleaction"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

// Event tests whose filter names what the Workspace does not have.
const (
	taggedNoSuchTag = `{"kind":"event","selection":{"kind":"system","action":"contact.tagged","channels":[]},"operator":"atLeast","times":1,
		"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"no-such-tag"}}]}}`
	submittedNoSuchForm = `{"kind":"event","selection":{"kind":"system","action":"onsite_form.submitted","channels":[]},"operator":"atLeast","times":1,
		"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"formId","test":{"kind":"text","operator":"eq","value":"999999"}}]}}`
)

// branchOf is a Branch with n listed paths, each with no Condition.
func branchOf(n int) automationstep.Branch {
	return automationstep.Branch{Paths: make([]automationstep.BranchPath, n)}
}

// splitOf is a Split with a path of each weight.
func splitOf(weights ...int) automationstep.Split {
	paths := make([]automationstep.SplitPath, len(weights))
	for i, w := range weights {
		paths[i] = automationstep.SplitPath{Weight: w}
	}
	return automationstep.Split{ConversionWindowDays: 7, Paths: paths}
}

// refusedFields are the json names of the request fields a refusal is reported against: every field
// a form lists, or the one field of a single refusal.
func refusedFields(t *testing.T, err error) []string {
	t.Helper()
	if form, ok := errors.AsType[*validation.FieldsError](err); ok {
		return slices.Collect(maps.Keys(form.Messages()))
	}
	refusal, ok := errors.AsType[*validation.RefusalError](err)
	require.True(t, ok, "the error is a refusal")
	return []string{refusal.Field()}
}

// A refusal of a rule that is about one field of a Step names that field, below the Step's
// location in the request, so a client shows it under the field; a rule about the Step as a whole
// (the weights of a Split summing to 100) stays at the Step.
func TestAStepRefusalNamesTheFieldItIsAbout(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	for name, c := range map[string]struct {
		step  automationstep.Payload
		field string
	}{
		"a wait that lasts no time":      {automationstep.Wait{Seconds: -1}, "steps.steps[0].seconds"},
		"a blank tag":                    {automationstep.ApplyTag{Tag: "  "}, "steps.steps[0].tag"},
		"a set field without a field":    {automationstep.SetField{}, "steps.steps[0].field"},
		"a branch path with no test":     {branchOf(1), "steps.steps[0].paths[0].condition"},
		"a split weight under the least": {splitOf(100, 0), "steps.steps[0].paths[1].weight"},
		"a split window out of range": {
			automationstep.Split{ConversionWindowDays: 400, Paths: []automationstep.SplitPath{{Weight: 50}, {Weight: 50}}},
			"steps.steps[0].conversionWindowDays",
		},
		"weights that do not sum to 100": {splitOf(50, 40), "steps.steps[0]"},
		"a wait for event with no time to wait": {
			automationstep.WaitForEvent{Name: "paid", Awaits: automationstep.AwaitedEvent{Matchers: []eventmatcher.Matcher{{Action: "paid"}}}},
			"steps.steps[0].timeoutSeconds",
		},
	} {
		t.Run(name, func(t *testing.T) {
			// test writes: the Create under test: it refuses the step, naming the field
			_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{
				Name: "x", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "y"}}, Steps: steps(c.step),
			})

			require.ErrorIs(t, err, automations.ErrInvalidStep)
			fields := refusedFields(t, err)
			assert.Contains(t, fields, c.field)
		})
	}
}

// An Enroll step names its Automation: a refusal of the one it names is on that field.
func TestAnEnrollRefusalNamesTheAutomationField(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	source := int64(fixtures.AutomationEnrollSourceID)

	_, err := m.Update(t.Context(), scoped.New(env.DB, fixtures.EnrollStepID), source, automations.UpdateInput{Steps: enrollingIn(source)})

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	fields := refusedFields(t, err)
	assert.Contains(t, fields, "steps.steps[0].automationId")
}

// The other rules of a Step that are about one field name it too: a name another Step holds, the
// HTTP step's call, a Set field's value, a Notify's members, a Wait until's date field, the
// Condition of a Branch path and the Integration a send step names (ADR 0206).
func TestAStepRefusalOfAnotherRuleNamesItsField(t *testing.T) {
	env := testhelper.Setup(t)
	missing := int64(999999)
	for name, c := range map[string]struct {
		steps automationstep.Path
		field string
	}{
		"a name another step holds": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", nil), waitNamed(t, reviewID, "purchase", nil)),
			"steps.steps[1].name",
		},
		"a hook URL that is no URL": {
			automationstep.Root(automationstep.New(automationstep.HTTP{Name: "hook", URL: "nope", Body: "{}"})),
			"steps.steps[0].url",
		},
		"a set field of a field the catalogue lacks": {
			automationstep.Root(automationstep.New(automationstep.SetField{Field: "nope", Value: ruleaction.Value{Kind: ruleaction.Literal, Literal: "pro"}})),
			"steps.steps[0].field",
		},
		"a literal the field's type does not read": {
			automationstep.Root(automationstep.New(automationstep.SetField{Field: "courses_completed", Value: ruleaction.Value{Kind: ruleaction.Literal, Literal: "42"}})),
			"steps.steps[0].value.value",
		},
		"a copied property with no key": {
			automationstep.Root(automationstep.New(automationstep.SetField{Field: "plan", Value: ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceTrigger}})),
			"steps.steps[0].value.key",
		},
		"a copy from a wait for event that is not named": {
			automationstep.Root(automationstep.New(automationstep.SetField{Field: "plan", Value: ruleaction.Value{Kind: ruleaction.Property, Source: conditiontree.SourceAwaited, Key: "k"}})),
			"steps.steps[0].value.subject.name",
		},
		"a notify naming nobody": {
			automationstep.Root(automationstep.New(automationstep.Notify{Text: "hi"})),
			"steps.steps[0].membershipIds",
		},
		"a wait until on a field the catalogue lacks": {
			automationstep.Root(automationstep.New(automationstep.WaitUntil{Until: automationstep.OnDate{Date: datetrigger.Date{
				Field: datetrigger.Field{Kind: datetrigger.CustomField, Key: "no_such_field"}, Recurrence: localcalendar.Once, LocalTime: "10:00",
			}}})),
			"steps.steps[0].until.field",
		},
		"a branch path whose condition is unreadable": {
			automationstep.Root(automationstep.Step{ID: judgeID, Payload: automationstep.Branch{
				Paths:     []automationstep.BranchPath{{Condition: conditiontree.Branch{Group: groupOf(t, `{"kind":"bogus"}`)}, Steps: []automationstep.Step{}}},
				Otherwise: automationstep.Root(),
			}}),
			"steps.steps[0].paths[0].condition.entries[0]",
		},
		"a branch path whose message test names a later step": {
			version(t, testingBranch(messageTest(t, laterID, conditiontree.MessageOpened)), emailStep(laterID)),
			"steps.steps[4].paths[0].condition",
		},
		"a branch path whose awaited test names no wait for event": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", nil), judging(t, awaitedOver100(t, "refund"))),
			"steps.steps[1].paths[0].condition.entries[0].of.name",
		},
		"an awaited event that is infrastructure": {
			automationstep.Root(awaiting(eventmatcher.Matcher{Action: "paid"}, eventmatcher.Matcher{Action: systemevent.MessageSent})),
			"steps.steps[0].awaits.matchers[1].selection.action",
		},
		"an awaited event that repeats another": {
			automationstep.Root(awaiting(eventmatcher.Matcher{Action: "paid"}, eventmatcher.Matcher{Action: "paid"})),
			"steps.steps[0].awaits.matchers[1].selection.action",
		},
		"an awaited event's filter of a tag the workspace lacks": {
			automationstep.Root(awaiting(eventmatcher.Matcher{Action: "paid"}, eventmatcher.Matcher{Action: systemevent.ContactTagged, Filter: propertyEq(t, "tag", "no-such-tag")})),
			"steps.steps[0].awaits.matchers[1].filter.entries[0]",
		},
		"a wait for event whose condition is unreadable": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", []string{`{"kind":"bogus"}`})),
			"steps.steps[0].awaits.condition.entries[0]",
		},
		"a branch path that counts events of a tag the workspace lacks": {
			automationstep.Root(judging(t, taggedNoSuchTag)),
			"steps.steps[0].paths[0].condition.entries[0].filter.entries[0]",
		},
		"a branch path that counts submissions of a form the workspace lacks": {
			automationstep.Root(judging(t, submittedNoSuchForm)),
			"steps.steps[0].paths[0].condition.entries[0].filter.entries[0]",
		},
		"a wait for event whose condition counts events of a tag the workspace lacks": {
			automationstep.Root(waitNamed(t, purchaseID, "purchase", []string{taggedNoSuchTag})),
			"steps.steps[0].awaits.condition.entries[0].filter.entries[0]",
		},
		"an integration the workspace lacks": {
			automationstep.Root(automationstep.New(emailVia(&missing))),
			"steps.steps[0].integrationId",
		},
	} {
		t.Run(name, func(t *testing.T) {
			err := saveVersion(t, env, c.steps)

			fields := refusedFields(t, err)
			assert.Contains(t, fields, c.field)
		})
	}
}

// The Trigger, exit and goal events are refused on the field of the request they are about: the
// action or the filter of the Event matcher, and the Trigger's entry settings.
func TestAnEventRefusalNamesTheFieldItIsAbout(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	paid := eventmatcher.Matcher{Action: "paid"}
	unknownTag := propertyEq(t, "tag", "no-such-tag")
	for name, c := range map[string]struct {
		in    automations.CreateInput
		field string
	}{
		"a blank trigger event":                {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: " "}}}, "trigger.selection.action"},
		"an infrastructure trigger":            {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.MessageSent}}}, "trigger.selection.action"},
		"a trigger filter of a tag":            {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: systemevent.ContactTagged, Filter: unknownTag}}}, "trigger.filter.entries[0]"},
		"an exit that is blank":                {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, ExitEvents: []eventmatcher.Matcher{paid, {Action: " "}}}, "exitEvents[1].selection.action"},
		"an exit that is blank after a repeat": {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, ExitEvents: []eventmatcher.Matcher{paid, paid, {Action: " "}}}, "exitEvents[2].selection.action"},
		"an exit filter of a tag":              {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, ExitEvents: []eventmatcher.Matcher{{Action: systemevent.ContactTagged, Filter: unknownTag}}}, "exitEvents[0].filter.entries[0]"},
		"an awaited event an exit ends on":     {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, ExitEvents: []eventmatcher.Matcher{{Action: "refunded"}}, Steps: new(automationstep.Root(awaiting(paid, eventmatcher.Matcher{Action: "refunded"})))}, "steps.steps[0].awaits.matchers[1].selection.action"},
		"an awaited click the goal ends on":    {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, GoalEvent: &eventmatcher.Matcher{Action: systemevent.MessageClicked}, Steps: new(automationstep.Root(emailStep(emailID), waitingFor(emailID, conditiontree.MessageClicked)))}, "steps.steps[1].awaits.engagement"},
		"a goal that is infrastructure":        {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, GoalEvent: &eventmatcher.Matcher{Action: systemevent.EmailDelayed}}, "goalEvent.selection.action"},
		"a goal filter of a tag":               {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, GoalEvent: &eventmatcher.Matcher{Action: systemevent.ContactTagged, Filter: unknownTag}}, "goalEvent.filter.entries[0]"},
		"a cooldown out of its bounds":         {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, Entry: automations.Entry{Policy: "again", CooldownHours: new(0)}}, "trigger.cooldownHours"},
		"an entry policy nobody knows":         {automations.CreateInput{Trigger: automations.EventTrigger{Matcher: paid}, Entry: automations.Entry{Policy: "sometimes"}}, "trigger.entryPolicy"},
	} {
		t.Run(name, func(t *testing.T) {
			c.in.Name = "x"
			// test writes: the Create under test: it refuses the event, naming the field
			_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), c.in)

			fields := refusedFields(t, err)
			assert.Contains(t, fields, c.field)
		})
	}
}

func TestWaitForEventCanAwaitAnOptOutFromAnUnrelatedSource(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	// test writes: the definition under test pairs a conditional exit with an awaited Event.
	_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{
		Name:       "Wait for an opt-out",
		Trigger:    automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "paid"}},
		ExitEvents: []eventmatcher.Matcher{{Action: systemevent.EmailUnsubscribed, CoversAutomationEmail: true}},
		Steps:      new(automationstep.Root(awaiting(eventmatcher.Matcher{Action: systemevent.EmailUnsubscribed}))),
	})
	require.NoError(t, err)
}

// An exit on the clicks of another Channel, or on one link, leaves a click on the email to await.
func TestWaitForEventCanAwaitAClickTheExitsCanMiss(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	for name, exit := range map[string]eventmatcher.Matcher{
		"clicks of another Channel": {Action: systemevent.MessageClicked, Channels: []channels.Channel{channels.SMS}},
		"clicks on one link":        {Action: systemevent.MessageClicked, Filter: propertyEq(t, "url", "https://example.com/pricing")},
	} {
		t.Run(name, func(t *testing.T) {
			// test writes: the definition under test pairs the exit with a wait for a click on the email.
			_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{
				Name:       "Wait for a click",
				Trigger:    automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "paid"}},
				ExitEvents: []eventmatcher.Matcher{exit},
				Steps:      new(automationstep.Root(emailStep(emailID), waitingFor(emailID, conditiontree.MessageClicked))),
			})

			require.NoError(t, err)
		})
	}
}

// awaiting is a Wait for event of the matchers.
func awaiting(matchers ...eventmatcher.Matcher) automationstep.Step {
	return automationstep.New(automationstep.WaitForEvent{
		Name: "purchase", TimeoutSeconds: int(waitTimeout / time.Second), Awaits: automationstep.AwaitedEvent{Matchers: matchers},
		Arrived: automationstep.Root(), TimedOut: automationstep.Root(),
	})
}

func TestAutomationGoalRefusesCustomerImpersonation(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)

	// test writes: create the Automation to assert the rejected goal field path.
	_, err := m.Create(t.Context(), scoped.New(env.DB, fixtures.AcmeID), automations.CreateInput{
		Name:      "Goal selection",
		Trigger:   automations.EventTrigger{Matcher: eventmatcher.Matcher{Kind: "customer", Action: "signup_started"}},
		GoalEvent: &eventmatcher.Matcher{Kind: "customer", Action: systemevent.EmailConfirmed},
	})

	require.ErrorIs(t, err, automations.ErrInvalidGoalEvent)
	fields := refusedFields(t, err)
	assert.Equal(t, []string{"goalEvent.selection.action"}, fields)
}

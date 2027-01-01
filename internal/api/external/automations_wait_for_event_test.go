package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/conditiontree"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// The ids a Wait for event of these tests is written with: the Step, its paths, a Step of its
// arrived path, and a second Wait for event.
const (
	waitForEventID = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c01"
	arrivedPathID  = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c02"
	timedOutPathID = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c03"
	thankedID      = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c04"
	otherWaitID    = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c05"
)

// purchaseWait is a Wait for event named name, with the id given, that waits three days for an
// order or a booked call, as a client writes it.
func purchaseWait(t *testing.T, id, name string) externalapi.WaitForEventStepInput {
	t.Helper()
	step := testhelper.ExternalWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":259200,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}},{"selection":{"kind":"customer","action":"call.booked"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
	step.ID, step.Name = stepID(id), externalapi.StepName(name)
	return step
}

// saveWaitForEvent creates an Automation whose root path holds the Wait for events given, then a
// wait, ended by the exits given.
func saveWaitForEvent(t *testing.T, c *externalapi.Client, exits []externalapi.AutomationExitMatcherInput, waits ...externalapi.WaitForEventStepInput) (*externalapi.AutomationResource, error) {
	t.Helper()
	steps := make([]any, 0, len(waits)+1)
	for i := range waits {
		steps = append(steps, waits[i])
	}
	steps = append(steps, externalapi.WaitStepInput{Seconds: 60})
	// test writes: saving the wait-for-event step through /api is the operation under test: every caller asserts what the save keeps or the refusal it answers
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Waits for a purchase", Trigger: testhelper.ExternalTrigger("signup"), ExitEvents: exits,
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(steps...)),
	}, externalapi.AutomationsCreateParams{}))
}

// editSteps writes the Steps of the Automation's draft, the Wait for events given.
func editSteps(t *testing.T, c *externalapi.Client, a *externalapi.AutomationResource, waits ...externalapi.WaitForEventStepInput) (*externalapi.AutomationResource, error) {
	t.Helper()
	steps := make([]any, len(waits))
	for i := range waits {
		steps[i] = waits[i]
	}
	// test writes: editing the saved Automation through /api is the operation under test: every caller asserts the name the edit keeps or the refusal of a name that is not its own
	return testhelper.ResponseOf(c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(steps...)),
	}, externalapi.AutomationsUpdateParams{AutomationID: a.ID, IfMatch: testhelper.ETag(int64(a.Revision))}))
}

// A Wait for event round-trips through /api as {type: "wait_for_event", name, timeoutSeconds,
// awaits: {kind, matchers, condition}, arrived, timedOut}, its matchers with their filters, its paths
// with their ids and Steps, at the root and in a Split's path.
func TestExternalAutomationKeepsAWaitForEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	written := testhelper.ExternalWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":259200,
		"awaits":{"kind":"event","matchers":[
			{"selection":{"kind":"customer","action":"order.created"},"filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"total","test":{"kind":"number","operator":"gt","value":100}}]}},
			{"selection":{"kind":"customer","action":"call.booked"}}
		],"condition":{"kind":"group","combinator":"or","entries":[
			{"kind":"tag","name":"vip","operator":"has"},
			{"kind":"order","test":{"measure":"count","operator":"atLeast","times":2,"withinDays":30}},
			{"kind":"property","of":{"kind":"trigger"},"key":"plan","test":{"kind":"text","operator":"eq","value":"pro"}}
		]}},
		"arrived":{"steps":[{"type":"apply_tag","tag":"thanked"}]},
		"timedOut":{"steps":[]}}`)
	written.ID, written.Arrived.ID, written.TimedOut.ID = stepID(waitForEventID), stepID(arrivedPathID), stepID(timedOutPathID)
	written.Arrived.Steps[0].OneOf.ApplyTagStepInput.ID = stepID(thankedID)
	nested := externalapi.SplitStepInput{
		Type: externalapi.SplitStepInputTypeSplit,
		Paths: []externalapi.SplitPathInput{
			{Weight: 50, Steps: []externalapi.SplitPathStepInput{{OneOf: externalapi.NewWaitForEventStepInputSplitPathStepInputSum(purchaseWait(t, otherWaitID, "booking"))}}},
			splitPath(50),
		},
	}
	created, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Waits for a purchase", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			written,
			nested,
		)),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.Response.ID})

	require.NoError(t, err)
	steps := got.Response.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitForEventStepAutomationStepSum, externalapi.SplitStepAutomationStepSum}, types)
	waitForEvent := testhelper.JSONOf(t, &steps[0].OneOf.WaitForEventStep)
	want := testhelper.JSONOf(t, &written)
	assert.JSONEq(t, want, waitForEvent)
	inSplit := steps[1].OneOf.SplitStep.Paths[0].Steps
	inSplitTypes := splitPathStepTypes(inSplit)
	require.Equal(t, []externalapi.SplitPathStepSumType{externalapi.WaitForEventStepSplitPathStepSum}, inSplitTypes, "a Wait for event in a Split's path")
	assert.NotEmpty(t, inSplit[0].OneOf.WaitForEventStep.Arrived.ID, "its paths are given ids")
}

// A Wait for event that awaits an action an exit matches with no filter is refused, naming it: the
// exit would end the Enrollment first. With a filtered exit on that action it is accepted, and an
// edit that later adds the unfiltered exit is refused too.
func TestExternalAutomationRefusesAWaitForAnEventAnUnfilteredExitEndsOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	paid := externalapi.EventFilterInput{}
	require.NoError(t, paid.UnmarshalJSON([]byte(`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}}]}`)))

	_, unfiltered := saveWaitForEvent(t, c, []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("order.created")}, purchaseWait(t, waitForEventID, "purchase"))
	filtered, err := saveWaitForEvent(t, c, []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("order.created", paid)}, purchaseWait(t, waitForEventID, "purchase"))
	require.NoError(t, err)
	_, exitAdded := c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{
		ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("call.booked")},
	}, externalapi.AutomationsUpdateParams{AutomationID: filtered.ID, IfMatch: testhelper.ETag(int64(filtered.Revision))})

	detail := refusedNaming(t, unfiltered, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, "order.created")
	detail = refusedNaming(t, exitAdded, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, "call.booked")
}

// A Wait for event's name is its Step's for the Automation's life (ADR 0136): renaming it, giving two
// of them one name, and giving a new one the name a Wait for event of an earlier version had are
// refused, naming the Step.
func TestExternalAutomationRefusesAWaitForEventNameThatIsNotItsOwn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, append(slices.Clone(stepAuthorScopes), apitokens.ScopeAutomationsPublish)...)
	ctx := t.Context()

	_, twice := saveWaitForEvent(t, c, nil, purchaseWait(t, waitForEventID, "purchase"), purchaseWait(t, otherWaitID, "purchase"))
	a, err := saveWaitForEvent(t, c, nil, purchaseWait(t, waitForEventID, "purchase"))
	require.NoError(t, err)
	_, renamed := editSteps(t, c, a, purchaseWait(t, waitForEventID, "order"))
	published, err := c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: a.ID, IfMatch: testhelper.ETag(int64(a.Revision))})
	require.NoError(t, err)
	_, reused := editSteps(t, c, &published.Response, purchaseWait(t, otherWaitID, "purchase"))

	detail := refusedNaming(t, twice, otherWaitID, "wait_for_event")
	assert.Contains(t, detail, waitForEventID)
	detail = refusedNaming(t, renamed, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, `"purchase"`)
	detail = refusedNaming(t, reused, otherWaitID, "wait_for_event")
	assert.Contains(t, detail, waitForEventID)
}

// A Wait for event saved again under its own id keeps its name: an edit of its timeout is accepted.
func TestExternalAutomationKeepsAWaitForEventsNameAcrossEdits(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	a, err := saveWaitForEvent(t, c, nil, purchaseWait(t, waitForEventID, "purchase"))
	require.NoError(t, err)

	shorter := testhelper.ExternalWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
	shorter.ID = stepID(waitForEventID)

	_, err = editSteps(t, c, a, shorter)

	require.NoError(t, err)
}

// What the contract does not admit in a Wait for event is refused with a 400 naming its path: a
// missing timeout, no awaited matcher, and a test of the Enrollment's own message or of an
// HTTP step's response in its Condition, which are a Branch's alone (ADR 0181).
func TestExternalAutomationRefusesAWaitForEventOutsideTheContract(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(step map[string]any)
		path string
	}{
		{"a missing timeout", func(step map[string]any) { delete(step, "timeoutSeconds") }, "/steps/steps/0/timeoutSeconds"},
		{"no awaited matcher", func(step map[string]any) { step["awaits"].(map[string]any)["matchers"] = []any{} }, "/steps/steps/0/awaits/matchers"},
		{"a test of the enrollment's own message", func(step map[string]any) {
			step["awaits"].(map[string]any)["condition"] = testhelper.NestedCondition(t,
				testhelper.JSONOf(t, &externalapi.StepMessageLeafInput{
					Kind: externalapi.StepMessageLeafInputKindStepMessage, Step: externalapi.StepID(uuid.MustParse(thankedID)), Engagement: externalapi.MessageEngagementOpened,
				}))
		}, "/steps/steps/0/awaits/condition/entries/1/entries/1"},
		{"a test of an http step's response", func(step map[string]any) {
			step["awaits"].(map[string]any)["condition"] = testhelper.NestedCondition(t,
				`{"kind":"property","of":{"kind":"http","name":"coupon"},"key":"code","test":{"kind":"text","operator":"eq","value":"X1"}}`)
		}, "/steps/steps/0/awaits/condition/entries/1/entries/1/of"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				tc.edit(body["steps"].(map[string]any)["steps"].([]any)[0].(map[string]any))
			})))

			_, err := saveWaitForEvent(t, edited, nil, purchaseWait(t, waitForEventID, "purchase"))

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
		})
	}
}

// welcomeID is the email Step a Wait for event on an open of its message names.
var welcomeID = automationstep.MustParseID("7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c06")

// openWait is a Wait for event that waits two days for an open of the email welcomeID, with no
// unknown path.
func openWait() externalapi.WaitForEventStepInput {
	path := func(id string) externalapi.AutomationPathInput {
		return externalapi.AutomationPathInput{ID: stepID(id), Steps: []externalapi.AutomationStepInput{}}
	}
	return externalapi.WaitForEventStepInput{
		ID: stepID(waitForEventID), Type: externalapi.WaitForEventStepInputTypeWaitForEvent,
		Name: "welcome_open", TimeoutSeconds: 172800,
		Awaits: externalapi.WaitForEventAwaitsInput{OneOf: externalapi.NewAwaitedMessageInputWaitForEventAwaitsInputSum(externalapi.AwaitedMessageInput{
			Kind: externalapi.AwaitedMessageInputKindMessage, Step: externalapi.StepID(welcomeID), Engagement: externalapi.MessageEngagementOpened,
		})},
		Arrived: path(arrivedPathID), TimedOut: path(timedOutPathID),
	}
}

// saveOpenWait creates an Automation whose root path sends the welcome email, then waits for its
// open as the Wait for event given, ended by the exits given.
func saveOpenWait(t *testing.T, c *externalapi.Client, wait externalapi.WaitForEventStepInput, exits ...externalapi.AutomationExitMatcherInput) (*externalapi.AutomationResource, error) {
	t.Helper()
	welcome := externalapi.EmailStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(welcomeID)), Subject: "Welcome", Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Hi"))}
	// test writes: saving the wait on an open through /api is the operation under test: every caller asserts what the save keeps, or its refusal or Publish's
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Waits for an open", Trigger: testhelper.ExternalTrigger("signup"), ExitEvents: exits,
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(welcome, wait)),
	}, externalapi.AutomationsCreateParams{}))
}

// A Wait for event on an open of a message round-trips through /api as {awaits: {kind: "message",
// step, engagement}} with its unknown path.
func TestExternalAutomationKeepsAWaitForAnOpenWithItsUnknownPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	written := openWait()
	written.Unknown = externalapi.NewOptAutomationPathInput(externalapi.AutomationPathInput{
		ID:    stepID(otherWaitID),
		Steps: testhelper.ExternalPath(externalapi.ApplyTagStepInput{ID: stepID(thankedID), Type: externalapi.ApplyTagStepInputTypeApplyTag, Tag: "untracked"}).Steps,
	})
	created, err := saveOpenWait(t, c, written)
	require.NoError(t, err)

	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})

	require.NoError(t, err)
	steps := got.Response.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.WaitForEventStepAutomationStepSum}, types)
	waitForEvent := testhelper.JSONOf(t, &steps[1].OneOf.WaitForEventStep)
	want := testhelper.JSONOf(t, &written)
	assert.JSONEq(t, want, waitForEvent)
}

// A Wait for event on an open is refused as one on an Event is when an exit matches every open with no
// filter: the exit would end the Enrollment first. An exit on clicks leaves the open to await.
func TestExternalAutomationRefusesAWaitForAnOpenAnUnfilteredExitEndsOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, everyOpen := saveOpenWait(t, c, openWait(), testhelper.ExternalExitMatcher(systemevent.EmailOpened))
	_, everyClick := saveOpenWait(t, c, openWait(), testhelper.ExternalExitMatcher(systemevent.MessageClicked))

	detail := refusedNaming(t, everyOpen, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, systemevent.EmailOpened)
	assert.NoError(t, everyClick)
}

// Publish refuses a Wait for event on an open without its unknown path (400), naming it; the draft
// keeps it.
func TestExternalPublishRefusesAWaitForAnOpenWithoutItsUnknownPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, append(slices.Clone(stepAuthorScopes), apitokens.ScopeAutomationsPublish)...)
	a, err := saveOpenWait(t, c, openWait())
	require.NoError(t, err)

	_, err = c.AutomationsPublish(t.Context(), externalapi.AutomationsPublishParams{AutomationID: a.ID, IfMatch: testhelper.ETag(int64(a.Revision))})

	detail := refusedNaming(t, err, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, "unknown path")
}

// What a Wait for event awaits is checked against the Workspace at save (400), naming the Step: a
// matcher's filter naming a Tag the Workspace does not have, and a Condition testing a Custom field
// it does not have.
func TestExternalAutomationRefusesAWaitForEventNamingWhatTheWorkspaceLacks(t *testing.T) {
	for name, tc := range map[string]struct{ step, named string }{
		"a filter's tag": {`{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
			"awaits":{"kind":"event","matchers":[{"selection":{"kind":"system","action":"contact.tagged"},"filter":{"kind":"group","combinator":"and","entries":[
				{"kind":"property","key":"tag","test":{"kind":"text","operator":"eq","value":"no-such-tag"}}]}}]},
			"arrived":{"steps":[]},"timedOut":{"steps":[]}}`, "no-such-tag"},
		"a condition's custom field": {`{"type":"wait_for_event","name":"purchase","timeoutSeconds":60,
			"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}],"condition":{"kind":"group","combinator":"and","entries":[
				{"kind":"customField","key":"no_such_field","test":{"kind":"presence","operator":"set"}}]}},
			"arrived":{"steps":[]},"timedOut":{"steps":[]}}`, "no_such_field"},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, stepAuthorScopes...)

			wait := testhelper.ExternalWaitForEvent(t, tc.step)
			wait.ID = stepID(waitForEventID)

			_, err := saveWaitForEvent(t, c, nil, wait)

			detail := refusedNaming(t, err, waitForEventID, "wait_for_event")
			assert.Contains(t, detail, tc.named)
		})
	}
}

func TestExternalAutomationKeepsAnAwaitedListTestAfterARefusedEdit(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	purchase := purchaseWait(t, waitForEventID, "purchase")
	var listHoldsY externalapi.EventPropertyTestInput
	require.NoError(t, listHoldsY.UnmarshalJSON([]byte(`{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}]}}`)))
	review := func(source string) externalapi.WaitForEventStepInput {
		leaf := testhelper.JSONOf(t, &externalapi.WaitForEventPropertyLeafInput{
			Kind: externalapi.WaitForEventPropertyLeafInputKindProperty,
			Of: externalapi.WaitForEventPropertySourceInput{OneOf: externalapi.NewAwaitedSourceInputWaitForEventPropertySourceInputSum(externalapi.AwaitedSourceInput{
				Kind: externalapi.AwaitedSourceInputKindAwaited, Name: externalapi.StepName(source),
			})},
			Key: "products", Test: listHoldsY,
		})
		step := testhelper.ExternalWaitForEvent(t, `{"type":"wait_for_event","name":"review","timeoutSeconds":259200,
			"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"review.posted"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
		step.ID, step.Arrived.ID, step.TimedOut.ID = stepID(otherWaitID), stepID(arrivedPathID), stepID(timedOutPathID)
		step.Awaits.OneOf.AwaitedEventInput.Condition = externalapi.NewOptWaitForEventConditionInput(
			testhelper.ConditionInput[externalapi.WaitForEventConditionInput](t, testhelper.GroupOf(t, conditiontree.And, leaf)))
		return step
	}
	created, err := saveWaitForEvent(t, c, nil, purchase, review("purchase"))
	require.NoError(t, err)

	_, err = editSteps(t, c, created, purchase, review("review"))

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/steps/steps/1/awaits/condition/entries/0/of/name")
	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})
	require.NoError(t, err)
	kept := review("purchase")
	want := testhelper.JSONOf(t, &kept)
	stored := testhelper.JSONOf(t, &got.Response.Draft.Value.Steps.Steps[1].OneOf.WaitForEventStep)
	assert.JSONEq(t, want, stored)
}

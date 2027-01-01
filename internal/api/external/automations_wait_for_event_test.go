package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/samber/lo"

	"github.com/getsphericon/sphericon/ent/automation"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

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

// editSteps writes the Steps of the draft of the fixture Automation id, at its first revision.
func editSteps(t *testing.T, c *externalapi.Client, id int64, waits ...externalapi.WaitForEventStepInput) error {
	t.Helper()
	steps := make([]any, len(waits))
	for i := range waits {
		steps[i] = waits[i]
	}
	// test writes: editing the Automation through /api is the operation under test: every caller asserts the name the edit keeps or the refusal of a name that is not its own
	_, err := c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(steps...)),
	}, externalapi.AutomationsUpdateParams{AutomationID: entityIDString(id), IfMatch: testhelper.ETag(1)})
	return err
}

// The Wait for event of the fixture Enrolling purchase Automation, named purchase.
const enrollingPurchaseWaitID = "94730000-0000-4000-8000-000000000021"

// purchaseAuthor edits the Automations of the fixtures' enrolling Workspace.
func purchaseAuthor(t *testing.T, env *testhelper.TestEnv) *externalapi.Client {
	t.Helper()
	return env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.EnrollingID, apitokens.ScopeAutomationsWrite))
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
	steps := created.Response.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitForEventStepAutomationStepSum, externalapi.SplitStepAutomationStepSum}, types)
	waitForEvent := testhelper.JSONOf(t, &steps[0].OneOf.WaitForEventStep)
	want := testhelper.JSONOf(t, &written)
	assert.JSONEq(t, want, waitForEvent)
	inSplit := steps[1].OneOf.SplitStep.Paths[0].Steps
	inSplitTypes := splitPathStepTypes(inSplit)
	require.Equal(t, []externalapi.SplitPathStepSumType{externalapi.WaitForEventStepSplitPathStepSum}, inSplitTypes, "a Wait for event in a Split's path")
	assert.NotEmpty(t, inSplit[0].OneOf.WaitForEventStep.Arrived.ID, "its paths are given ids")
	assertStoredAutomation(t, env, &created.Response, "Waits for a purchase")
}

// A Wait for event that awaits an action an exit matches with no filter is refused, naming it: the
// exit would end the Enrollment first.
func TestExternalAutomationRefusesAWaitForAnEventAnUnfilteredExitEndsOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	exits := []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("order.created")}

	_, err := saveWaitForEvent(t, c, exits, purchaseWait(t, waitForEventID, "purchase"))

	detail := refusedNaming(t, err, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, "order.created")
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Waits for a purchase")
}

func TestExternalAutomationTakesAWaitForAnEventAFilteredExitEndsOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	paid := externalapi.EventFilterInput{}
	require.NoError(t, paid.UnmarshalJSON([]byte(`{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"status","test":{"kind":"text","operator":"eq","value":"paid"}}]}`)))
	exits := []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("order.created", paid)}

	created, err := saveWaitForEvent(t, c, exits, purchaseWait(t, waitForEventID, "purchase"))

	require.NoError(t, err)
	assertStoredAutomation(t, env, created, "Waits for a purchase")
}

// An edit that adds an unfiltered exit on the awaited action is refused too.
func TestExternalAutomationRefusesAnExitAddedOnTheAwaitedEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := purchaseAuthor(t, env)
	form := &externalapi.UpdateAutomationInput{ExitEvents: []externalapi.AutomationExitMatcherInput{testhelper.ExternalExitMatcher("order.created")}}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationEnrollingPurchaseID), IfMatch: testhelper.ETag(1)}

	_, err := c.AutomationsUpdate(t.Context(), form, params)

	detail := refusedNaming(t, err, enrollingPurchaseWaitID, "wait_for_event")
	assert.Contains(t, detail, "order.created")
	assertNoDraft(t, env, fixtures.AutomationEnrollingPurchaseID)
}

// A Wait for event's name is its Step's for the Automation's life (ADR 0136): two of them with one
// name are refused, naming both.
func TestExternalAutomationRefusesTwoWaitForEventsOfOneName(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, err := saveWaitForEvent(t, c, nil, purchaseWait(t, waitForEventID, "purchase"), purchaseWait(t, otherWaitID, "purchase"))

	detail := refusedNaming(t, err, otherWaitID, "wait_for_event")
	assert.Contains(t, detail, waitForEventID)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Waits for a purchase")
}

// A Wait for event's name is its Step's for the Automation's life (ADR 0161): renaming it is refused,
// of an Automation that was never published as of a live one.
func TestExternalAutomationRefusesRenamingAWaitForEvent(t *testing.T) {
	for name, tc := range map[string]struct {
		workspaceID, automationID int64
		stepID, held              string
	}{
		"published": {fixtures.EnrollingID, fixtures.AutomationEnrollingPurchaseID, enrollingPurchaseWaitID, `"purchase"`},
		"never published": {fixtures.OrScenariosID, fixtures.AutomationWaitsForOpenDraftID,
			"5a0f6d2e-8b1c-4e3a-9f7d-00000000000a", `"welcome_open"`},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalWithToken(t, env.ScopedBearerFor(t, tc.workspaceID, apitokens.ScopeAutomationsWrite))
			before := storedSteps(t, env, tc.automationID)

			err := editSteps(t, c, tc.automationID, purchaseWait(t, tc.stepID, "order"))

			detail := refusedNaming(t, err, tc.stepID, "wait_for_event")
			assert.Contains(t, detail, tc.held)
			after := storedSteps(t, env, tc.automationID)
			assert.Equal(t, before, after)
		})
	}
}

// A new Wait for event takes no name a Wait for event of a published version held.
func TestExternalAutomationRefusesANewStepTheNameAPublishedWaitForEventHolds(t *testing.T) {
	env := testhelper.Setup(t)
	c := purchaseAuthor(t, env)

	err := editSteps(t, c, fixtures.AutomationEnrollingPurchaseID, purchaseWait(t, otherWaitID, "purchase"))

	detail := refusedNaming(t, err, otherWaitID, "wait_for_event")
	assert.Contains(t, detail, enrollingPurchaseWaitID)
	assertNoDraft(t, env, fixtures.AutomationEnrollingPurchaseID)
}

// A Wait for event saved again under its own id keeps its name: an edit of its timeout is accepted.
func TestExternalAutomationKeepsAWaitForEventsNameAcrossEdits(t *testing.T) {
	env := testhelper.Setup(t)
	c := purchaseAuthor(t, env)
	shorter := purchaseWait(t, enrollingPurchaseWaitID, "purchase")
	shorter.TimeoutSeconds = 60

	err := editSteps(t, c, fixtures.AutomationEnrollingPurchaseID, shorter)

	require.NoError(t, err)
	stored := env.Unscoped.Automation.Query().Where(automation.ID(fixtures.AutomationEnrollingPurchaseID)).WithLiveAndDraftVersions().OnlyX(t.Context())
	draft := stored.DraftVersion()
	require.NotNil(t, draft)
	step, found := lo.Find(draft.Steps.Steps, func(st automationstep.Step) bool { return st.ID.String() == enrollingPurchaseWaitID })
	require.True(t, found)
	wait, ok := step.Payload.(automationstep.WaitForEvent)
	require.True(t, ok)
	assert.Equal(t, 60, wait.TimeoutSeconds)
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
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Waits for a purchase")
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
	steps := created.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.WaitForEventStepAutomationStepSum}, types)
	waitForEvent := testhelper.JSONOf(t, &steps[1].OneOf.WaitForEventStep)
	want := testhelper.JSONOf(t, &written)
	assert.JSONEq(t, want, waitForEvent)
	assertStoredAutomation(t, env, created, "Waits for an open")
}

// A Wait for event on an open is refused as one on an Event is when an exit matches every open with no
// filter: the exit would end the Enrollment first.
func TestExternalAutomationRefusesAWaitForAnOpenAnUnfilteredExitEndsOn(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, err := saveOpenWait(t, c, openWait(), testhelper.ExternalExitMatcher(systemevent.EmailOpened))

	detail := refusedNaming(t, err, waitForEventID, "wait_for_event")
	assert.Contains(t, detail, systemevent.EmailOpened)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Waits for an open")
}

// An exit on clicks leaves the open to await.
func TestExternalAutomationTakesAWaitForAnOpenBesideAnExitOnClicks(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	created, err := saveOpenWait(t, c, openWait(), testhelper.ExternalExitMatcher(systemevent.MessageClicked))

	require.NoError(t, err)
	assertStoredAutomation(t, env, created, "Waits for an open")
}

// Publish refuses a Wait for event on an open without its unknown path (400), naming it; the draft
// keeps it.
func TestExternalPublishRefusesAWaitForAnOpenWithoutItsUnknownPath(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationOpenWaitUntrackedID), IfMatch: testhelper.ETag(1)}

	_, err := c.AutomationsPublish(t.Context(), params)

	detail := refusedNaming(t, err, "5a0f6d2e-8b1c-4e3a-9f7d-00000000000a", "wait_for_event")
	assert.Contains(t, detail, "unknown path")
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationOpenWaitUntrackedID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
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
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Waits for a purchase")
		})
	}
}

// reviewWait is a Wait for event named review whose Condition tests the list products of what the
// Wait for event source awaited.
func reviewWait(t *testing.T, source string) externalapi.WaitForEventStepInput {
	t.Helper()
	var listHoldsY externalapi.EventPropertyTestInput
	require.NoError(t, listHoldsY.UnmarshalJSON([]byte(`{"kind":"list","filter":{"kind":"group","combinator":"and","entries":[{"kind":"property","key":"sku","test":{"kind":"text","operator":"eq","value":"Y"}}]}}`)))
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

// A list test of what an earlier Wait for event awaited is kept as written.
func TestExternalAutomationKeepsAnAwaitedListTest(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	review := reviewWait(t, "purchase")

	created, err := saveWaitForEvent(t, c, nil, purchaseWait(t, waitForEventID, "purchase"), review)

	require.NoError(t, err)
	want := testhelper.JSONOf(t, &review)
	kept := testhelper.JSONOf(t, &created.Draft.Value.Steps.Steps[1].OneOf.WaitForEventStep)
	assert.JSONEq(t, want, kept)
	assertStoredAutomation(t, env, created, "Waits for a purchase")
}

// A Wait for event cannot test what it awaits itself, and the refused edit stores nothing.
func TestExternalAutomationRefusesAWaitTestingItsOwnAwaitedEvent(t *testing.T) {
	env := testhelper.Setup(t)
	c := purchaseAuthor(t, env)

	err := editSteps(t, c, fixtures.AutomationEnrollingPurchaseID, purchaseWait(t, enrollingPurchaseWaitID, "purchase"), reviewWait(t, "review"))

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/steps/steps/1/awaits/condition/entries/0/of/name")
	assertNoDraft(t, env, fixtures.AutomationEnrollingPurchaseID)
}

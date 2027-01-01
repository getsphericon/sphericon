package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"
	"uuid"

	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The id a Wait until of these tests is written with.
const waitUntilID = "6c1f3a2e-8d4b-4e5f-9a7c-1b2d3e4f5a01"

// stepID is the id a client writes a Step or a path with.
func stepID(id string) externalapi.OptStepID {
	return externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(id)))
}

// nextWorkdayAtNine is "the next weekday at 9:00" as a client writes it (ADR 0126).
func nextWorkdayAtNine(t *testing.T) externalapi.WaitUntilStepInput {
	t.Helper()
	step := testhelper.ExternalWaitUntil(t, `{"type":"wait_until","until":{"form":"time_of_day","localTime":"09:00","weekdays":["monday","tuesday","wednesday","thursday","friday"]}}`)
	step.ID = stepID(waitUntilID)
	return step
}

// saveWaitUntil creates an Automation whose root path holds the Wait until given, then
// an email, through the client c.
func saveWaitUntil(t *testing.T, c *externalapi.Client, step externalapi.WaitUntilStepInput) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the wait-until step through /api is the operation under test: every caller asserts the refusal of what the contract does not allow
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Mornings", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			step,
			externalapi.EmailStepInput{Subject: "Good morning", Doc: testhelper.ExternalBlocks(t, testhelper.ParagraphBlocks("Good morning"))},
		)),
	}, externalapi.AutomationsCreateParams{}))
}

// A Wait until round-trips through /api as {type: "wait_until", until: {form, localTime,
// weekdays}}, at the root and in a fork's path, and one written without weekdays reads back as
// every day, with none.
func TestExternalAutomationKeepsAWaitUntil(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	everyDay := `{"type":"split","paths":[{"weight":50,"steps":[{"type":"wait_until","until":{"form":"time_of_day","localTime":"18:30"}}]},{"weight":50,"steps":[]}]}`
	written := nextWorkdayAtNine(t)
	created, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Mornings", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			written,
			testhelper.ExternalSplit(t, everyDay),
		)),
	}, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	steps := created.Response.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitUntilStepAutomationStepSum, externalapi.SplitStepAutomationStepSum}, types)
	waitUntil := testhelper.JSONOf(t, &steps[0].OneOf.WaitUntilStep)
	want := testhelper.JSONOf(t, &written)
	assert.JSONEq(t, want, waitUntil)
	nested := steps[1].OneOf.SplitStep.Paths[0].Steps
	nestedTypes := splitPathStepTypes(nested)
	require.Equal(t, []externalapi.SplitPathStepSumType{externalapi.WaitUntilStepSplitPathStepSum}, nestedTypes, "a Wait until in a Split's path")
	nestedUntil := testhelper.JSONOf(t, &nested[0].OneOf.WaitUntilStep.Until)
	assert.JSONEq(t, `{"form":"time_of_day","localTime":"18:30","weekdays":[]}`, nestedUntil)
	assertStoredAutomation(t, env, &created.Response, "Mornings")
}

// A repeated weekday is refused by the save (400), naming the Step.
func TestExternalAutomationRefusesAWaitUntilWithARepeatedWeekday(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	repeated := testhelper.ExternalWaitUntil(t, `{"type":"wait_until","until":{"form":"time_of_day","localTime":"09:00","weekdays":["monday","monday"]}}`)
	repeated.ID = stepID(waitUntilID)

	_, err := saveWaitUntil(t, c, repeated)

	detail := refusedNaming(t, err, waitUntilID, "wait_until")
	assert.Contains(t, detail, "repeated weekday")
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Mornings")
}

// What the contract does not admit in a Wait until is refused with a 400 naming its path (ADR
// 0148): a field its form does not hold and a day that is no weekday.
func TestExternalAutomationRefusesAWaitUntilOutsideTheContract(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(until map[string]any)
		path string
	}{
		{"an unknown field", func(until map[string]any) { until["offsetDays"] = 3 }, "/steps/steps/0/until/offsetDays"},
		{"a day that is no weekday", func(until map[string]any) { until["weekdays"] = []any{"funday"} }, "/steps/steps/0/until/weekdays/0"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				step := body["steps"].(map[string]any)["steps"].([]any)[0].(map[string]any)
				tc.edit(step["until"].(map[string]any))
			})))

			_, err := saveWaitUntil(t, edited, nextWorkdayAtNine(t))

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Mornings")
		})
	}
}

package external_test

import (
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// threeDaysBeforeTrialEnds is "3 days before trial_ends_at, at 10:00" as a client writes it (ADR
// 0126): the date Trigger's model beside the form.
func threeDaysBeforeTrialEnds(t *testing.T) externalapi.WaitUntilStepInput {
	t.Helper()
	step := testhelper.ExternalWaitUntil(t, `{"type":"wait_until","until":{"form":"date","field":{"kind":"customField","key":"trial_ends_at"},"recurrence":"once","offsetDays":-3,"localTime":"10:00"}}`)
	step.ID = stepID(waitUntilID)
	return step
}

// A Wait until on a date round-trips through /api as {form: "date", field, recurrence, offsetDays,
// localTime}, the field a typed reference: a Custom field by its key, or the birthday.
func TestExternalAutomationKeepsAWaitUntilOnADate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	nextBirthday := `{"type":"split","paths":[{"weight":50,"steps":[{"type":"wait_until","until":{"form":"date","field":{"kind":"birthday"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}}]},{"weight":50,"steps":[]}]}`
	written := threeDaysBeforeTrialEnds(t)
	created, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Trial ending", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			written,
			testhelper.ExternalSplit(t, nextBirthday),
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
	require.Equal(t, []externalapi.SplitPathStepSumType{externalapi.WaitUntilStepSplitPathStepSum}, nestedTypes)
	nestedUntil := testhelper.JSONOf(t, &nested[0].OneOf.WaitUntilStep.Until)
	assert.JSONEq(t, `{"form":"date","field":{"kind":"birthday"},"recurrence":"yearly","offsetDays":0,"localTime":"10:00"}`, nestedUntil)
	assertStoredAutomation(t, env, &created.Response, "Trial ending")
}

// The date form is refused at save as a date Trigger is (400, naming the Step): a Custom field of
// another type than datetime.
func TestExternalAutomationRefusesAWaitUntilOnADateItCannotReach(t *testing.T) {
	for _, tc := range []struct {
		name       string
		field      externalapi.DateFieldInput
		recurrence externalapi.DateRecurrence
		want       string
	}{
		{"a Custom field that is not datetime", externalapi.DateFieldInput{OneOf: externalapi.NewCustomFieldDateFieldInputDateFieldInputSum(externalapi.CustomFieldDateFieldInput{
			Kind: externalapi.CustomFieldDateFieldInputKindCustomField, Key: "plan",
		})}, externalapi.DateRecurrenceOnce, "not a datetime"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, stepAuthorScopes...)
			step := threeDaysBeforeTrialEnds(t)
			date := &step.Until.OneOf.WaitUntilDateInput
			date.Field, date.Recurrence, date.OffsetDays = tc.field, tc.recurrence, 0

			_, err := saveWaitUntil(t, c, step)

			detail := refusedNaming(t, err, waitUntilID, "wait_until")
			assert.Contains(t, detail, tc.want)
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Mornings")
		})
	}
}

// What the contract does not admit in the date form is refused with a 400 naming its path (ADR
// 0148): a field of no known kind and a field the form does not hold.
func TestExternalAutomationRefusesAWaitUntilOnADateOutsideTheContract(t *testing.T) {
	for _, tc := range []struct {
		name string
		edit func(until map[string]any)
		path string
	}{
		{"a field of no known kind", func(until map[string]any) { until["field"] = map[string]any{"kind": "anniversary"} }, "/steps/steps/0/until/field"},
		{"a field the form does not hold", func(until map[string]any) { until["weekdays"] = []any{"monday"} }, "/steps/steps/0/until/weekdays"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			env := testhelper.Setup(t)
			edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
				step := body["steps"].(map[string]any)["steps"].([]any)[0].(map[string]any)
				tc.edit(step["until"].(map[string]any))
			})))

			_, err := saveWaitUntil(t, edited, threeDaysBeforeTrialEnds(t))

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Equal(t, []string{tc.path}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
			assertNoAutomationNamed(t, env, fixtures.AcmeID, "Mornings")
		})
	}
}

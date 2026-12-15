package automations_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/orchestration/automations"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/validation"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
	"github.com/getsphericon/sphericon/internal/vocabulary/eventmatcher"
)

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
			_, err := m.Create(t.Context(), env.DB.Scoped(fixtures.AcmeID), automations.CreateInput{
				Name: "x", Trigger: automations.EventTrigger{Matcher: eventmatcher.Matcher{Action: "y"}}, Steps: steps(c.step),
			})

			require.ErrorIs(t, err, automations.ErrInvalidStep)
			refused, ok := errors.AsType[*validation.FieldsError](err)
			require.True(t, ok)
			assert.Contains(t, refused.Messages(), c.field)
		})
	}
}

// An Enroll step names its Automation: a refusal of the one it names is on that field.
func TestAnEnrollRefusalNamesTheAutomationField(t *testing.T) {
	env := testhelper.Setup(t)
	m := testhelper.Module[*automations.Module](env)
	source := int64(fixtures.AutomationEnrollSourceID)

	_, err := m.Update(t.Context(), env.DB.Scoped(fixtures.EnrollStepID), source, automations.UpdateInput{Steps: enrollingIn(source)})

	require.ErrorIs(t, err, automations.ErrInvalidStep)
	refused, ok := errors.AsType[*validation.FieldsError](err)
	require.True(t, ok)
	assert.Contains(t, refused.Messages(), "steps.steps[0].automationId")
}

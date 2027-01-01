package external_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// The ids a Split of these tests is written with: the Split, its paths and a Step of one.
const (
	splitID     = "2b7c9e2f-7d3b-4b66-9f8a-4d2e3c5b6f01"
	variantID   = "2b7c9e2f-7d3b-4b66-9f8a-4d2e3c5b6f02"
	holdoutID   = "2b7c9e2f-7d3b-4b66-9f8a-4d2e3c5b6f03"
	variantStep = "2b7c9e2f-7d3b-4b66-9f8a-4d2e3c5b6f04"
)

// saveSplit creates an Automation whose root path holds the Split given, then a wait.
func saveSplit(t *testing.T, c *externalapi.Client, split externalapi.SplitStepInput) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the split step through /api is the operation under test: every caller asserts the tree it keeps or the refusal of the bounds and weights
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Splits", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			split,
			externalapi.WaitStepInput{Seconds: 60},
		)),
	}, externalapi.AutomationsCreateParams{}))
}

// A Split is kept as written (ADR 0124): its paths in order with their ids, weights and Steps, a
// holdout with none, and a Branch and a Split nested in its paths; the Step after it stays after it.
func TestExternalAutomationKeepsASplitsTree(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	written := testhelper.ExternalSplit(t, `{"type":"split","paths":[
		{"weight":40,"steps":[
			{"type":"apply_tag","tag":"variant"},
			{"type":"branch","paths":[{"condition":{"kind":"group","combinator":"and","entries":[{"kind":"tag","name":"vip","operator":"has"}]},"steps":[
				{"type":"split","paths":[{"weight":1,"steps":[]},{"weight":99,"steps":[]}]}]}],"otherwise":{"steps":[]}},
			{"type":"split","paths":[{"weight":50,"steps":[{"type":"wait","seconds":5}]},{"weight":50,"steps":[]}]}
		]},
		{"weight":60,"steps":[]}]}`)
	written.ID, written.Paths[0].ID, written.Paths[1].ID = stepID(splitID), stepID(variantID), stepID(holdoutID)
	written.Paths[0].Steps[0].OneOf.ApplyTagStepInput.ID = stepID(variantStep)

	// The answer is the Automation read back from storage.
	created, err := saveSplit(t, c, written)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.SplitStepAutomationStepSum, externalapi.WaitStepAutomationStepSum}, types)
	s := steps[0].OneOf.SplitStep
	assert.Equal(t, splitID, uuid.UUID(s.ID).String())
	pathIDs := lo.Map(s.Paths, func(p externalapi.SplitPath, _ int) string { return uuid.UUID(p.ID).String() })
	require.Equal(t, []string{variantID, holdoutID}, pathIDs)
	assert.EqualValues(t, 40, s.Paths[0].Weight)
	assert.EqualValues(t, 60, s.Paths[1].Weight)
	assert.Empty(t, s.Paths[1].Steps, "the holdout holds no Step")
	variant := s.Paths[0].Steps
	variantTypes := splitPathStepTypes(variant)
	require.Equal(t, []externalapi.SplitPathStepSumType{externalapi.ApplyTagStepSplitPathStepSum, externalapi.BranchStepSplitPathStepSum, externalapi.SplitStepSplitPathStepSum}, variantTypes)
	assert.Equal(t, variantStep, uuid.UUID(variant[0].OneOf.ApplyTagStep.ID).String())
	inBranch := variant[1].OneOf.BranchStep.Paths[0].Steps
	inBranchTypes := pathStepTypes(inBranch)
	require.Equal(t, []externalapi.PathStepSumType{externalapi.SplitStepPathStepSum}, inBranchTypes, "a Split nested in a Branch's path")
	assert.EqualValues(t, 99, inBranch[0].OneOf.SplitStep.Paths[1].Weight)
	nested := variant[2].OneOf.SplitStep
	assert.NotEmpty(t, nested.ID, "a nested Split is given an id")
	assert.NotEmpty(t, nested.Paths[0].ID, "a nested path is given an id")
	nestedTypes := splitPathStepTypes(nested.Paths[0].Steps)
	assert.Equal(t, []externalapi.SplitPathStepSumType{externalapi.WaitStepSplitPathStepSum}, nestedTypes)
	assertStoredAutomation(t, env, created, "Splits")
}

// splitPath is a path of a Split of weight, with no Steps.
func splitPath(weight int32) externalapi.SplitPathInput {
	return externalapi.SplitPathInput{Weight: weight, Steps: []externalapi.SplitPathStepInput{}}
}

// splitOf is the Split splitID of the paths.
func splitOf(paths ...externalapi.SplitPathInput) externalapi.SplitStepInput {
	return externalapi.SplitStepInput{ID: stepID(splitID), Type: externalapi.SplitStepInputTypeSplit, Paths: paths}
}

// A Split outside a bound of the contract is refused (400), naming the property.
func TestExternalAutomationRefusesASplitOutsideTheContractsBounds(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, err := saveSplit(t, c, splitOf(splitPath(100), splitPath(0)))

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/steps/steps/0/paths/1/weight")
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Splits")
}

// A Split saved without a Conversion window reads back 7 days.
func TestExternalAutomationDefaultsASplitsConversionWindow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	split := splitOf(splitPath(50), splitPath(50))

	created, err := saveSplit(t, c, split)

	require.NoError(t, err)
	assert.Equal(t, externalapi.NewOptInt32(7).Value, created.Draft.Value.Steps.Steps[0].OneOf.SplitStep.ConversionWindowDays)
	assertStoredAutomation(t, env, created, "Splits")
}

// An edit of the Automation keeps the window it is saved with, like the weights.
func TestExternalAutomationEditKeepsASplitsConversionWindow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	windowed := splitOf(splitPath(50), splitPath(50))
	windowed.ConversionWindowDays = externalapi.NewOptInt32(14)
	form := &externalapi.UpdateAutomationInput{Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(windowed))}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(1)}

	updated, err := c.AutomationsUpdate(t.Context(), form, params)

	require.NoError(t, err)
	assert.Equal(t, int32(14), updated.Response.Draft.Value.Steps.Steps[0].OneOf.SplitStep.ConversionWindowDays)
	assertStoredAutomation(t, env, &updated.Response, fixtures.AutomationWinBackName)
}

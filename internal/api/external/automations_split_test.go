package external_test

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
	"uuid"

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

// saveSplit creates an Automation whose root path holds the Split written as doc, then a wait.
func saveSplit(t *testing.T, c *externalapi.Client, doc string) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the split step through /api is the operation under test: every caller asserts the tree it keeps or the refusal of the bounds and weights
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Splits", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			testhelper.ExternalSplit(t, doc),
			externalapi.WaitStepInput{Seconds: 60},
		)),
	}, externalapi.AutomationsCreateParams{}))
}

// A Split is kept as written (ADR 0124): its paths in order with their ids, weights and Steps, a
// holdout with none, and a Branch and a Split nested in its paths; the Step after it stays after it.
func TestExternalAutomationKeepsASplitsTree(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	created, err := saveSplit(t, c, `{"id":"`+splitID+`","type":"split","paths":[
		{"id":"`+variantID+`","weight":40,"steps":[
			{"id":"`+variantStep+`","type":"apply_tag","tag":"variant"},
			{"type":"branch","paths":[{"condition":`+vipCondition+`,"steps":[
				{"type":"split","paths":[{"weight":1,"steps":[]},{"weight":99,"steps":[]}]}]}],"otherwise":{"steps":[]}},
			{"type":"split","paths":[{"weight":50,"steps":[{"type":"wait","seconds":5}]},{"weight":50,"steps":[]}]}
		]},
		{"id":"`+holdoutID+`","weight":60,"steps":[]}]}`)
	require.NoError(t, err)
	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationId: created.ID})
	require.NoError(t, err)

	steps := got.Response.Draft.Value.Steps.Steps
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
}

// splitPath is a path of a Split of weight, with no Steps.
func splitPath(weight int) string { return fmt.Sprintf(`{"weight":%d,"steps":[]}`, weight) }

// A Split's weights sum to 100: any other sum is refused, naming the Split.
func TestExternalAutomationRefusesASplitsWeights(t *testing.T) {
	cases := map[string]string{
		"summing to 99":  splitPath(50) + "," + splitPath(49),
		"summing to 101": splitPath(50) + "," + splitPath(51),
	}
	for name, paths := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, stepAuthorScopes...)

			_, err := saveSplit(t, c, `{"id":"`+splitID+`","type":"split","paths":[`+paths+`]}`)

			refusedNaming(t, err, splitID, "split")
		})
	}
}

// A Split has two to ten paths, each of a weight of at least 1, bounds of the contract: outside
// them the request is refused (400), naming the property.
func TestExternalAutomationRefusesASplitOutsideTheContractsBounds(t *testing.T) {
	cases := map[string]struct{ paths, property string }{
		"a weight of 0":    {splitPath(100) + "," + splitPath(0), "/steps/steps/0/paths/1/weight"},
		"a negative share": {splitPath(101) + "," + splitPath(-1), "/steps/steps/0/paths/1/weight"},
		"a single path":    {splitPath(100), "/steps/steps/0/paths"},
		"eleven paths":     {strings.Repeat(splitPath(9)+",", 10) + splitPath(10), "/steps/steps/0/paths"},
	}
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			api := env.ExternalScoped(t, stepAuthorScopes...)

			_, err := saveSplit(t, api, `{"id":"`+splitID+`","type":"split","paths":[`+c.paths+`]}`)

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), c.property)
		})
	}
}

// Ten paths whose weights sum to 100 are a Split the save keeps.
func TestExternalAutomationKeepsASplitOfTenPaths(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	ten := strings.Repeat(`{"weight":10,"steps":[]},`, 9) + `{"weight":10,"steps":[]}`

	_, err := saveSplit(t, c, `{"type":"split","paths":[`+ten+`]}`)

	require.NoError(t, err)
}

// A Split's Conversion window is 1 to 30 days (ADR 0192): 1 and 30 are kept as written.
func TestExternalAutomationKeepsASplitsConversionWindowWithinItsBounds(t *testing.T) {
	for _, days := range []int{1, 30} {
		t.Run(fmt.Sprintf("%d days", days), func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, stepAuthorScopes...)

			created, err := saveSplit(t, c, fmt.Sprintf(`{"type":"split","conversionWindowDays":%d,"paths":[%s,%s]}`, days, splitPath(50), splitPath(50)))

			require.NoError(t, err)
			assert.EqualValues(t, days, created.Draft.Value.Steps.Steps[0].OneOf.SplitStep.ConversionWindowDays)
		})
	}
}

// A Conversion window outside 1 to 30 days is refused (400), naming the property.
func TestExternalAutomationRefusesASplitsConversionWindowOutsideItsBounds(t *testing.T) {
	for _, days := range []int{0, 31, -1, 365} {
		t.Run(fmt.Sprintf("%d days", days), func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, stepAuthorScopes...)

			_, err := saveSplit(t, c, fmt.Sprintf(`{"type":"split","conversionWindowDays":%d,"paths":[%s,%s]}`, days, splitPath(50), splitPath(50)))

			refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
			assert.Contains(t, testhelper.FieldDetails(refused.Errors), "/steps/steps/0/conversionWindowDays")
		})
	}
}

// A Split saved without a Conversion window reads back 7 days, and a new version of the Automation
// keeps the window it is saved with, like the weights.
func TestExternalAutomationDefaultsAndVersionsASplitsConversionWindow(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	two := splitPath(50) + "," + splitPath(50)

	created, err := saveSplit(t, c, `{"id":"`+splitID+`","type":"split","paths":[`+two+`]}`)
	require.NoError(t, err)
	omitted := created.Draft.Value.Steps.Steps[0].OneOf.SplitStep.ConversionWindowDays
	updated, err := c.AutomationsUpdate(t.Context(), &externalapi.UpdateAutomationInput{
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			testhelper.ExternalSplit(t, `{"id":"`+splitID+`","type":"split","conversionWindowDays":14,"paths":[`+two+`]}`),
			externalapi.WaitStepInput{Seconds: 60},
		)),
	}, externalapi.AutomationsUpdateParams{AutomationId: created.ID, IfMatch: testhelper.ETag(int64(created.Revision))})
	require.NoError(t, err)

	assert.EqualValues(t, 7, omitted)
	assert.EqualValues(t, 14, updated.Response.Draft.Value.Steps.Steps[0].OneOf.SplitStep.ConversionWindowDays)
}

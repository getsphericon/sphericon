package external_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/internal/fixtures"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An End is a Step of its own with no fields but its id (ADR 0124): a version that ends its path
// with one keeps it through a save and a read.
func TestExternalAutomationKeepsAnEndThatFinishesItsPath(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, stepAuthorScopes...)

	created, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Ends", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			externalapi.WaitStepInput{Seconds: 60},
			externalapi.EndStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(keptStepID))},
		)),
	}, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	steps := created.Response.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.WaitStepAutomationStepSum, externalapi.EndStepAutomationStepSum}, types)
	assert.EqualValues(t, keptStepID, steps[1].OneOf.EndStep.ID)
	assertStoredAutomation(t, env, &created.Response, "Ends")
}

// An End finishes its path, so a Step after it in the same path refuses the save, naming that
// Step by its id and kind.
func TestExternalAutomationRefusesAStepAfterAnEnd(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)

	_, err := c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "After the end", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(
			externalapi.EndStepInput{},
			externalapi.WaitStepInput{ID: externalapi.NewOptStepID(externalapi.StepID(keptStepID)), Seconds: 60},
		)),
	}, externalapi.AutomationsCreateParams{})

	refused := testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	detail := refused.Detail.Or("")
	assert.Contains(t, detail, keptStepID.String())
	assert.Contains(t, detail, "wait")
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "After the end")
}

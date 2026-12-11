package external_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// emailStepVia is an email step through the Integration id names; an unset one is the default.
func emailStepVia(id externalapi.OptNilEntityId) externalapi.EmailStepInput {
	return externalapi.EmailStepInput{Subject: "Hi", Doc: externalapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]externalapi.EmailBlock]("Hi")), IntegrationId: id}
}

// /api names the Integration of each send step like /site does: saved with the step, read back on
// it, none for the default, refused with a 400 when it is not the Workspace's (ADR 0081).
func TestExternalAutomationStepsNameTheirIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite)
	ctx := t.Context()
	mailgun := externalapi.NewOptNilEntityId(entityIDString(fixtures.IntegrationAcmeMailgunID))

	res, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "Onboarding", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: testhelper.ExternalPathEdit(emailStepVia(mailgun), emailStepVia(externalapi.OptNilEntityId{})),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	steps := res.Response.Draft.Value.Steps.Steps

	bad := externalapi.NewOptNilEntityId(entityIDString(fixtures.IntegrationGlobexID)) // another Workspace's
	_, refusedCreate := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		Name: "x", Trigger: testhelper.ExternalTrigger("signup"), Steps: testhelper.ExternalPathEdit(emailStepVia(bad)),
	}, externalapi.AutomationsCreateParams{})
	_, refusedUpdate := c.AutomationsUpdate(ctx, &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(emailStepVia(bad))},
		externalapi.AutomationsUpdateParams{ID: res.Response.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(res.Response.ID)))})

	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.EmailStepAutomationStepSum}, types)
	assert.Equal(t, testhelper.EID[externalapi.EntityId](fixtures.IntegrationAcmeMailgunID), steps[0].OneOf.EmailStep.IntegrationId.Or(testhelper.EID[externalapi.EntityId](0)), "the first step through the relay")
	assert.True(t, steps[1].OneOf.EmailStep.IntegrationId.Null, "the second step names none: the default")
	testhelper.ExternalRefusal(t, refusedCreate, http.StatusBadRequest)
	testhelper.ExternalRefusal(t, refusedUpdate, http.StatusBadRequest)
}

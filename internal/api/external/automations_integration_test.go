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
func emailStepVia(id externalapi.OptNilEntityID) externalapi.EmailStepInput {
	return externalapi.EmailStepInput{Subject: "Hi", Doc: externalapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]externalapi.EmailBlock]("Hi")), IntegrationID: id}
}

// /api names the Integration of each send step like /ui does: saved with the step, read back on
// it, none for the default (ADR 0081).
func TestExternalAutomationStepsNameTheirIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	mailgun := externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationAcmeMailgunID))
	form := &externalapi.CreateAutomationInput{
		Name: "Onboarding", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: testhelper.ExternalPathEdit(emailStepVia(mailgun), emailStepVia(externalapi.OptNilEntityID{})),
	}

	res, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	steps := res.Response.Draft.Value.Steps.Steps
	types := stepTypes(steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EmailStepAutomationStepSum, externalapi.EmailStepAutomationStepSum}, types)
	assert.Equal(t, entityIDString(fixtures.IntegrationAcmeMailgunID), steps[0].OneOf.EmailStep.IntegrationID.Or(entityIDString(0)), "the first step through the relay")
	assert.True(t, steps[1].OneOf.EmailStep.IntegrationID.Null, "the second step names none: the default")
	assertStoredAutomation(t, env, &res.Response, "Onboarding")
}

// Another Workspace's Integration is refused with a 400, on create and on update.
func TestExternalAutomationRefusesAnotherWorkspacesIntegrationOnCreate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	foreign := externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationGlobexID))
	form := &externalapi.CreateAutomationInput{Name: "Foreign sender", Trigger: testhelper.ExternalTrigger("signup"), Steps: testhelper.ExternalPathEdit(emailStepVia(foreign))}

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Foreign sender")
}

func TestExternalAutomationRefusesAnotherWorkspacesIntegrationOnUpdate(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	foreign := externalapi.NewOptNilEntityID(entityIDString(fixtures.IntegrationGlobexID))
	form := &externalapi.UpdateAutomationInput{Steps: testhelper.ExternalPathEdit(emailStepVia(foreign))}
	params := externalapi.AutomationsUpdateParams{AutomationID: entityIDString(fixtures.AutomationWinBackID), IfMatch: testhelper.ETag(1)}
	before := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationWinBackVersionID)

	_, err := c.AutomationsUpdate(t.Context(), form, params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	after := env.Unscoped.AutomationVersion.GetX(t.Context(), fixtures.AutomationWinBackVersionID)
	assert.Equal(t, before.Steps, after.Steps)
}

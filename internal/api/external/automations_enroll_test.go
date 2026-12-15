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
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const enrollStepID = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c11"

// saveEnroll creates an Automation whose root path holds an Enroll step into the Automation.
func saveEnroll(t *testing.T, c *externalapi.Client, target int64) (*externalapi.AutomationResource, error) {
	t.Helper()
	step := externalapi.EnrollStepInput{
		ID:           externalapi.NewOptStepId(externalapi.StepId(uuid.MustParse(enrollStepID))),
		Type:         externalapi.EnrollStepInputTypeEnroll,
		AutomationId: testhelper.EID[externalapi.EntityId](target),
	}
	// test writes: saving the Enroll step through /api is the operation under test: each caller asserts what the save keeps or the refusal it answers
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Hands the Contact on", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(step)),
	}, externalapi.AutomationsCreateParams{}))
}

// An Enroll step round-trips through /api as {type: "enroll", automationId}.
func TestExternalAutomationKeepsAnEnrollStep(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	target := int64(fixtures.AutomationWelcomeSeriesID)

	created, err := saveEnroll(t, c, target)
	require.NoError(t, err)

	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{ID: created.ID})

	require.NoError(t, err)
	steps := got.Response.Draft.Value.Steps.Steps
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EnrollStepAutomationStepSum}, stepTypes(steps))
	written := `{"id":"` + enrollStepID + `","type":"enroll","automationId":"` + string(testhelper.EID[externalapi.EntityId](target)) + `"}`
	kept := testhelper.JSONOf(t, &steps[0].OneOf.EnrollStep)
	assert.JSONEq(t, written, kept)
}

// A field an Enroll step does not hold, and an Automation the Workspace does not have, are refused.
func TestExternalAutomationRefusesAnEnrollStepOutsideTheContract(t *testing.T) {
	env := testhelper.Setup(t)
	edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), testhelper.EditBody(func(body map[string]any) {
		body["steps"].(map[string]any)["steps"].([]any)[0].(map[string]any)["seconds"] = 3
	}))

	_, extra := saveEnroll(t, edited, fixtures.AutomationWelcomeSeriesID)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	_, stranger := saveEnroll(t, c, 999999)

	refused := testhelper.ExternalRefusal(t, extra, http.StatusBadRequest)
	assert.Equal(t, []string{"/steps/steps/0/seconds"}, slices.Collect(maps.Keys(testhelper.FieldDetails(refused.Errors))))
	testhelper.ExternalRefusal(t, stranger, http.StatusBadRequest)
}

const (
	setFieldStepID = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c12"
	notifyStepID   = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c13"
)

// A Set field step and a Notify step round-trip through /api as the Rule Actions of their types with
// the Step's id beside them, and a field beside them is refused at any depth.
func TestExternalAutomationKeepsASetFieldAndANotifyStepAndRefusesAnUnknownField(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	setField := externalapi.SetFieldStepInput{
		ID:    externalapi.NewOptStepId(externalapi.StepId(uuid.MustParse(setFieldStepID))),
		Type:  externalapi.SetFieldStepInputTypeSetField,
		Field: fixtures.CustomFieldAcmePlanKey,
		Value: externalapi.SetFieldValueInput{OneOf: externalapi.NewSetFieldPropertyInputSetFieldValueInputSum(externalapi.SetFieldPropertyInput{
			Kind: externalapi.SetFieldPropertyInputKindProperty, Key: "plan",
			Subject: externalapi.RulePropertySourceInput{OneOf: externalapi.NewTriggerSourceInputRulePropertySourceInputSum(externalapi.TriggerSourceInput{Kind: externalapi.TriggerSourceInputKindTrigger})},
		})},
	}
	notify := externalapi.NotifyStepInput{
		ID:            externalapi.NewOptStepId(externalapi.StepId(uuid.MustParse(notifyStepID))),
		Type:          externalapi.NotifyStepInputTypeNotify,
		MembershipIds: []externalapi.EntityId{testhelper.EID[externalapi.EntityId](fixtures.AcmeOwnerMembershipID)},
		Text:          "A lead asked for a demo",
	}

	// test writes: saving both Steps through /api is the operation under test
	created, err := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Writes and tells", Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(setField, notify)),
	}, externalapi.AutomationsCreateParams{}))
	require.NoError(t, err)

	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{ID: created.ID})

	require.NoError(t, err)
	steps := got.Response.Draft.Value.Steps.Steps
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.SetFieldStepAutomationStepSum, externalapi.NotifyStepAutomationStepSum}, stepTypes(steps))
	setFieldKept := testhelper.JSONOf(t, &steps[0].OneOf.SetFieldStep)
	notifyKept := testhelper.JSONOf(t, &steps[1].OneOf.NotifyStep)
	assert.JSONEq(t, `{"id":"`+setFieldStepID+`","type":"set_field","field":"plan","value":{"kind":"property","subject":{"kind":"trigger"},"key":"plan"}}`,
		setFieldKept)
	assert.JSONEq(t, `{"id":"`+notifyStepID+`","type":"notify","membershipIds":["`+string(testhelper.EID[externalapi.EntityId](fixtures.AcmeOwnerMembershipID))+`"],"text":"A lead asked for a demo"}`,
		notifyKept)

	edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), testhelper.EditBody(func(body map[string]any) {
		body["steps"].(map[string]any)["steps"].([]any)[1].(map[string]any)["tag"] = "vip"
	}))
	_, refused := testhelper.ResponseOf(edited.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Typo", Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(setField, notify)),
	}, externalapi.AutomationsCreateParams{}))
	problem := testhelper.ExternalRefusal(t, refused, http.StatusBadRequest)
	assert.Equal(t, []string{"/steps/steps/1/tag"}, slices.Collect(maps.Keys(testhelper.FieldDetails(problem.Errors))))
}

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
		ID:           externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(enrollStepID))),
		Type:         externalapi.EnrollStepInputTypeEnroll,
		AutomationID: testhelper.EID[externalapi.EntityID](target),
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

	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})

	require.NoError(t, err)
	steps := got.Response.Draft.Value.Steps.Steps
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EnrollStepAutomationStepSum}, stepTypes(steps))
	written := `{"id":"` + enrollStepID + `","type":"enroll","automationId":"` + string(testhelper.EID[externalapi.EntityID](target)) + `"}`
	kept := testhelper.JSONOf(t, &steps[0].OneOf.EnrollStep)
	assert.JSONEq(t, written, kept)
}

// A field an Enroll step does not hold, and an Automation the Workspace does not have, are refused.
func TestExternalAutomationRefusesAnEnrollStepOutsideTheContract(t *testing.T) {
	env := testhelper.Setup(t)
	edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["steps"].(map[string]any)["steps"].([]any)[0].(map[string]any)["seconds"] = 3
	})))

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
		ID:    externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(setFieldStepID))),
		Type:  externalapi.SetFieldStepInputTypeSetField,
		Field: fixtures.CustomFieldAcmePlanKey,
		Value: externalapi.SetFieldStepValueInput{OneOf: externalapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(externalapi.SetFieldStepPropertyInput{
			Kind: externalapi.SetFieldStepPropertyInputKindProperty, Key: "plan",
			Subject: externalapi.StepPropertySourceInput{OneOf: externalapi.NewTriggerSourceInputStepPropertySourceInputSum(externalapi.TriggerSourceInput{Kind: externalapi.TriggerSourceInputKindTrigger})},
		})},
	}
	notify := externalapi.NotifyStepInput{
		ID:            externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(notifyStepID))),
		Type:          externalapi.NotifyStepInputTypeNotify,
		MembershipIds: []externalapi.EntityID{testhelper.EID[externalapi.EntityID](fixtures.AcmeOwnerMembershipID)},
		Text:          "A lead asked for a demo",
	}

	// test writes: saving both Steps through /api is the operation under test
	created, err := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Writes and tells", Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(setField, notify)),
	}, externalapi.AutomationsCreateParams{}))
	require.NoError(t, err)

	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})

	require.NoError(t, err)
	steps := got.Response.Draft.Value.Steps.Steps
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.SetFieldStepAutomationStepSum, externalapi.NotifyStepAutomationStepSum}, stepTypes(steps))
	setFieldKept := testhelper.JSONOf(t, &steps[0].OneOf.SetFieldStep)
	notifyKept := testhelper.JSONOf(t, &steps[1].OneOf.NotifyStep)
	assert.JSONEq(t, `{"id":"`+setFieldStepID+`","type":"set_field","field":"plan","value":{"kind":"property","subject":{"kind":"trigger"},"key":"plan"}}`,
		setFieldKept)
	assert.JSONEq(t, `{"id":"`+notifyStepID+`","type":"notify","membershipIds":["`+string(testhelper.EID[externalapi.EntityID](fixtures.AcmeOwnerMembershipID))+`"],"text":"A lead asked for a demo"}`,
		notifyKept)

	edited := env.ExternalVia(t, env.ScopedBearer(t, apitokens.ScopeAutomationsWrite), externalapi.WithRequestEditor(testhelper.EditBody(func(body map[string]any) {
		body["steps"].(map[string]any)["steps"].([]any)[1].(map[string]any)["tag"] = "vip"
	})))
	_, refused := testhelper.ResponseOf(edited.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Typo", Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(setField, notify)),
	}, externalapi.AutomationsCreateParams{}))
	problem := testhelper.ExternalRefusal(t, refused, http.StatusBadRequest)
	assert.Equal(t, []string{"/steps/steps/1/tag"}, slices.Collect(maps.Keys(testhelper.FieldDetails(problem.Errors))))
}

// A Set field step copying a property of an HTTP step's response round-trips through /api with its
// subject as written, and one naming no HTTP step before it is refused on save.
func TestExternalAutomationKeepsASetFieldStepOfAnHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	call := externalapi.HTTPStepInput{Name: "shop", Body: `{}`, URL: externalapi.NewOptString("https://example.com/coupon")}
	setField := func(from string) externalapi.SetFieldStepInput {
		return externalapi.SetFieldStepInput{
			ID:    externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(setFieldStepID))),
			Type:  externalapi.SetFieldStepInputTypeSetField,
			Field: fixtures.CustomFieldAcmePlanKey,
			Value: externalapi.SetFieldStepValueInput{OneOf: externalapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(externalapi.SetFieldStepPropertyInput{
				Kind: externalapi.SetFieldStepPropertyInputKindProperty, Key: "coupon",
				Subject: externalapi.StepPropertySourceInput{OneOf: externalapi.NewHTTPSourceInputStepPropertySourceInputSum(externalapi.HTTPSourceInput{Kind: externalapi.HTTPSourceInputKindHTTP, Name: externalapi.StepName(from)})},
			})},
		}
	}
	body := func(steps ...any) *externalapi.CreateAutomationInput {
		return &externalapi.CreateAutomationInput{
			Name: "Coupon", Trigger: testhelper.ExternalTrigger("demo.requested"),
			Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(steps...)),
		}
	}

	// test writes: saving the Steps through /api is the operation under test
	created, err := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), body(call, setField("shop")), externalapi.AutomationsCreateParams{}))
	require.NoError(t, err)
	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})
	require.NoError(t, err)
	_, refused := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), body(setField("shop"), call), externalapi.AutomationsCreateParams{}))

	kept := testhelper.JSONOf(t, &got.Response.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep)
	assert.JSONEq(t, `{"id":"`+setFieldStepID+`","type":"set_field","field":"plan","value":{"kind":"property","subject":{"kind":"http","name":"shop"},"key":"coupon"}}`, kept)
	testhelper.ExternalRefusal(t, refused, http.StatusBadRequest)
}

// A Set field step's `awaited` subject round-trips through /api with the Wait for event's name in a
// field of its own, and one naming no Wait for event before it is refused.
func TestExternalAutomationKeepsASetFieldStepsAwaitedSubjectAndRefusesOneNamingNoWait(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	wait := testhelper.ExternalWaitForEvent(t, `{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c20","type":"wait_for_event","name":"purchase","timeoutSeconds":3600,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
	setField := func(name string) externalapi.SetFieldStepInput {
		return externalapi.SetFieldStepInput{
			ID:    externalapi.NewOptStepID(externalapi.StepID(uuid.MustParse(setFieldStepID))),
			Type:  externalapi.SetFieldStepInputTypeSetField,
			Field: fixtures.CustomFieldAcmePlanKey,
			Value: externalapi.SetFieldStepValueInput{OneOf: externalapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(externalapi.SetFieldStepPropertyInput{
				Kind: externalapi.SetFieldStepPropertyInputKindProperty, Key: "product",
				Subject: externalapi.StepPropertySourceInput{OneOf: externalapi.NewAwaitedSourceInputStepPropertySourceInputSum(externalapi.AwaitedSourceInput{
					Kind: externalapi.AwaitedSourceInputKindAwaited, Name: externalapi.StepName(name)})},
			})},
		}
	}

	// test writes: saving the Steps through /api is the operation under test
	created, err := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Copies the purchase", Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(wait, setField("purchase"))),
	}, externalapi.AutomationsCreateParams{}))
	require.NoError(t, err)
	got, err := c.AutomationsGet(t.Context(), externalapi.AutomationsGetParams{AutomationID: created.ID})
	require.NoError(t, err)
	_, refused := testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Names no wait", Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(wait, setField("refund"))),
	}, externalapi.AutomationsCreateParams{}))

	steps := got.Response.Draft.Value.Steps.Steps
	setFieldKept := testhelper.JSONOf(t, &steps[1].OneOf.SetFieldStep)
	assert.JSONEq(t, `{"id":"`+setFieldStepID+`","type":"set_field","field":"plan","value":{"kind":"property","subject":{"kind":"awaited","name":"purchase"},"key":"product"}}`,
		setFieldKept)
	testhelper.ExternalRefusal(t, refused, http.StatusBadRequest)
}

package external_test

import (
	"net/http"
	"testing"
	"uuid"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

const enrollStepID = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c11"

// enrollStep is the Enroll step into the Automation target.
func enrollStep(target int64) externalapi.EnrollStepInput {
	return externalapi.EnrollStepInput{
		ID:           stepID(enrollStepID),
		Type:         externalapi.EnrollStepInputTypeEnroll,
		AutomationID: testhelper.EID[externalapi.EntityID](target),
	}
}

// saveEnroll creates an Automation whose root path holds an Enroll step into the Automation.
func saveEnroll(t *testing.T, c *externalapi.Client, target int64) (*externalapi.AutomationResource, error) {
	t.Helper()
	// test writes: saving the Enroll step through /api is the operation under test: each caller asserts what the save keeps or the refusal it answers
	return testhelper.ResponseOf(c.AutomationsCreate(t.Context(), &externalapi.CreateAutomationInput{
		Name: "Hands the Contact on", Trigger: testhelper.ExternalTrigger("signup"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(enrollStep(target))),
	}, externalapi.AutomationsCreateParams{}))
}

// An Enroll step round-trips through /api as {type: "enroll", automationId}.
func TestExternalAutomationKeepsAnEnrollStep(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	target := int64(fixtures.AutomationWelcomeSeriesID)

	// The answer is the Automation read back from storage.
	created, err := saveEnroll(t, c, target)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.EnrollStepAutomationStepSum}, stepTypes(steps))
	sent := enrollStep(target)
	written := testhelper.JSONOf(t, &sent)
	kept := testhelper.JSONOf(t, &steps[0].OneOf.EnrollStep)
	assert.JSONEq(t, written, kept)
	assertStoredAutomation(t, env, created, "Hands the Contact on")
}

const (
	setFieldStepID = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c12"
	notifyStepID   = "7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c13"
)

// A Set field step and a Notify step round-trip through /api as the Rule Actions of their types with
// the Step's id beside them.
func TestExternalAutomationKeepsASetFieldAndANotifyStep(t *testing.T) {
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
	steps := created.Draft.Value.Steps.Steps
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.SetFieldStepAutomationStepSum, externalapi.NotifyStepAutomationStepSum}, stepTypes(steps))
	setFieldKept := testhelper.JSONOf(t, &steps[0].OneOf.SetFieldStep)
	notifyKept := testhelper.JSONOf(t, &steps[1].OneOf.NotifyStep)
	wantSetField, wantNotify := testhelper.JSONOf(t, &setField), testhelper.JSONOf(t, &notify)
	assert.JSONEq(t, wantSetField, setFieldKept)
	assert.JSONEq(t, wantNotify, notifyKept)
	assertStoredAutomation(t, env, created, "Writes and tells")
}

// couponSetField is a Set field step copying a property of the response of the HTTP step from.
func couponSetField(from string) externalapi.SetFieldStepInput {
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

// couponCall is the HTTP step the coupon tests copy from.
var couponCall = externalapi.HTTPStepInput{Name: "shop", Body: `{}`, URL: externalapi.NewOptString("https://example.com/coupon")}

// stepsForm is a new Automation of the name whose root path holds the Steps.
func stepsForm(name string, steps ...any) *externalapi.CreateAutomationInput {
	return &externalapi.CreateAutomationInput{
		Name: externalapi.Name(name), Trigger: testhelper.ExternalTrigger("demo.requested"),
		Steps: externalapi.NewOptAutomationPathInput(testhelper.ExternalPath(steps...)),
	}
}

// A Set field step copying a property of an HTTP step's response round-trips through /api with its
// subject as written.
func TestExternalAutomationKeepsASetFieldStepOfAnHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	form := stepsForm("Coupon", couponCall, couponSetField("shop"))

	created, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	kept := testhelper.JSONOf(t, &created.Response.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep)
	sent := couponSetField("shop")
	want := testhelper.JSONOf(t, &sent)
	assert.JSONEq(t, want, kept)
	assertStoredAutomation(t, env, &created.Response, "Coupon")
}

// One naming no HTTP step before it is refused on save.
func TestExternalAutomationRefusesASetFieldStepOfALaterHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	form := stepsForm("Coupon", couponSetField("shop"), couponCall)

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Coupon")
}

// purchaseSetField is a Set field step copying the product of the Event the Wait for event name
// awaited.
func purchaseSetField(name string) externalapi.SetFieldStepInput {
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

// orderWait is the Wait for event named purchase the awaited subject names.
func orderWait(t *testing.T) externalapi.WaitForEventStepInput {
	t.Helper()
	return testhelper.ExternalWaitForEvent(t, `{"id":"7d2a4b3c-9e5f-4a6b-8c7d-2e3f4a5b6c20","type":"wait_for_event","name":"purchase","timeoutSeconds":3600,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
}

// A Set field step's `awaited` subject round-trips through /api with the Wait for event's name in a
// field of its own.
func TestExternalAutomationKeepsASetFieldStepsAwaitedSubject(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	form := stepsForm("Copies the purchase", orderWait(t), purchaseSetField("purchase"))

	created, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	require.NoError(t, err)
	kept := testhelper.JSONOf(t, &created.Response.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep)
	sent := purchaseSetField("purchase")
	want := testhelper.JSONOf(t, &sent)
	assert.JSONEq(t, want, kept)
	assertStoredAutomation(t, env, &created.Response, "Copies the purchase")
}

// One naming no Wait for event before it is refused.
func TestExternalAutomationRefusesASetFieldStepsAwaitedSubjectNamingNoWait(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, stepAuthorScopes...)
	form := stepsForm("Names no wait", orderWait(t), purchaseSetField("refund"))

	_, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	assertNoAutomationNamed(t, env, fixtures.AcmeID, "Names no wait")
}

package site_test

import (
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automation"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// clearedField empties the field a Set field step writes.
var clearedField = siteapi.NewSetFieldClearInputSetFieldStepValueInputSum(siteapi.SetFieldClearInput{Kind: siteapi.SetFieldClearInputKindClear})

// couponOfTheShopCall is the coupon the HTTP step "shop" answered with.
var couponOfTheShopCall = automationPropertyOf(
	siteapi.NewHTTPSourceInputStepPropertySourceInputSum(siteapi.HTTPSourceInput{Kind: siteapi.HTTPSourceInputKindHTTP, Name: "shop"}), "coupon")

// productOfTheAwaited is the product of the Event the Wait for event of the name waited for.
func productOfTheAwaited(name siteapi.StepName) siteapi.SetFieldStepValueInputSum {
	return automationPropertyOf(
		siteapi.NewAwaitedSourceInputStepPropertySourceInputSum(siteapi.AwaitedSourceInput{Kind: siteapi.AwaitedSourceInputKindAwaited, Name: name}), "product")
}

// purchaseWait is a Wait for event named "purchase", for an order.
func purchaseWait(t *testing.T) siteapi.WaitForEventStepInput {
	t.Helper()
	return testhelper.SiteWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":3600,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
}

// A Set field step and a Notify step (ADR 0125) are kept as they were written.
func TestSiteAutomationsCreateKeepsASetFieldAndANotifyStep(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(automationSetFieldStep(fixtures.CustomFieldAcmePlanKey, clearedField), siteapi.NotifyStepInput{
		Type:          siteapi.NotifyStepInputTypeNotify,
		MembershipIds: []siteapi.EntityID{eid(fixtures.AcmeOwnerMembershipID)},
		Text:          "A lead asked for a demo",
	})

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	steps := created.Draft.Value.Steps.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.SetFieldStepAutomationStepSum, siteapi.NotifyStepAutomationStepSum}, stepTypes(steps))
	assert.Equal(t, fixtures.CustomFieldAcmePlanKey, steps[0].OneOf.SetFieldStep.Field)
	assert.Equal(t, []siteapi.EntityID{eid(fixtures.AcmeOwnerMembershipID)}, steps[1].OneOf.NotifyStep.MembershipIds)
	assert.Equal(t, "A lead asked for a demo", steps[1].OneOf.NotifyStep.Text)
}

// A Set field step may copy a property of an earlier HTTP step's response.
func TestSiteAutomationsCreateKeepsASetFieldStepOfAnHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	faker := gofakeit.New(1)
	call := fakeAutomationHTTPStep(faker)
	call.Name = "shop"
	form := fakeNewAutomationForm(faker)
	form.Steps = testhelper.SitePathEdit(call, automationSetFieldStep(fixtures.CustomFieldAcmePlanKey, couponOfTheShopCall))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	copied := created.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep.Value.OneOf.SetFieldStepProperty
	assert.Equal(t, "coupon", copied.Key)
	assert.Equal(t, siteapi.HTTPSourceStepPropertySourceSum, copied.Subject.OneOf.Type)
	assert.Equal(t, siteapi.StepName("shop"), copied.Subject.OneOf.HTTPSource.Name)
}

// A Set field step may copy a property of an earlier Wait for event's Event, which it names in a field
// of its own.
func TestSiteAutomationsCreateKeepsASetFieldStepOfAnAwaitedEvent(t *testing.T) {
	env := testhelper.Setup(t)
	john := env.SiteActor(t, fixtures.OwnerJohnEmail)
	params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
	form := fakeNewAutomationForm(gofakeit.New(1))
	form.Steps = testhelper.SitePathEdit(purchaseWait(t), automationSetFieldStep(fixtures.CustomFieldAcmePlanKey, productOfTheAwaited("purchase")))

	created, err := john.SiteAutomationsCreate(t.Context(), form, params)

	require.NoError(t, err)
	copied := created.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep.Value.OneOf.SetFieldStepProperty
	assert.Equal(t, "product", copied.Key)
	assert.Equal(t, siteapi.AwaitedSourceStepPropertySourceSum, copied.Subject.OneOf.Type)
	assert.Equal(t, siteapi.StepName("purchase"), copied.Subject.OneOf.AwaitedSource.Name)
}

// A Set field step writes a field of the Workspace's catalogue and copies from a step before it.
func TestSiteAutomationsCreateRefusesASetFieldStepOfNothing(t *testing.T) {
	call := fakeAutomationHTTPStep(gofakeit.New(1))
	call.Name = "shop"
	for name, steps := range map[string][]any{
		"a field of no catalogue":          {automationSetFieldStep("no_such_field", clearedField)},
		"an HTTP step that comes later":    {automationSetFieldStep(fixtures.CustomFieldAcmePlanKey, couponOfTheShopCall), call},
		"a Wait for event of no such name": {purchaseWait(t), automationSetFieldStep(fixtures.CustomFieldAcmePlanKey, productOfTheAwaited("refund"))},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			john := env.SiteActor(t, fixtures.OwnerJohnEmail)
			params := siteapi.SiteAutomationsCreateParams{WorkspaceID: eid(fixtures.AcmeID)}
			form := fakeNewAutomationForm(gofakeit.New(1))
			form.Name = "Writes nothing"
			form.Steps = testhelper.SitePathEdit(steps...)

			_, err := john.SiteAutomationsCreate(t.Context(), form, params)

			testhelper.SiteRefusal(t, err, http.StatusBadRequest)
			stored := env.Unscoped.Automation.Query().Where(automation.Name("Writes nothing")).IDsX(t.Context())
			assert.Empty(t, stored)
		})
	}
}

package site_test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A Set field step and a Notify step (ADR 0125) are kept through a save and a read, and a Set field
// on a field the Workspace's catalogue has none of refuses the save, naming the Step.
func TestSiteAutomationKeepsASetFieldAndANotifyStepAndRefusesAFieldOfNoCatalogue(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	setField := func(key string) siteapi.SetFieldStepInput {
		return siteapi.SetFieldStepInput{
			Type: siteapi.SetFieldStepInputTypeSetField, Field: key,
			Value: siteapi.SetFieldStepValueInput{OneOf: siteapi.NewSetFieldClearInputSetFieldStepValueInputSum(siteapi.SetFieldClearInput{Kind: siteapi.SetFieldClearInputKindClear})},
		}
	}
	notify := siteapi.NotifyStepInput{
		Type:          siteapi.NotifyStepInputTypeNotify,
		MembershipIds: []siteapi.EntityId{testhelper.EID[siteapi.EntityId](fixtures.AcmeOwnerMembershipID)},
		Text:          "A lead asked for a demo",
	}

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Writes and tells", Trigger: testhelper.SiteTrigger("demo.requested"),
		Steps: testhelper.SitePathEdit(setField(fixtures.CustomFieldAcmePlanKey), notify),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: workspaceID, AutomationId: created.ID})
	require.NoError(t, err)
	_, refused := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Writes nothing", Trigger: testhelper.SiteTrigger("demo.requested"),
		Steps: testhelper.SitePathEdit(setField("no_such_field")),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})

	steps := got.Draft.Value.Steps.Steps
	require.Equal(t, []siteapi.AutomationStepSumType{siteapi.SetFieldStepAutomationStepSum, siteapi.NotifyStepAutomationStepSum}, stepTypes(steps))
	assert.Equal(t, fixtures.CustomFieldAcmePlanKey, steps[0].OneOf.SetFieldStep.Field)
	assert.Equal(t, "A lead asked for a demo", steps[1].OneOf.NotifyStep.Text)
	testhelper.SiteRefusal(t, refused, http.StatusBadRequest)
}

// A Set field step copying a property of an HTTP step's response is kept through a save and a read,
// and one naming no HTTP step before it refuses the save.
func TestSiteAutomationKeepsASetFieldStepOfAnHTTPResponse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	call := siteapi.HttpStepInput{Name: "shop", Body: `{}`, URL: siteapi.NewOptString("https://example.com/coupon")}
	setField := siteapi.SetFieldStepInput{
		Type: siteapi.SetFieldStepInputTypeSetField, Field: fixtures.CustomFieldAcmePlanKey,
		Value: siteapi.SetFieldStepValueInput{OneOf: siteapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(siteapi.SetFieldStepPropertyInput{
			Kind: siteapi.SetFieldStepPropertyInputKindProperty, Key: "coupon",
			Subject: siteapi.StepPropertySourceInput{OneOf: siteapi.NewHttpSourceInputStepPropertySourceInputSum(siteapi.HttpSourceInput{Kind: siteapi.HttpSourceInputKindHTTP, Name: "shop"})},
		})},
	}
	body := func(steps ...any) *siteapi.CreateAutomationInput {
		return &siteapi.CreateAutomationInput{Name: "Coupon", Trigger: testhelper.SiteTrigger("demo.requested"), Steps: testhelper.SitePathEdit(steps...)}
	}

	created, err := c.SiteAutomationsCreate(ctx, body(call, setField), siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	_, refused := c.SiteAutomationsCreate(ctx, body(setField, call), siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})

	subject := created.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep.Value.OneOf.SetFieldStepProperty.Subject.OneOf
	assert.Equal(t, siteapi.HttpSourceStepPropertySourceSum, subject.Type)
	assert.Equal(t, siteapi.StepName("shop"), subject.HttpSource.Name)
	testhelper.SiteRefusal(t, refused, http.StatusBadRequest)
}

// A Set field step's `awaited` subject round-trips through /site with the Wait for event's name in a
// field of its own, and one naming no Wait for event before it is refused.
func TestSiteAutomationKeepsASetFieldStepsAwaitedSubjectAndRefusesOneNamingNoWait(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)
	ctx := t.Context()
	workspaceID := testhelper.EID[siteapi.EntityId](fixtures.AcmeID)
	wait := testhelper.SiteWaitForEvent(t, `{"type":"wait_for_event","name":"purchase","timeoutSeconds":3600,
		"awaits":{"kind":"event","matchers":[{"selection":{"kind":"customer","action":"order.created"}}]},"arrived":{"steps":[]},"timedOut":{"steps":[]}}`)
	setField := func(name string) siteapi.SetFieldStepInput {
		return siteapi.SetFieldStepInput{
			Type: siteapi.SetFieldStepInputTypeSetField, Field: fixtures.CustomFieldAcmePlanKey,
			Value: siteapi.SetFieldStepValueInput{OneOf: siteapi.NewSetFieldStepPropertyInputSetFieldStepValueInputSum(siteapi.SetFieldStepPropertyInput{
				Kind: siteapi.SetFieldStepPropertyInputKindProperty, Key: "product",
				Subject: siteapi.StepPropertySourceInput{OneOf: siteapi.NewAwaitedSourceInputStepPropertySourceInputSum(siteapi.AwaitedSourceInput{
					Kind: siteapi.AwaitedSourceInputKindAwaited, Name: siteapi.StepName(name)})},
			})},
		}
	}

	created, err := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Copies the purchase", Trigger: testhelper.SiteTrigger("demo.requested"),
		Steps: testhelper.SitePathEdit(wait, setField("purchase")),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})
	require.NoError(t, err)
	got, err := c.SiteAutomationsGet(ctx, siteapi.SiteAutomationsGetParams{WorkspaceId: workspaceID, AutomationId: created.ID})
	require.NoError(t, err)
	_, refused := c.SiteAutomationsCreate(ctx, &siteapi.CreateAutomationInput{
		Name: "Names no wait", Trigger: testhelper.SiteTrigger("demo.requested"),
		Steps: testhelper.SitePathEdit(wait, setField("refund")),
	}, siteapi.SiteAutomationsCreateParams{WorkspaceId: workspaceID})

	subject := got.Draft.Value.Steps.Steps[1].OneOf.SetFieldStep.Value.OneOf.SetFieldStepProperty.Subject.OneOf
	assert.Equal(t, siteapi.AwaitedSourceStepPropertySourceSum, subject.Type)
	assert.Equal(t, siteapi.StepName("purchase"), subject.AwaitedSource.Name)
	testhelper.SiteRefusal(t, refused, http.StatusBadRequest)
}

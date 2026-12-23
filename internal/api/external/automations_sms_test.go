package external_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An SMS step on /api (ADR 0016, ADR 0081): it is written and read back with its text and the
// Integration it sends through, Publish arms it, and an Integration it sends through cannot be
// archived while the Automation is live.
func TestExternalAnSMSStepIsPublishedAndKeepsItsIntegrationInUse(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	twilio := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).ID
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)

	a, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		PublicName: externalapi.NewOptName("Account text messages"),
		Name:       "Cart reminder",
		Trigger:    testhelper.ExternalTrigger("cart_abandoned"),
		Steps: testhelper.ExternalPathEdit(externalapi.SMSStepInput{
			Text:          "Your cart is waiting, {{ first_name }}",
			IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(twilio)),
		}),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)
	types := stepTypes(a.Response.Draft.Value.Steps.Steps)
	require.Equal(t, []externalapi.AutomationStepSumType{externalapi.SMSStepAutomationStepSum}, types)
	read := a.Response.Draft.Value.Steps.Steps[0].OneOf
	step := read.SMSStep
	assert.Equal(t, "Your cart is waiting, {{ first_name }}", step.Text)
	assert.Equal(t, externalapi.EntityID(twilio), step.IntegrationID.Value)
	assert.True(t, step.LinkTracking, "links are tracked unless the step turns it off")

	_, err = c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: a.Response.ID, IfMatch: testhelper.ETag(env.AutomationRevision(ctx, t, testhelper.Key(a.Response.ID)))})
	require.NoError(t, err)

	err = c.IntegrationsDelete(ctx, externalapi.IntegrationsDeleteParams{IntegrationID: externalapi.EntityID(twilio)})
	users := usersOfRefusal(t, err)
	cart := lo.Map(automationUsers(users, testhelper.Key(a.Response.ID)), func(u externalapi.UsedBy, _ int) string { return u.Name })
	assert.Equal(t, []string{"Cart reminder"}, cart, "the live SMS step sends through it")
}

// A blank SMS step is a draft in progress: it saves, and Publish refuses it, as a Broadcast's arm
// refuses a blank text.
func TestExternalAnSMSStepWithNoTextIsRefusedAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	twilio := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).ID
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsWrite, apitokens.ScopeAutomationsPublish)

	a, err := c.AutomationsCreate(ctx, &externalapi.CreateAutomationInput{
		PublicName: externalapi.NewOptName("Account text messages"),
		Name:       "Blank", Trigger: testhelper.ExternalTrigger("cart_abandoned"),
		Steps: testhelper.ExternalPathEdit(externalapi.SMSStepInput{
			Text: "  ", IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(twilio)),
		}),
	}, externalapi.AutomationsCreateParams{})
	require.NoError(t, err)

	_, err = c.AutomationsPublish(ctx, externalapi.AutomationsPublishParams{AutomationID: a.Response.ID, IfMatch: testhelper.ETag(int64(a.Response.Revision))})
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
}

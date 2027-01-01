package external_test

import (
	"net/http"
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An SMS step on /api (ADR 0016, ADR 0081) is written and read back with its text and the
// Integration it sends through; a blank text saves, as a draft in progress.
func TestExternalAnSMSStepKeepsItsTextAndIntegration(t *testing.T) {
	env := testhelper.Setup(t)
	twilio := env.SMSSender(fixtures.IntegrationAcmeSmsID, fixtures.IntegrationAcmeSmsIngestKey).ID
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsWrite)
	for name, text := range map[string]string{"with a text": "Your cart is waiting, {{ first_name }}", "with a blank text": "  "} {
		t.Run(name, func(t *testing.T) {
			form := &externalapi.CreateAutomationInput{
				PublicName: externalapi.NewOptName("Account text messages"),
				Name:       "Cart reminder",
				Trigger:    testhelper.ExternalTrigger("cart_abandoned"),
				Steps: testhelper.ExternalPathEdit(externalapi.SMSStepInput{
					Text: text, IntegrationID: externalapi.NewOptNilEntityID(externalapi.EntityID(twilio)),
				}),
			}

			a, err := c.AutomationsCreate(t.Context(), form, externalapi.AutomationsCreateParams{})

			require.NoError(t, err)
			types := stepTypes(a.Response.Draft.Value.Steps.Steps)
			require.Equal(t, []externalapi.AutomationStepSumType{externalapi.SMSStepAutomationStepSum}, types)
			step := a.Response.Draft.Value.Steps.Steps[0].OneOf.SMSStep
			assert.Equal(t, text, step.Text)
			assert.Equal(t, externalapi.EntityID(twilio), step.IntegrationID.Value)
			assert.True(t, step.LinkTracking, "links are tracked unless the step turns it off")
			assertStoredAutomation(t, env, &a.Response, "Cart reminder")
		})
	}
}

func TestExternalAnSMSStepIsPublished(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationSMSDraftID), IfMatch: testhelper.ETag(1)}

	published, err := c.AutomationsPublish(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, externalapi.AutomationActivityStateActive, published.Response.ActivityState)
}

// An Integration an SMS step of a live Automation sends through cannot be deleted.
func TestExternalAnSMSStepKeepsItsIntegrationInUse(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeIntegrationsRead, apitokens.ScopeIntegrationsWrite)
	params := externalapi.IntegrationsDeleteParams{IntegrationID: entityIDString(fixtures.IntegrationAcmeSmsID)}

	err := c.IntegrationsDelete(t.Context(), params)

	users := usersOfRefusal(t, err)
	live := lo.Map(automationUsers(users, fixtures.AutomationSMSLiveID), func(u externalapi.UsedBy, _ int) string { return u.Name })
	assert.Equal(t, []string{fixtures.AutomationSMSLiveName}, live, "the live SMS step sends through it")
	stored := env.Unscoped.Integration.GetX(t.Context(), fixtures.IntegrationAcmeSmsID)
	assert.Nil(t, stored.DiscardedAt)
}

// A blank SMS step is refused at Publish, as a Broadcast's arm refuses a blank text.
func TestExternalAnSMSStepWithNoTextIsRefusedAtPublish(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, apitokens.ScopeAutomationsRead, apitokens.ScopeAutomationsPublish)
	params := externalapi.AutomationsPublishParams{AutomationID: entityIDString(fixtures.AutomationSMSBlankDraftID), IfMatch: testhelper.ETag(1)}

	_, err := c.AutomationsPublish(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)
	stored := env.Unscoped.Automation.GetX(t.Context(), fixtures.AutomationSMSBlankDraftID)
	assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
}

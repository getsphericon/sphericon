package jobs_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/automationrun"
	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// An Automation step sent through the Test inbox needs no verified Sending domain: the inbox's
// From is not on one, and the step is Sent and kept as a Captured message of the automation
// surface (ADR 0058).
func TestAnAutomationStepThroughTheTestInboxIsSentAndCapturedWithoutAVerifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	owner := env.SiteActor(t, fixtures.OwnerJohnEmail)
	created, err := owner.SiteIntegrationsCreate(ctx, &siteapi.SiteCreateIntegrationInput{
		Name: siteapi.NewOptName("Test inbox"),
		Config: siteapi.SiteCreateIntegrationConfigInput{
			OneOf: siteapi.NewInboxConfigInputSiteCreateIntegrationConfigInputSum(siteapi.InboxConfigInput{Kind: siteapi.InboxConfigInputKindInbox}),
		},
	}, siteapi.SiteIntegrationsCreateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID)})
	require.NoError(t, err)
	inbox := created
	_, err = owner.SiteIntegrationsUpdate(ctx, &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(true)},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: inbox.ID})
	require.NoError(t, err)

	liam := env.Unscoped.Contact.GetX(ctx, fixtures.ContactLiamID)
	runID := int64(fixtures.AutomationRunJobsSingleEmailLiamID)
	queueStep(t, env, runID)

	env.RunQueuedSteps(t, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)))

	assert.Equal(t, automationrun.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	kept := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.Recipient(*liam.Email), capturedmessage.SurfaceEQ(capturedmessage.SurfaceAutomation)).
		OnlyX(ctx)
	assert.True(t, kept.FromUnverified, "the From is not on a verified Sending domain, and it was sent all the same")
	assert.Equal(t, "Hi "+*liam.FirstName, kept.Subject)
	require.NotNil(t, kept.OutboundMessageID)
	sent := env.Unscoped.OutboundMessage.GetX(ctx, *kept.OutboundMessageID)
	assert.Equal(t, outboundmessage.DeliveryStateSent, sent.DeliveryState)
	assert.True(t, sent.Captured)
}

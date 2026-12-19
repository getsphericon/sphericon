package jobs_test

import (
	"testing"

	"github.com/getsphericon/sphericon/internal/vocabulary/runstate"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/capturedmessage"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/capturedsurface"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
)

// An Automation step sent through the Test inbox needs no verified Sending domain: the inbox's
// From is not on one, and the step is Sent and kept as a Captured message of the automation
// surface (ADR 0058).
func TestAnAutomationStepThroughTheTestInboxIsSentAndCapturedWithoutAVerifiedDomain(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	lena := env.Unscoped.Contact.GetX(ctx, fixtures.ContactJeInboxLenaID)
	runID := standingOn(t, env, fixtures.AutomationJeInboxHiID, fixtures.ContactJeInboxLenaID)

	env.RunQueuedSteps(t, stepperWith(env, testhelper.Module[*outboundmessages.Module](env)))

	assert.Equal(t, runstate.ProgressStateCompleted, env.Unscoped.AutomationRun.GetX(ctx, runID).ProgressState)
	kept := env.Unscoped.CapturedMessage.Query().
		Where(capturedmessage.Recipient(lena.Email.String()), capturedmessage.SurfaceEQ(capturedsurface.Automation)).
		OnlyX(ctx)
	assert.True(t, kept.FromUnverified, "the From is not on a verified Sending domain, and it was sent all the same")
	assert.Equal(t, "Hi "+*lena.FirstName, kept.Subject)
	require.NotNil(t, kept.OutboundMessageID)
	sent := env.Unscoped.OutboundMessage.GetX(ctx, *kept.OutboundMessageID)
	assert.Equal(t, deliverystate.Sent, sent.DeliveryState)
	assert.True(t, sent.Captured)
}

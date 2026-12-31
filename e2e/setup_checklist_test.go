//go:build e2e

package e2e

import (
	"testing"

	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// The path of a new customer: the verified address rule is on, and the server-only source says that the
// address is verified before the event that starts the welcome email (ADR 0428).
func TestFirstSendCompletesSetupForAnEventSuppliedRecipient(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t)
	require.True(t, w.readSetupChecklist().CompletedAt.Null)

	w.CreateMailpitIntegration()
	pending := w.setupSender("mailpit")
	require.Equal(t, siteapi.SiteSetupSenderStatusPendingDNS, pending.Status)
	require.True(t, w.readSetupChecklist().CompletedAt.Null)

	w.AddVerifiedSendingDomain()
	ready := w.setupSender("mailpit")
	require.True(t, ready.TransactionalReady)
	w.testSetupSender(ready.ID)
	require.True(t, w.readSetupChecklist().CompletedAt.Null)

	w.StateConsent()
	w.SetPostalAddress(testPostalAddress())
	const event = "e2e.signed_up"
	const subject = "Welcome from first send"
	w.PublishAutomation(Automation{TriggerEvent: event, Subject: subject, Text: "Welcome aboard"})
	recipient := w.NewRecipient()
	source := w.declareServerOnly(w.connectEventSource("segment", "Website"))
	source.identifyVerified(recipient)
	source.deliverSignupEvent(recipient, event)

	msg := w.Inbox.Wait(Match{To: recipient, Subject: subject})
	require.Equal(t, w.FromEmail, msg.From.Address)
	completed := w.waitForSetupCompletion()

	w.pauseSetupAccount("Mailpit relay")
	require.False(t, w.setupSender("mailpit").TransactionalReady)
	require.Equal(t, completed, w.readSetupChecklist().CompletedAt)
}

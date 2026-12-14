package needsattentionreport_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
	"github.com/getsphericon/sphericon/internal/vocabulary/holdreason"
)

// cannotSendOf is the automationCannotSend item about the Automation id, and whether there is one.
func cannotSendOf(items []needsattentionreport.Item, id int64) (needsattentionreport.Item, bool) {
	return itemAbout(items, needsattentionreport.KindAutomationCannotSend, id)
}

// Which Automations cannot send, and for what, is the automations module's to test (CannotSend).
// Fixtures: Acme's Jobs emails-then-tag Automation is active and sends, its second email step going
// through the Mailgun relay, which is kept, and its Welcome series sends through the default. Retired's
// Automation sends through a relay that was archived: one held step is enough.
func TestAnActiveAutomationWithAStepWhoseIntegrationIsArchivedCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	acme := itemsOf(t, env, fixtures.AcmeID)
	_, before := cannotSendOf(acme, fixtures.AutomationJobsEmailsThenTagID)

	items := itemsOf(t, env, fixtures.RetiredID)

	assert.False(t, before, "it sends while its Integration is kept")
	held, ok := cannotSendOf(items, fixtures.AutomationRetiredRelayID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityBlocked, held.Severity)
	assert.Equal(t, &needsattentionreport.Subject{Type: needsattentionreport.ObjectAutomation, ID: fixtures.AutomationRetiredRelayID, Name: fixtures.AutomationRetiredRelayName}, held.Subject)
	assert.Equal(t, new(holdreason.NoIntegration), held.HoldReason)
	assert.Nil(t, held.Since, "no moment is stored for when a route started holding")
	_, onDefault := cannotSendOf(acme, fixtures.AutomationWelcomeSeriesID)
	assert.False(t, onDefault, "the Automations on the default still send")
}

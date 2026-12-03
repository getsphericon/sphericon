package needsattentionreport_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/holdreason"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/usecase/needsattentionreport"
)

// cannotSendOf is the automationCannotSend item about the Automation id, and whether there is one.
func cannotSendOf(items []needsattentionreport.Item, id int64) (needsattentionreport.Item, bool) {
	return itemAbout(items, needsattentionreport.KindAutomationCannotSend, id)
}

// Which Automations cannot send, and for what, is the automations module's to test (CannotSend).
// Fixtures: the Jobs emails-then-tag Automation is active; its first email step goes through the
// Workspace default, its second through the Mailgun relay. This test archives the relay: one held
// step is enough.
func TestAnActiveAutomationWithAStepWhoseIntegrationIsArchivedCannotSend(t *testing.T) {
	env := testhelper.Setup(t)
	acme := env.DB.Scoped(fixtures.AcmeID)
	_, before := cannotSendOf(itemsOf(t, env, fixtures.AcmeID), fixtures.AutomationJobsEmailsThenTagID)
	require.NoError(t, acme.Integration().UpdateOneID(fixtures.IntegrationAcmeMailgunID).
		SetDiscardedAt(time.Now()).Exec(t.Context()))

	items := itemsOf(t, env, fixtures.AcmeID)

	assert.False(t, before, "it sends while its Integration is kept")
	held, ok := cannotSendOf(items, fixtures.AutomationJobsEmailsThenTagID)
	require.True(t, ok)
	assert.Equal(t, needsattentionreport.SeverityBlocked, held.Severity)
	assert.Equal(t, &needsattentionreport.Subject{Type: needsattentionreport.ObjectAutomation, ID: fixtures.AutomationJobsEmailsThenTagID, Name: fixtures.AutomationJobsEmailsThenTagName}, held.Subject)
	assert.Equal(t, new(holdreason.NoIntegration), held.HoldReason)
	assert.Nil(t, held.Since, "no moment is stored for when a route started holding")
	_, welcome := cannotSendOf(items, fixtures.AutomationWelcomeSeriesID)
	assert.False(t, welcome, "the Automations on the default still send")
}

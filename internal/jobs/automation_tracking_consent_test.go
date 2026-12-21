package jobs_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/domain/sending/holds"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// sendAutomationEmail runs the email step the Enrollment runID stands on and returns what went out, to the one address email.
func sendAutomationEmail(t *testing.T, env *testhelper.TestEnv, runID int64, email string) *mailbox {
	t.Helper()
	queueStep(t, env, runID)
	fs := newMailbox()
	mod := outboundmessages.New(env.Bus, testhelper.Module[*holds.Holds](env), resolvingTo(fs.sender), messagetoken.New(env.Cipher, "secret", "https://app.test", time.Now), testhelper.Module[outboundmessages.Modules](env), outboundmessages.Deps{}, outboundmessages.Config{}, time.Now)
	env.RunQueuedSteps(t, stepperWith(env, mod))
	require.Equal(t, []string{email}, fs.recipients())
	return fs
}

// An Automation email to a Destination with no consent is tracked under the default track.
func TestAnAutomationEmailIsTrackedUnderTheDefault(t *testing.T) {
	env := testhelper.Setup(t)

	fs := sendAutomationEmail(t, env, fixtures.AutomationRunTcSingleEmailTomID, fixtures.ContactTrackConsentTomEmail)

	assert.Contains(t, fs.sent()[0].HTML, "https://app.test/e/o/", "the open pixel")
}

// An Automation email to a Destination that refused tracking (a recorded refusal of the fixture Workspace) carries no pixel, and keeps its
// unsubscribe footer and List-Unsubscribe (ADR 0120).
func TestAnAutomationEmailToADestinationThatRefusedTrackingIsNotTracked(t *testing.T) {
	env := testhelper.Setup(t)

	fs := sendAutomationEmail(t, env, fixtures.AutomationRunTcSingleEmailTessID, fixtures.ContactTrackConsentTessEmail)

	assert.NotContains(t, fs.sent()[0].HTML, "/e/o/", "no open pixel")
	assert.Contains(t, fs.sent()[0].HTML, "https://app.test/e/u/", "the unsubscribe footer stays")
	assert.Contains(t, fs.sent()[0].ListUnsubscribeURL, "https://app.test/e/u/", "and List-Unsubscribe")
}

package outboundmessages_test

import (
	"regexp"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/scoped"
	"github.com/getsphericon/sphericon/internal/domain/sending/messagetoken"
	"github.com/getsphericon/sphericon/internal/domain/sending/outboundmessages"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

var unsubscribeToken = regexp.MustCompile(`/e/u/([A-Za-z0-9._-]+)`)

// A previewed Step is no send (ADR 0256): the unsubscribe link of its message opts nobody out, on
// every Channel.
func TestAPreviewedStepCarriesAnInertUnsubscribeLink(t *testing.T) {
	for name, c := range map[string]struct {
		runID         int64
		stepID        string
		integrationID *int64
		content       outboundmessages.Content
	}{
		"an email Step": {
			runID: fixtures.AutomationRunWelcomeCompletedID, stepID: welcomeStep, integrationID: nil,
			content: outboundmessages.EmailContent{Subject: "Hi", Body: `<p><a href="{{ unsubscribe_url }}">Leave</a></p>`},
		},
		"an SMS Step": {
			runID: fixtures.AutomationRunLacunaSmsCartMovedID, stepID: "7742a000-0000-4000-8000-000000000001", integrationID: idOf(fixtures.IntegrationLacunaSmsID),
			content: outboundmessages.SMSContent{Text: "Leave: {{ unsubscribe_url }}"},
		},
		"a Telegram Step": {
			runID: fixtures.AutomationRunJtTelegramJobsHelloBobID, stepID: "54237465-f4a9-5e25-aea9-aeb361b9c1a8", integrationID: idOf(fixtures.IntegrationJtTelegramBotAID),
			content: outboundmessages.TelegramContent{Text: "Leave: {{ unsubscribe_url }}"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			ctx := t.Context()
			run := env.Unscoped.AutomationRun.GetX(ctx, c.runID)
			automation := env.Unscoped.Automation.GetX(ctx, run.AutomationID)
			contact := env.Unscoped.Contact.GetX(ctx, run.ContactID)
			req := automationStep(automation, run, automationstep.MustParseID(c.stepID), c.integrationID, contact, c.content, outboundmessages.Waited{})

			preview, err := newModule(env).PreviewAutomationStep(ctx, scoped.New(env.DB, run.WorkspaceID), outboundmessages.PreviewAutomationStepInput{Request: req, At: env.FixturesNow()})

			require.NoError(t, err)
			shown := lo.FromPtr(preview.Text) + lo.FromPtr(preview.HTML)
			links := unsubscribeToken.FindAllStringSubmatch(shown, -1)
			require.NotEmpty(t, links, "the unsubscribe link in %q", shown)
			for _, found := range links {
				link, err := messagetoken.New(env.Cipher, "test-secret", "http://local", time.Now).ReadUnsub(found[1])
				require.NoError(t, err)
				assert.True(t, link.Inert, "the previewed link %s", found[0])
			}
		})
	}
}

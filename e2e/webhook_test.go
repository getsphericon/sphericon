//go:build e2e

package e2e

import (
	"encoding/json"
	"testing"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// A tracked click reaches the Workspace's Webhook endpoint: the tracker publishes message.clicked,
// whose webhooks job queues the delivery the receiver gets, with the public body, signed with the
// secret the Webhooks settings show; the click itself leads to the link's destination.
func TestATrackedClickReachesAWebhook(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t).Ready()
	to := w.NewRecipient()
	w.ImportContacts(to)
	hook := w.SubscribeWebhook("message.clicked")
	w.SendBroadcast(Broadcast{
		Subject: "Clicked " + uniq(),
		Doc:     ParagraphWithLink("See the ", "offer", "https://example.com/offer"),
	})
	msg := w.Inbox.Wait(Match{To: to})

	w.ClickLink(msg, "https://example.com/offer")

	call := hook.Wait()
	var body struct {
		ID      string `json:"id"`
		Type    string `json:"type"`
		Subject string `json:"subject"`
		Data    struct {
			URL     string `json:"url"`
			Channel string `json:"channel"`
			Machine bool   `json:"machine"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal([]byte(call.Body), &body))
	assert.NotEmpty(t, body.ID)
	assert.Equal(t, "message.clicked", body.Type)
	assert.Equal(t, to, body.Subject)
	assert.Equal(t, "https://example.com/offer", body.Data.URL)
	assert.Equal(t, "email", body.Data.Channel)
	assert.False(t, body.Data.Machine)
}

func TestComplaintSampleInANewWorkspace(t *testing.T) {
	t.Parallel()
	w := env.NewWorkspace(t)
	hook := w.NewHook(false)
	selection := testhelper.SiteSystemWebhook(systemevent.EmailComplained)
	// test writes: create the endpoint whose restricted sample must reach the receiver.
	endpoint, err := w.site.SiteWebhooksCreate(t.Context(), &siteapi.CreateWebhookInput{
		URL: hook.URL, EventTypes: []siteapi.WebhookEventSelectionInput{selection},
	}, siteapi.SiteWebhooksCreateParams{WorkspaceId: w.workspaceID})
	require.NoError(t, err)
	hook.Secret = endpoint.Secret
	// test writes: the delivery of the selected sample is the behavior under test.
	result, err := w.site.SiteWebhooksTest(t.Context(), &siteapi.TestWebhookInput{EventType: selection},
		siteapi.SiteWebhooksTestParams{WorkspaceId: w.workspaceID, WebhookId: endpoint.ID})
	require.NoError(t, err)
	require.True(t, result.Delivered)
	call := hook.Wait()
	var payload struct {
		ID   string `json:"id"`
		Type string `json:"type"`
	}
	require.NoError(t, json.Unmarshal([]byte(call.Body), &payload))
	assert.Contains(t, payload.ID, "evt_test_")
	assert.Equal(t, systemevent.EmailComplained, payload.Type)

	history, err := w.site.SiteEventsList(t.Context(), siteapi.SiteEventsListParams{
		WorkspaceId: w.workspaceID, Action: siteapi.NewOptString(systemevent.EmailComplained),
	})
	require.NoError(t, err)
	assert.Empty(t, history.Items)
}

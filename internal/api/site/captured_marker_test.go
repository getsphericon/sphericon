package site_test

import (
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A send through a Test inbox says "captured, not delivered" wherever it is read, and a send through
// any other Integration does not.

// Globex's Automation email was captured, and its other messages were sent any other way.
func TestSiteMessagesListMarksTheCapturedOnes(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteMessagesListParams{WorkspaceID: eid(fixtures.GlobexID), Search: siteapi.NewOptString("@globex.test")}

	messages, err := jane.SiteMessagesList(t.Context(), params)

	require.NoError(t, err)
	captured := lo.SliceToMap(messages.Items, func(item siteapi.SiteMessageResource) (siteapi.EntityID, bool) { return item.ID, item.Captured })
	assert.Equal(t, map[siteapi.EntityID]bool{
		eid(fixtures.OutboundMessageGlobexID):                   false,
		eid(fixtures.OutboundMessageGlobexUsageID):              false,
		eid(fixtures.OutboundMessageGlobexAutomationCapturedID): true,
	}, captured)
}

// Activity says so too, of the send and of the delivery a Test inbox reports at once.
func TestATransactionalSendThroughTheTestInboxIsMarkedCapturedInActivity(t *testing.T) {
	env := testhelper.Setup(t)
	server := env.ExternalWithToken(t, env.ScopedBearerFor(t, fixtures.InboxFirstID, apitokens.ScopeEmailsSend))
	form := &externalapi.SendTransactionalEmailInput{
		TemplateID: testhelper.EID[externalapi.EntityID](fixtures.TemplateInboxFirstID), Destination: "ada@example.com",
	}

	// test writes: the Transactional send is the operation under test
	message, err := server.EmailsSend(t.Context(), form, externalapi.EmailsSendParams{})

	require.NoError(t, err)
	sent := env.QueuedOne(t, systemevent.MessageSent, map[string]any{"outboundMessageId": message.ID})
	assert.Equal(t, true, sent.Data["captured"])
	delivered := env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"outboundMessageId": message.ID})
	assert.Equal(t, true, delivered.Data["captured"])
}

// Captured messages are stamped delivered, so the report tells them apart.
func TestTheBroadcastReportCountsTheMessagesCapturedInATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteEmailBroadcastsGetParams{WorkspaceID: eid(fixtures.QuillID), BroadcastID: eid(fixtures.BroadcastQuillCapturedID)}

	broadcast, err := quinn.SiteEmailBroadcastsGet(t.Context(), params)

	require.NoError(t, err)
	assert.Equal(t, int32(1), broadcast.Stats.SentCount)
	assert.Equal(t, int32(1), broadcast.Stats.CapturedCount)
	assert.Equal(t, int32(1), broadcast.Stats.DeliveredCount)
}

// A captured Broadcast is no first send: it completes no setup checklist.
func TestTheSetupChecklistDoesNotCountACapturedBroadcast(t *testing.T) {
	env := testhelper.Setup(t)
	quinn := env.SiteActor(t, fixtures.QuillOwnerQuinnEmail)
	params := siteapi.SiteSetupChecklistGetParams{WorkspaceID: eid(fixtures.QuillID)}

	checklist, err := quinn.SiteSetupChecklistGet(t.Context(), params)

	require.NoError(t, err)
	assert.True(t, checklist.CompletedAt.Null)
}

func TestTheAutomationReportCountsTheMessagesCapturedInATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	params := siteapi.SiteAutomationReportsGetParams{WorkspaceID: eid(fixtures.GlobexID), AutomationID: eid(fixtures.AutomationGlobexID)}

	report, err := jane.SiteAutomationReportsGet(t.Context(), params)

	require.NoError(t, err)
	email := channelReportFigures(t, report, siteapi.AutomationEmailFiguresAutomationChannelFiguresSum).AutomationEmailFigures
	assert.Equal(t, int32(1), email.Captured)
	assert.Equal(t, int32(0), email.Delivered)
}

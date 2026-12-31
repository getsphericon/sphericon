package site_test

import (
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/jobs"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/systemevent"
)

// A send through a Test inbox says "captured, not delivered" wherever it is read, and a send through
// any other Integration does not.

func TestATransactionalSendThroughTheTestInboxIsMarkedCapturedAndAnotherIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.InboxFirstOwnerEmail)
	kept, err := sendInboxFirstTransactional(t, env, "ada@example.com")
	require.NoError(t, err)
	// test writes: with the Test inbox no longer the default the second message has no route.
	_, err = jane.SiteIntegrationsUpdate(t.Context(), &siteapi.SiteUpdateIntegrationInput{IsDefault: siteapi.NewOptBool(false)},
		siteapi.SiteIntegrationsUpdateParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InboxFirstID), IntegrationID: idStr(fixtures.IntegrationInboxFirstInboxID)})
	require.NoError(t, err)
	_, err = sendInboxFirstTransactional(t, env, "held@example.com")
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	page, err := jane.SiteMessagesList(t.Context(), siteapi.SiteMessagesListParams{WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.InboxFirstID)})
	require.NoError(t, err)

	captured := lo.SliceToMap(page.Items, func(item siteapi.SiteMessageResource) (int64, bool) {
		return testhelper.Key(item.ID), item.Captured
	})
	assert.True(t, captured[testhelper.Key(kept.ID)])
	capturedIDs := lo.FilterMap(page.Items, func(item siteapi.SiteMessageResource, _ int) (int64, bool) {
		return testhelper.Key(item.ID), item.Captured
	})
	assert.Equal(t, []int64{testhelper.Key(kept.ID)}, capturedIDs, "a message sent any other way is not captured")
	sent := env.QueuedOne(t, systemevent.MessageSent, map[string]any{"outboundMessageId": kept.ID})
	assert.Equal(t, true, sent.Data["captured"], "Activity says so too")
	delivered := env.QueuedOne(t, systemevent.MessageDelivered, map[string]any{"outboundMessageId": kept.ID})
	assert.Equal(t, true, delivered.Data["captured"])
}

func TestTheBroadcastReportCountsTheMessagesCapturedInATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(fixtures.BroadcastGlobexPinnedInboxID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BroadcastID: idStr(fixtures.BroadcastGlobexPinnedInboxID),
	})
	require.NoError(t, err)

	env.DeliverQueuedBroadcasts(t)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	got, err := jane.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), BroadcastID: idStr(fixtures.BroadcastGlobexPinnedInboxID),
	})
	require.NoError(t, err)

	stats := got.Stats
	assert.Equal(t, int32(1), stats.SentCount)
	assert.Equal(t, int32(1), stats.CapturedCount)
	assert.Equal(t, int32(1), stats.DeliveredCount, "captured messages are stamped delivered, so the report tells them apart")
	checklist := readSetupChecklist(t, jane, idStr(fixtures.GlobexID))
	assert.True(t, checklist.CompletedAt.Null)
}

func TestTheAutomationReportCountsTheMessagesCapturedInATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	out, err := jane.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceID: testhelper.EID[siteapi.EntityID](fixtures.GlobexID), AutomationID: testhelper.EID[siteapi.EntityID](fixtures.AutomationGlobexID),
	})
	require.NoError(t, err)

	email := channelReportFigures(t, out, siteapi.AutomationEmailFiguresAutomationChannelFiguresSum).AutomationEmailFigures
	assert.Equal(t, int32(1), email.Captured)
	assert.Zero(t, email.Delivered)
}

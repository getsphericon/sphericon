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
	"github.com/getsphericon/sphericon/internal/kernel/systemevent"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// A send through a Test inbox says "captured, not delivered" wherever it is read, and a send through
// any other Integration does not.

func TestATransactionalSendThroughTheTestInboxIsMarkedCapturedAndAnotherIsNot(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)
	kept, err := sendGlobexTransactional(t, env, "ada@example.com")
	require.NoError(t, err)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexID)
	_, err = sendGlobexTransactional(t, env, "held@example.com")
	testhelper.ExternalRefusal(t, err, http.StatusBadRequest)

	page, err := jane.SiteTransactionalEmailsList(t.Context(), siteapi.SiteTransactionalEmailsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID)})
	require.NoError(t, err)

	captured := lo.SliceToMap(page.Items, func(item siteapi.SiteTransactionalEmailResource) (int64, bool) {
		return testhelper.Key(item.ID), item.Captured
	})
	assert.True(t, captured[testhelper.Key(kept.ID)])
	capturedIDs := lo.FilterMap(page.Items, func(item siteapi.SiteTransactionalEmailResource, _ int) (int64, bool) {
		return testhelper.Key(item.ID), item.Captured
	})
	assert.Equal(t, []int64{testhelper.Key(kept.ID)}, capturedIDs, "a message sent any other way is not captured")
	sent := env.QueuedOne(t, systemevent.EmailSent, map[string]any{"outboundMessageId": kept.ID})
	assert.Equal(t, true, sent.Data["captured"], "Activity says so too")
	delivered := env.QueuedOne(t, systemevent.EmailDelivered, map[string]any{"outboundMessageId": kept.ID})
	assert.Equal(t, true, delivered.Data["captured"])
}

func TestTheBroadcastReportCountsTheMessagesCapturedInATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)
	makeDefault(t, jane, testhelper.EID[siteapi.EntityId](fixtures.GlobexID), fixtures.IntegrationGlobexInboxID)
	_, err := jane.SiteBroadcastsSend(t.Context(), &siteapi.RevisionInput{Revision: siteapi.Revision(env.BroadcastRevision(t.Context(), t, testhelper.Key(idStr(fixtures.BroadcastGlobexID))))}, siteapi.SiteBroadcastsSendParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(fixtures.BroadcastGlobexID),
	})
	require.NoError(t, err)

	env.DeliverQueuedBroadcasts(t)
	env.PerformEnqueuedJobs(t, jobs.MessageObservationArgs{})

	got, err := jane.SiteEmailBroadcastsGet(t.Context(), siteapi.SiteEmailBroadcastsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), ID: idStr(fixtures.BroadcastGlobexID),
	})
	require.NoError(t, err)

	stats := got.Stats
	assert.Equal(t, int32(1), stats.SentCount)
	assert.Equal(t, int32(1), stats.CapturedCount)
	assert.Equal(t, int32(1), stats.DeliveredCount, "captured messages are stamped delivered, so the report tells them apart")
}

func TestTheAutomationReportCountsTheMessagesCapturedInATestInbox(t *testing.T) {
	env := testhelper.Setup(t)
	jane := env.SiteActor(t, fixtures.OwnerJaneEmail)

	out, err := jane.SiteAutomationReportsGet(t.Context(), siteapi.SiteAutomationReportsGetParams{
		WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.GlobexID), AutomationId: testhelper.EID[siteapi.EntityId](fixtures.AutomationGlobexID),
	})
	require.NoError(t, err)

	report := out
	assert.Equal(t, int32(1), report.Captured)
	assert.Equal(t, int32(1), report.Delivered)
}

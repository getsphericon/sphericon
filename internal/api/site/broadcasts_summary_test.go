package site_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What every Channel shares of a Broadcast stays on /broadcasts (ADR 0210): the list and its read
// answer a summary that names the Channel and carries no content, and Schedule, Send now, Cancel,
// the review and archiving work on a Broadcast of every Channel alike.

// channelDrafts are one draft of Acme on each Channel, ready to go out.
var channelDrafts = []int64{fixtures.BroadcastDraftID, fixtures.BroadcastTelegramDraftID, fixtures.BroadcastSmsDraftID}

// summaryKeys are the top-level keys of a summary's JSON.
func summaryKeys(t *testing.T, b *siteapi.SiteBroadcastSummary) map[string]json.RawMessage {
	t.Helper()
	raw := testhelper.JSONOf(t, b)
	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(raw), &keys))
	return keys
}

func TestSiteBroadcastSummaryNamesTheChannelWithoutContent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	listed, err := c.SiteBroadcastsList(t.Context(), siteapi.SiteBroadcastsListParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), PageSize: siteapi.NewOptInt32(100)})
	require.NoError(t, err)
	inList := lo.KeyBy(listed.Items, func(b siteapi.SiteBroadcastSummary) int64 { return testhelper.Key(b.ID) })

	seen := make([]siteapi.BroadcastChannel, 0, len(channelDrafts))
	for _, id := range channelDrafts {
		read, err := c.SiteBroadcastsGet(t.Context(), siteapi.SiteBroadcastsGetParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: idStr(id)})
		require.NoError(t, err)
		listedOne, ok := inList[id]
		require.True(t, ok, "broadcast %d is listed", id)

		assert.Equal(t, read.Channel, listedOne.Channel, "broadcast %d", id)
		keys := summaryKeys(t, read)
		listedKeys := summaryKeys(t, &listedOne)
		assert.Contains(t, keys, "channel", "broadcast %d", id)
		assert.Contains(t, keys, "stats", "broadcast %d", id)
		for _, absent := range []string{"content", "progress", "warnings", "integrationId"} {
			assert.NotContains(t, keys, absent, "broadcast %d", id)
			assert.NotContains(t, listedKeys, absent, "broadcast %d listed", id)
		}
		seen = append(seen, read.Channel)
	}
	assert.ElementsMatch(t, siteapi.BroadcastChannel("").AllValues(), seen, "a draft of every Channel")
}

func TestSiteSharedOperationsWorkOnEveryChannel(t *testing.T) {
	env := testhelper.Setup(t)
	// The Telegram draft names no Integration: it schedules through the Telegram default.
	env.MakeDefaultTelegram(t, env.AcmeTelegram(t))
	env.AcmeTwilio(t)
	ctx := t.Context()
	c := env.SiteActor(t, fixtures.OwnerJohnEmail)

	for _, id := range channelDrafts {
		path := idStr(id)

		review, err := c.SiteBroadcastsReview(ctx, siteapi.SiteBroadcastsReviewParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: path})
		require.NoError(t, err, "review %d", id)

		scheduled, err := c.SiteBroadcastsSchedule(ctx, &siteapi.SiteScheduleBroadcastInput{
			Revision: review.Revision, ScheduledAt: testhelper.SiteLocal(time.Now().Add(24 * time.Hour)),
		}, siteapi.SiteBroadcastsScheduleParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: path})
		require.NoError(t, err, "schedule %d", id)
		assert.Equal(t, siteapi.BroadcastStatusScheduled, scheduled.Status, "broadcast %d", id)
		assert.True(t, scheduled.Recipients.Set, "schedule of %d counts its recipients", id)

		sent, err := c.SiteBroadcastsSend(ctx, &siteapi.RevisionInput{Revision: scheduled.Revision}, siteapi.SiteBroadcastsSendParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: path})
		require.NoError(t, err, "send %d", id)
		assert.Equal(t, siteapi.BroadcastStatusSending, sent.Status, "broadcast %d", id)

		cancelled, err := c.SiteBroadcastsCancel(ctx, siteapi.SiteBroadcastsCancelParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: path})
		require.NoError(t, err, "cancel %d", id)
		assert.Equal(t, siteapi.BroadcastStatusCancelled, cancelled.Status, "broadcast %d", id)
		assert.True(t, cancelled.Unsent.Set, "cancel of %d counts the unsent", id)

		archived, err := c.SiteBroadcastsArchive(ctx, siteapi.SiteBroadcastsArchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: path})
		require.NoError(t, err, "archive %d", id)
		assert.False(t, archived.ArchivedAt.Null, "broadcast %d is archived", id)

		restored, err := c.SiteBroadcastsUnarchive(ctx, siteapi.SiteBroadcastsUnarchiveParams{WorkspaceId: testhelper.EID[siteapi.EntityId](fixtures.AcmeID), ID: path})
		require.NoError(t, err, "unarchive %d", id)
		assert.True(t, restored.ArchivedAt.Null, "broadcast %d is kept again", id)
		assert.Equal(t, siteapi.BroadcastStatusCancelled, restored.Status, "broadcast %d keeps its status", id)
	}
}

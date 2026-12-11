package external_test

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What every Channel shares of a Broadcast is on /broadcasts (ADR 0222): the list answers a summary
// that names the Channel, carries the figures every Channel reports and no content, the read answers
// the Broadcast with its content, and the Segment, Schedule, Unschedule, Cancel, the review and
// archiving work on a Broadcast of every Channel alike.

// channelDrafts are one draft of Acme on each Channel, ready to go out.
var channelDrafts = []externalapi.EntityId{testhelper.EID[externalapi.EntityId](fixtures.BroadcastDraftID), testhelper.EID[externalapi.EntityId](fixtures.BroadcastTelegramDraftID), testhelper.EID[externalapi.EntityId](fixtures.BroadcastSmsDraftID)}

// summaryKeys are the top-level keys of a summary's JSON.
func summaryKeys(t *testing.T, b *externalapi.BroadcastSummary) map[string]json.RawMessage {
	t.Helper()
	raw := testhelper.JSONOf(t, b)
	var keys map[string]json.RawMessage
	require.NoError(t, json.Unmarshal([]byte(raw), &keys))
	return keys
}

func TestExternalBroadcastListNamesTheChannelWithoutContentAndTheReadHasIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	listed, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{Limit: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	inList := lo.KeyBy(listed.Response.Items, func(b externalapi.BroadcastSummary) externalapi.EntityId { return b.ID })

	seen := make([]externalapi.BroadcastChannel, 0, len(channelDrafts))
	for _, id := range channelDrafts {
		read, err := c.BroadcastsGet(t.Context(), externalapi.BroadcastsGetParams{ID: id})
		require.NoError(t, err)
		listedOne, ok := inList[id]
		require.True(t, ok, "broadcast %d is listed", id)

		var readKeys map[string]json.RawMessage
		readJSON := testhelper.JSONOf(t, &read.Response)
		require.NoError(t, json.Unmarshal([]byte(readJSON), &readKeys))
		var channel string
		require.NoError(t, json.Unmarshal(readKeys["channel"], &channel))
		listedKeys := summaryKeys(t, &listedOne)
		assert.EqualValues(t, listedOne.Channel, channel, "broadcast %d", id)
		assert.Contains(t, readKeys, "content", "broadcast %d", id)
		for _, present := range []string{"channel", "holdReason", "stats"} {
			assert.Contains(t, listedKeys, present, "broadcast %d listed", id)
		}
		assert.NotContains(t, listedKeys, "content", "broadcast %d listed", id)
		seen = append(seen, listedOne.Channel)
	}
	assert.ElementsMatch(t, externalapi.BroadcastChannel("").AllValues(), seen, "a draft of every Channel")
}

func TestExternalSharedOperationsWorkOnEveryChannel(t *testing.T) {
	env := testhelper.Setup(t)
	// The Telegram draft names no Integration: it schedules through the Telegram default.
	env.MakeDefaultTelegram(t, env.AcmeTelegram(t))
	env.AcmeTwilio(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, append(authorScopes, apitokens.ScopeBroadcastsSend)...)

	for _, id := range channelDrafts {
		read, err := c.BroadcastsGet(ctx, externalapi.BroadcastsGetParams{ID: id})
		require.NoError(t, err, "read %d", id)
		targeted, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentId: testhelper.EID[externalapi.EntityId](fixtures.SegmentAllContactsAcmeID)},
			externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(revisionOf(t, &read.Response))), ID: id})
		require.NoError(t, err, "segment %d", id)
		assert.Equal(t, testhelper.EID[externalapi.EntityId](fixtures.SegmentAllContactsAcmeID), targeted.Response.SegmentId.Value, "broadcast %d", id)

		review, err := c.BroadcastsReview(ctx, externalapi.BroadcastsReviewParams{ID: id})
		require.NoError(t, err, "review %d", id)

		scheduled, err := c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{
			ScheduledAt: externalapi.Timestamp(time.Now().Add(24 * time.Hour)),
		}, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(review.Response.Revision)), ID: id})
		require.NoError(t, err, "schedule %d", id)
		assert.Equal(t, externalapi.BroadcastStatusScheduled, scheduled.Response.Status, "broadcast %d", id)
		assert.True(t, scheduled.Response.Recipients.Set, "schedule of %d counts its recipients", id)

		unscheduled, err := c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{ID: id})
		require.NoError(t, err, "unschedule %d", id)
		assert.Equal(t, externalapi.BroadcastStatusDraft, unscheduled.Response.Status, "broadcast %d", id)

		archived, err := c.BroadcastsArchive(ctx, externalapi.BroadcastsArchiveParams{ID: id})
		require.NoError(t, err, "archive %d", id)
		assert.False(t, archived.Response.ArchivedAt.IsNull(), "broadcast %d is archived", id)

		restored, err := c.BroadcastsUnarchive(ctx, externalapi.BroadcastsUnarchiveParams{ID: id})
		require.NoError(t, err, "unarchive %d", id)
		assert.True(t, restored.Response.ArchivedAt.IsNull(), "broadcast %d is kept again", id)
		assert.Equal(t, externalapi.BroadcastStatusDraft, restored.Response.Status, "broadcast %d keeps its status", id)
	}
}

// revisionOf is the Revision of a Broadcast of any Channel, as its read answers it.
func revisionOf(t *testing.T, b *externalapi.BroadcastResource) externalapi.Revision {
	t.Helper()
	switch sum := b.OneOf; sum.Type {
	case externalapi.SmsBroadcastResourceBroadcastResourceSum:
		return sum.SmsBroadcastResource.Revision
	case externalapi.TelegramBroadcastResourceBroadcastResourceSum:
		return sum.TelegramBroadcastResource.Revision
	case externalapi.EmailBroadcastResourceBroadcastResourceSum:
	}
	return b.OneOf.EmailBroadcastResource.Revision
}

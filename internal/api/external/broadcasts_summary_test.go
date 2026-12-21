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

// summaryChannelDrafts are one draft of Acme on each Channel, ready to go out.
var summaryChannelDrafts = []externalapi.EntityID{entityIDString(fixtures.BroadcastDraftID), entityIDString(fixtures.BroadcastTelegramDraftID), entityIDString(fixtures.BroadcastSmsDraftID)}

func TestExternalBroadcastListNamesTheChannelWithoutContentAndTheReadHasIt(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	listed, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	inList := lo.KeyBy(listed.Items, func(b externalapi.BroadcastSummary) externalapi.EntityID { return b.ID })

	seen := make([]externalapi.BroadcastChannel, 0, len(summaryChannelDrafts))
	for _, id := range summaryChannelDrafts {
		listedOne, ok := inList[id]
		require.True(t, ok, "broadcast %d is listed", id)

		readKeys := readResource(t, c, listedOne.Channel, id)
		var channel string
		require.NoError(t, json.Unmarshal(readKeys["channel"], &channel))
		listedKeys := testhelper.JSONFields(t, &listedOne)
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
	// The Telegram draft names no Integration: it schedules through the Telegram default, Acme's bot.
	env.AcmeTelegram(t)
	env.AcmeTwilio(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, append(authorScopes, apitokens.ScopeBroadcastsSend)...)

	for _, id := range summaryChannelDrafts {
		read, err := c.BroadcastsGet(ctx, externalapi.BroadcastsGetParams{BroadcastID: id})
		require.NoError(t, err, "read %d", id)
		targeted, err := c.BroadcastsSetSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
			externalapi.BroadcastsSetSegmentParams{IfMatch: testhelper.ETag(int64(read.Response.Revision)), BroadcastID: id})
		require.NoError(t, err, "segment %d", id)
		assert.Equal(t, entityIDString(fixtures.SegmentAllContactsAcmeID), targeted.Response.Segment.Value.ID, "broadcast %d", id)

		review, err := c.BroadcastsReview(ctx, externalapi.BroadcastsReviewParams{BroadcastID: id})
		require.NoError(t, err, "review %d", id)

		scheduled, err := c.BroadcastsSchedule(ctx, &externalapi.ScheduleBroadcastInput{
			Schedule: testhelper.ExternalMoment(time.Now().Add(24 * time.Hour)),
		}, externalapi.BroadcastsScheduleParams{IfMatch: testhelper.ETag(int64(review.Revision)), BroadcastID: id})
		require.NoError(t, err, "schedule %d", id)
		assert.Equal(t, externalapi.BroadcastSendStateScheduled, scheduled.Response.SendState, "broadcast %d", id)
		assert.True(t, scheduled.Response.Recipients.Set, "schedule of %d counts its recipients", id)

		unscheduled, err := c.BroadcastsUnschedule(ctx, externalapi.BroadcastsUnscheduleParams{BroadcastID: id})
		require.NoError(t, err, "unschedule %d", id)
		assert.Equal(t, externalapi.BroadcastSendStateDraft, unscheduled.Response.SendState, "broadcast %d", id)

		archived, err := c.BroadcastsArchive(ctx, externalapi.BroadcastsArchiveParams{BroadcastID: id})
		require.NoError(t, err, "archive %d", id)
		assert.False(t, archived.Response.ArchivedAt.IsNull(), "broadcast %d is archived", id)

		restored, err := c.BroadcastsUnarchive(ctx, externalapi.BroadcastsUnarchiveParams{BroadcastID: id})
		require.NoError(t, err, "unarchive %d", id)
		assert.True(t, restored.Response.ArchivedAt.IsNull(), "broadcast %d is kept again", id)
		assert.Equal(t, externalapi.BroadcastSendStateDraft, restored.Response.SendState, "broadcast %d keeps its status", id)
	}
}

// readResource is the JSON fields of the Broadcast as its Channel's own address reads it, with its
// content (ADR 0330).
func readResource(t *testing.T, c *externalapi.Client, channel externalapi.BroadcastChannel, id externalapi.EntityID) map[string]json.RawMessage {
	t.Helper()
	switch channel {
	case externalapi.BroadcastChannelSMS:
		read, err := c.SMSBroadcastsGet(t.Context(), externalapi.SMSBroadcastsGetParams{BroadcastID: id})
		require.NoError(t, err)
		return testhelper.JSONFields(t, &read.Response)
	case externalapi.BroadcastChannelTelegram:
		read, err := c.TelegramBroadcastsGet(t.Context(), externalapi.TelegramBroadcastsGetParams{BroadcastID: id})
		require.NoError(t, err)
		return testhelper.JSONFields(t, &read.Response)
	case externalapi.BroadcastChannelEmail:
	}
	read, err := c.EmailBroadcastsGet(t.Context(), externalapi.EmailBroadcastsGetParams{BroadcastID: id})
	require.NoError(t, err)
	return testhelper.JSONFields(t, &read.Response)
}

// The summary names the audience (ADR 0316): the list carries each Broadcast's Segment as its id, its
// current name and its archive time, and null for a draft whose audience is not chosen.
func TestExternalBroadcastListNamesTheAudience(t *testing.T) {
	env := testhelper.Setup(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, authorScopes...)

	listed, err := c.BroadcastsList(ctx, externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	byID := lo.KeyBy(listed.Items, func(b externalapi.BroadcastSummary) externalapi.EntityID { return b.ID })
	targeted, ok := byID[entityIDString(fixtures.BroadcastProSegmentID)]
	require.True(t, ok, "the Pro segment draft is listed")

	assert.Equal(t, entityIDString(fixtures.SegmentProPlanID), targeted.Segment.Value.ID)
	assert.Equal(t, int64(1), int64(targeted.Segment.Value.Version), "a Segment's first version is 1")
	assert.Equal(t, fixtures.SegmentProPlanName, string(targeted.Segment.Value.Name))
	assert.True(t, targeted.Segment.Value.ArchivedAt.Null, "a live Segment is not archived")
}

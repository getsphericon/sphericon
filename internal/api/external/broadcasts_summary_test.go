package external_test

import (
	"context"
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

// What every Channel shares of a Broadcast is listed on /broadcasts (ADR 0222, ADR 0344): the list answers a summary
// that names the Channel, carries the figures every Channel reports and no content, the read at the Channel's own
// address answers the Broadcast with its content, and the Segment, Schedule, Unschedule, the review and
// archiving work on a Broadcast of every Channel alike, each at its Channel's address.

// summaryChannelDrafts are one draft of Acme on each Channel, ready to go out.
var summaryChannelDrafts = []externalapi.EntityID{entityIDString(fixtures.BroadcastDraftID), entityIDString(fixtures.BroadcastTelegramDraftID), entityIDString(fixtures.BroadcastSmsDraftID), entityIDString(fixtures.BroadcastWhatsAppDraftID)}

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
		assert.Contains(t, readKeys, "variants", "broadcast %d", id)
		for _, present := range []string{"channel", "holdReason", "stats"} {
			assert.Contains(t, listedKeys, present, "broadcast %d listed", id)
		}
		assert.NotContains(t, listedKeys, "variants", "broadcast %d listed", id)
		seen = append(seen, listedOne.Channel)
	}
	assert.ElementsMatch(t, broadcastChannels(), seen, "a draft of every Channel")
}

func TestExternalSharedOperationsWorkOnEveryChannel(t *testing.T) {
	env := testhelper.Setup(t)
	// The Telegram draft names no Integration: it schedules through the Telegram default, Acme's bot.
	env.AcmeTelegram(t)
	// test writes: connects the Meta app through its API, whose save registers the callbacks.
	env.AcmeWhatsApp(t)
	ctx := t.Context()
	c := env.ExternalScoped(t, append(authorScopes, apitokens.ScopeBroadcastsSend)...)
	listed := listedChannels(t, c)

	for _, id := range summaryChannelDrafts {
		channel := lo.Must(lo.Find(listed, func(b externalapi.BroadcastSummary) bool { return b.ID == id })).Channel
		ops := sharedOperationsOf(c, channel)
		targeted, err := ops.setSegment(ctx, &externalapi.SetBroadcastSegmentInput{SegmentID: entityIDString(fixtures.SegmentAllContactsAcmeID)},
			testhelper.ETag(env.BroadcastRevision(ctx, t, testhelper.Key(id))), id)
		require.NoError(t, err, "segment %d", id)
		assert.Equal(t, entityIDString(fixtures.SegmentAllContactsAcmeID), targeted.Response.Segment.Value.ID, "broadcast %d", id)

		review, err := ops.review(ctx, id)
		require.NoError(t, err, "review %d", id)

		scheduled, err := ops.schedule(ctx, &externalapi.ScheduleBroadcastInput{
			Schedule: testhelper.ExternalMoment(time.Now().Add(24 * time.Hour)),
		}, testhelper.ETag(int64(review.Revision)), id)
		require.NoError(t, err, "schedule %d", id)
		assert.Equal(t, externalapi.BroadcastSendStateScheduled, scheduled.Response.SendState, "broadcast %d", id)
		assert.True(t, scheduled.Response.Recipients.Set, "schedule of %d counts its recipients", id)

		unscheduled, err := ops.unschedule(ctx, id)
		require.NoError(t, err, "unschedule %d", id)
		assert.Equal(t, externalapi.BroadcastSendStateDraft, unscheduled.Response.SendState, "broadcast %d", id)

		archived, err := ops.archive(ctx, id)
		require.NoError(t, err, "archive %d", id)
		assert.False(t, archived.Response.ArchivedAt.IsNull(), "broadcast %d is archived", id)

		restored, err := ops.unarchive(ctx, id)
		require.NoError(t, err, "unarchive %d", id)
		assert.True(t, restored.Response.ArchivedAt.IsNull(), "broadcast %d is kept again", id)
		assert.Equal(t, externalapi.BroadcastSendStateDraft, restored.Response.SendState, "broadcast %d keeps its status", id)
	}
}

// listedChannels is the list of Broadcasts across every Channel, which names each one's Channel.
func listedChannels(t *testing.T, c *externalapi.Client) []externalapi.BroadcastSummary {
	t.Helper()
	listed, err := c.BroadcastsList(t.Context(), externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)})
	require.NoError(t, err)
	return listed.Items
}

// sharedOperations are the operations every Channel has, each at its Channel's own address (ADR 0344).
type sharedOperations struct {
	setSegment func(context.Context, *externalapi.SetBroadcastSegmentInput, string, externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error)
	review     func(context.Context, externalapi.EntityID) (*externalapi.BroadcastReview, error)
	schedule   func(context.Context, *externalapi.ScheduleBroadcastInput, string, externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error)
	unschedule func(context.Context, externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error)
	archive    func(context.Context, externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error)
	unarchive  func(context.Context, externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error)
}

func sharedOperationsOf(c *externalapi.Client, channel externalapi.BroadcastChannel) sharedOperations {
	switch channel {
	case externalapi.BroadcastChannelSMS:
		return sharedOperations{
			setSegment: func(ctx context.Context, in *externalapi.SetBroadcastSegmentInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.SMSBroadcastsSetSegment(ctx, in, externalapi.SMSBroadcastsSetSegmentParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			review: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastReview, error) {
				return c.SMSBroadcastsReview(ctx, externalapi.SMSBroadcastsReviewParams{BroadcastID: id})
			},
			schedule: func(ctx context.Context, in *externalapi.ScheduleBroadcastInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.SMSBroadcastsSchedule(ctx, in, externalapi.SMSBroadcastsScheduleParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			unschedule: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.SMSBroadcastsUnschedule(ctx, externalapi.SMSBroadcastsUnscheduleParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			archive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.SMSBroadcastsArchive(ctx, externalapi.SMSBroadcastsArchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			unarchive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.SMSBroadcastsUnarchive(ctx, externalapi.SMSBroadcastsUnarchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
		}
	case externalapi.BroadcastChannelTelegram:
		return sharedOperations{
			setSegment: func(ctx context.Context, in *externalapi.SetBroadcastSegmentInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.TelegramBroadcastsSetSegment(ctx, in, externalapi.TelegramBroadcastsSetSegmentParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			review: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastReview, error) {
				return c.TelegramBroadcastsReview(ctx, externalapi.TelegramBroadcastsReviewParams{BroadcastID: id})
			},
			schedule: func(ctx context.Context, in *externalapi.ScheduleBroadcastInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.TelegramBroadcastsSchedule(ctx, in, externalapi.TelegramBroadcastsScheduleParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			unschedule: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.TelegramBroadcastsUnschedule(ctx, externalapi.TelegramBroadcastsUnscheduleParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			archive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.TelegramBroadcastsArchive(ctx, externalapi.TelegramBroadcastsArchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			unarchive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.TelegramBroadcastsUnarchive(ctx, externalapi.TelegramBroadcastsUnarchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
		}
	case externalapi.BroadcastChannelWhatsapp:
		return sharedOperations{
			setSegment: func(ctx context.Context, in *externalapi.SetBroadcastSegmentInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.WhatsappBroadcastsSetSegment(ctx, in, externalapi.WhatsappBroadcastsSetSegmentParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			review: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastReview, error) {
				return c.WhatsappBroadcastsReview(ctx, externalapi.WhatsappBroadcastsReviewParams{BroadcastID: id})
			},
			schedule: func(ctx context.Context, in *externalapi.ScheduleBroadcastInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.WhatsappBroadcastsSchedule(ctx, in, externalapi.WhatsappBroadcastsScheduleParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			unschedule: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.WhatsappBroadcastsUnschedule(ctx, externalapi.WhatsappBroadcastsUnscheduleParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			archive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.WhatsappBroadcastsArchive(ctx, externalapi.WhatsappBroadcastsArchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
			unarchive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
				return c.WhatsappBroadcastsUnarchive(ctx, externalapi.WhatsappBroadcastsUnarchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
			},
		}
	case externalapi.BroadcastChannelEmail:
	}
	return sharedOperations{
		setSegment: func(ctx context.Context, in *externalapi.SetBroadcastSegmentInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
			return c.EmailBroadcastsSetSegment(ctx, in, externalapi.EmailBroadcastsSetSegmentParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
		},
		review: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastReview, error) {
			return c.EmailBroadcastsReview(ctx, externalapi.EmailBroadcastsReviewParams{BroadcastID: id})
		},
		schedule: func(ctx context.Context, in *externalapi.ScheduleBroadcastInput, etag string, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
			return c.EmailBroadcastsSchedule(ctx, in, externalapi.EmailBroadcastsScheduleParams{IfMatch: etag, BroadcastID: id}) // test writes: the write is what every caller of this operation checks
		},
		unschedule: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
			return c.EmailBroadcastsUnschedule(ctx, externalapi.EmailBroadcastsUnscheduleParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
		},
		archive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
			return c.EmailBroadcastsArchive(ctx, externalapi.EmailBroadcastsArchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
		},
		unarchive: func(ctx context.Context, id externalapi.EntityID) (*externalapi.BroadcastSummaryHeaders, error) {
			return c.EmailBroadcastsUnarchive(ctx, externalapi.EmailBroadcastsUnarchiveParams{BroadcastID: id}) // test writes: the write is what every caller of this operation checks
		},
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
	case externalapi.BroadcastChannelWhatsapp:
		read, err := c.WhatsappBroadcastsGet(t.Context(), externalapi.WhatsappBroadcastsGetParams{BroadcastID: id})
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

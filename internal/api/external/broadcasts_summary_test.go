package external_test

import (
	"context"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/broadcast"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// What every Channel shares of a Broadcast is listed on /broadcasts (ADR 0222, ADR 0344): the list answers a summary
// that names the Channel, carries the figures every Channel reports and no content, the read at the Channel's own
// address answers the Broadcast with its content, and the Segment, Schedule, Unschedule, the review and
// archiving work on a Broadcast of every Channel alike, each at its Channel's address.

// summaryChannelDrafts are one draft of Acme on each Channel.
var summaryChannelDrafts = []int64{fixtures.BroadcastDraftID, fixtures.BroadcastTelegramDraftID, fixtures.BroadcastSmsDraftID, fixtures.BroadcastWhatsAppDraftID}

func TestExternalBroadcastListNamesTheChannelWithoutContent(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)
	params := externalapi.BroadcastsListParams{PageSize: externalapi.NewOptInt32(100)}
	stored := env.Unscoped.Broadcast.Query().Where(broadcast.IDIn(summaryChannelDrafts...)).AllX(t.Context())

	listed, err := c.BroadcastsList(t.Context(), params)

	require.NoError(t, err)
	inList := lo.KeyBy(listed.Items, func(b externalapi.BroadcastSummary) int64 { return testhelper.Key(b.ID) })
	want := lo.SliceToMap(stored, func(b *ent.Broadcast) (int64, string) { return b.ID, string(b.Channel) })
	got := lo.SliceToMap(summaryChannelDrafts, func(id int64) (int64, string) { return id, string(inList[id].Channel) })
	assert.Equal(t, want, got)
	for _, id := range summaryChannelDrafts {
		keys := testhelper.JSONFields(t, new(inList[id]))
		assert.Contains(t, keys, "channel", "broadcast %d", id)
		assert.Contains(t, keys, "holdReason", "broadcast %d", id)
		assert.Contains(t, keys, "stats", "broadcast %d", id)
		assert.NotContains(t, keys, "variants", "broadcast %d", id)
	}
}

// channelDraft is one draft of Acme with the operations of its Channel's own address (ADR 0344).
type channelDraft struct {
	id         int64
	read       func(context.Context, *externalapi.Client) (channel string, variants any, err error)
	setSegment func(context.Context, *externalapi.Client, *externalapi.SetBroadcastSegmentInput) (*externalapi.BroadcastSummaryHeaders, error)
	review     func(context.Context, *externalapi.Client) (*externalapi.BroadcastReview, error)
}

// channelDrafts are summaryChannelDrafts by Channel.
func channelDrafts() map[string]channelDraft {
	email, sms := entityIDString(fixtures.BroadcastDraftID), entityIDString(fixtures.BroadcastSmsDraftID)
	telegram, whatsapp := entityIDString(fixtures.BroadcastTelegramDraftID), entityIDString(fixtures.BroadcastWhatsAppDraftID)
	return map[string]channelDraft{
		"an email Broadcast": {
			id: fixtures.BroadcastDraftID,
			read: func(ctx context.Context, c *externalapi.Client) (string, any, error) {
				got, err := c.EmailBroadcastsGet(ctx, externalapi.EmailBroadcastsGetParams{BroadcastID: email})
				if err != nil {
					return "", nil, err
				}
				return string(got.Response.Channel), got.Response.Variants, nil
			},
			setSegment: func(ctx context.Context, c *externalapi.Client, in *externalapi.SetBroadcastSegmentInput) (*externalapi.BroadcastSummaryHeaders, error) {
				// test writes: the change of the audience is the operation under test
				return c.EmailBroadcastsSetSegment(ctx, in, externalapi.EmailBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(1), BroadcastID: email})
			},
			review: func(ctx context.Context, c *externalapi.Client) (*externalapi.BroadcastReview, error) {
				return c.EmailBroadcastsReview(ctx, externalapi.EmailBroadcastsReviewParams{BroadcastID: email})
			},
		},
		"an SMS Broadcast": {
			id: fixtures.BroadcastSmsDraftID,
			read: func(ctx context.Context, c *externalapi.Client) (string, any, error) {
				got, err := c.SMSBroadcastsGet(ctx, externalapi.SMSBroadcastsGetParams{BroadcastID: sms})
				if err != nil {
					return "", nil, err
				}
				return string(got.Response.Channel), got.Response.Variants, nil
			},
			setSegment: func(ctx context.Context, c *externalapi.Client, in *externalapi.SetBroadcastSegmentInput) (*externalapi.BroadcastSummaryHeaders, error) {
				// test writes: the change of the audience is the operation under test
				return c.SMSBroadcastsSetSegment(ctx, in, externalapi.SMSBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(1), BroadcastID: sms})
			},
			review: func(ctx context.Context, c *externalapi.Client) (*externalapi.BroadcastReview, error) {
				return c.SMSBroadcastsReview(ctx, externalapi.SMSBroadcastsReviewParams{BroadcastID: sms})
			},
		},
		"a Telegram post": {
			id: fixtures.BroadcastTelegramDraftID,
			read: func(ctx context.Context, c *externalapi.Client) (string, any, error) {
				got, err := c.TelegramBroadcastsGet(ctx, externalapi.TelegramBroadcastsGetParams{BroadcastID: telegram})
				if err != nil {
					return "", nil, err
				}
				return string(got.Response.Channel), got.Response.Variants, nil
			},
			setSegment: func(ctx context.Context, c *externalapi.Client, in *externalapi.SetBroadcastSegmentInput) (*externalapi.BroadcastSummaryHeaders, error) {
				// test writes: the change of the audience is the operation under test
				return c.TelegramBroadcastsSetSegment(ctx, in, externalapi.TelegramBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(1), BroadcastID: telegram})
			},
			review: func(ctx context.Context, c *externalapi.Client) (*externalapi.BroadcastReview, error) {
				return c.TelegramBroadcastsReview(ctx, externalapi.TelegramBroadcastsReviewParams{BroadcastID: telegram})
			},
		},
		"a WhatsApp Broadcast": {
			id: fixtures.BroadcastWhatsAppDraftID,
			read: func(ctx context.Context, c *externalapi.Client) (string, any, error) {
				got, err := c.WhatsappBroadcastsGet(ctx, externalapi.WhatsappBroadcastsGetParams{BroadcastID: whatsapp})
				if err != nil {
					return "", nil, err
				}
				return string(got.Response.Channel), got.Response.Variants, nil
			},
			setSegment: func(ctx context.Context, c *externalapi.Client, in *externalapi.SetBroadcastSegmentInput) (*externalapi.BroadcastSummaryHeaders, error) {
				// test writes: the change of the audience is the operation under test
				return c.WhatsappBroadcastsSetSegment(ctx, in, externalapi.WhatsappBroadcastsSetSegmentParams{IfMatch: testhelper.ETag(1), BroadcastID: whatsapp})
			},
			review: func(ctx context.Context, c *externalapi.Client) (*externalapi.BroadcastReview, error) {
				return c.WhatsappBroadcastsReview(ctx, externalapi.WhatsappBroadcastsReviewParams{BroadcastID: whatsapp})
			},
		},
	}
}

// The read at the Channel's own address has the content and names the Channel.
func TestExternalBroadcastReadAtItsChannelsAddressHasTheContent(t *testing.T) {
	for name, draft := range channelDrafts() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)

			channel, variants, err := draft.read(t.Context(), c)

			require.NoError(t, err)
			stored := storedBroadcast(t, env, draft.id)
			assert.Equal(t, string(stored.Channel), channel)
			assert.NotEmpty(t, variants)
		})
	}
}

// The review and the Segment work on a Broadcast of every Channel, each at its Channel's own address
// (ADR 0344).
func TestExternalBroadcastSegmentIsSetOnEveryChannel(t *testing.T) {
	for name, draft := range channelDrafts() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)

			changed, err := draft.setSegment(t.Context(), c, &externalapi.SetBroadcastSegmentInput{SegmentID: proSegment})

			require.NoError(t, err)
			stored := storedBroadcast(t, env, draft.id)
			assert.Equal(t, new(int64(fixtures.SegmentProPlanID)), stored.SegmentID)
			assert.Equal(t, testhelper.ETag(stored.Revision), changed.ETag)
		})
	}
}

func TestExternalBroadcastIsReviewedOnEveryChannel(t *testing.T) {
	for name, draft := range channelDrafts() {
		t.Run(name, func(t *testing.T) {
			env := testhelper.Setup(t)
			c := env.ExternalScoped(t, authorScopes...)

			review, err := draft.review(t.Context(), c)

			require.NoError(t, err)
			stored := storedBroadcast(t, env, draft.id)
			assert.Equal(t, stored.Revision, int64(review.Revision))
		})
	}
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

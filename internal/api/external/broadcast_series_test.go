package external_test

import (
	"context"
	"net/http"
	"testing"

	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// A Broadcast series of each Channel is its own resource, /api/<channel>-broadcast-series (ADR 0344): its
// create takes that Channel's content and the definition's schedule, feed and Segment, and answers the
// draft, inactive.
func TestExternalSeriesOfEveryChannelIsCreatedAtItsOwnAddress(t *testing.T) {
	cases := map[string]map[string]any{
		"email":    {"channel": "email", "subject": "New on the blog: {{ feed.items.first.title }}"},
		"sms":      {"channel": "sms", "text": "New on the blog: {{ feed.list }}"},
		"telegram": {"channel": "telegram", "text": "New on the blog: {{ feed.list }}"},
	}
	for channel, content := range cases {
		t.Run(channel, func(t *testing.T) {
			env := testhelper.Setup(t)
			own := applink.At(paths.API, channel+"-broadcast-series").String()
			body := testhelper.Document(t, map[string]any{"name": "Blog digest", "definition": map[string]any{
				"content": content, "maxItems": 5, "feedUrl": "https://blog.example.com/feed.xml", "segmentId": testhelper.ID(fixtures.SegmentAllContactsAcmeID),
				"schedule": map[string]any{"recurrence": "weekly", "localTime": "09:00", "weekdays": []string{"monday", "friday"}, "dayOfMonth": nil},
			}})

			rec := send(t, env, env.ScopedBearer(t, authorScopes...), http.MethodPost, own, body, map[string]string{"Content-Type": jsonType})

			require.Equal(t, http.StatusCreated, rec.Code, rec.Body.String())
			made := bodyOf(t, rec)
			assert.Equal(t, channel, made["channel"])
			assert.Equal(t, "inactive", made["activityState"])
			assert.Nil(t, made["live"])
			assert.Equal(t, applink.At(own, made["id"].(string)).String(), rec.Header().Get("Location"))
			stored := env.Unscoped.BroadcastSeries.GetX(t.Context(), testhelper.Key(made["id"].(string)))
			assert.Equal(t, testhelper.ETag(stored.Revision), rec.Header().Get("ETag"))
			draft := made["draft"].(map[string]any)
			assert.Equal(t, "https://blog.example.com/feed.xml", draft["feedUrl"])
			assert.Nil(t, draft["segmentVersion"], "a draft pins no version")
		})
	}
}

// Publishing a series sends from then on, so it takes the send scope (ADR 0016): every other scope of
// Broadcasts together is refused, and nothing is started.
func TestExternalSeriesIsNotPublishedWithoutTheSendScope(t *testing.T) {
	id, tag := testhelper.EID[externalapi.EntityID](fixtures.SeriesCourseDraftID), testhelper.ETag(1)
	publishes := map[string]func(context.Context, *externalapi.Client) error{
		"email": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EmailBroadcastSeriesPublish(ctx, externalapi.EmailBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
		"sms": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.SMSBroadcastSeriesPublish(ctx, externalapi.SMSBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
		"telegram": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.TelegramBroadcastSeriesPublish(ctx, externalapi.TelegramBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
		"whatsapp": func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WhatsappBroadcastSeriesPublish(ctx, externalapi.WhatsappBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
	}
	for channel, publish := range publishes {
		t.Run(channel, func(t *testing.T) {
			blog := testhelper.NewBlog(t)
			env := testhelper.Setup(t, testhelper.WithWebhookReceiver(blog.URL))

			err := publish(t.Context(), env.ExternalScoped(t, authorScopes...))

			refused := testhelper.ExternalRefusal(t, err, http.StatusForbidden)
			assert.Contains(t, refused.Detail.Value, string(apitokens.ScopeBroadcastsSend))
			stored := env.Unscoped.BroadcastSeries.GetX(t.Context(), fixtures.SeriesCourseDraftID)
			assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
		})
	}
}

// A series is at its own Channel's address and no other.
func TestExternalSeriesOfAnotherChannelIsNotFound(t *testing.T) {
	id := testhelper.EID[externalapi.EntityID](fixtures.SeriesCourseDraftID)
	t.Run("to read", func(t *testing.T) {
		c := testhelper.Setup(t).ExternalScoped(t, broadcastWrite...)

		_, err := c.SMSBroadcastSeriesGet(t.Context(), externalapi.SMSBroadcastSeriesGetParams{BroadcastSeriesID: id})

		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
	t.Run("to publish", func(t *testing.T) {
		c := testhelper.Setup(t).ExternalScoped(t, broadcastWrite...)

		_, err := c.SMSBroadcastSeriesPublish(t.Context(), externalapi.SMSBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: testhelper.ETag(1)})

		testhelper.ExternalRefusal(t, err, http.StatusNotFound)
	})
}

// The occurrences of a series are newest first: an issue with its summary, and a skip with its reason.
func TestExternalSeriesListsItsOccurrences(t *testing.T) {
	env := testhelper.Setup(t)
	c := env.ExternalScoped(t, authorScopes...)

	page, err := c.EmailBroadcastSeriesListOccurrences(t.Context(), externalapi.EmailBroadcastSeriesListOccurrencesParams{BroadcastSeriesID: testhelper.EID[externalapi.EntityID](fixtures.SeriesBlogDigestID)})

	require.NoError(t, err)
	reasons := lo.Map(page.Items, func(o externalapi.BroadcastSeriesOccurrence, _ int) externalapi.BroadcastSeriesSkipReason {
		return o.SkipReason.Value
	})
	assert.Equal(t, []externalapi.BroadcastSeriesSkipReason{externalapi.BroadcastSeriesSkipReasonNoNewItems, ""}, reasons)
	assert.Equal(t, testhelper.EID[externalapi.EntityID](fixtures.BroadcastSentID), page.Items[1].Issue.Value.ID)
}

// Publish is conditional on the revision the caller read (ADR 0222): one the series moved past is refused.
func TestExternalSeriesPublishIsConditional(t *testing.T) {
	blog := testhelper.NewBlog(t)
	env := testhelper.Setup(t, testhelper.WithWebhookReceiver(blog.URL))
	c := env.ExternalScoped(t, broadcastWrite...)
	params := externalapi.EmailBroadcastSeriesPublishParams{BroadcastSeriesID: testhelper.EID[externalapi.EntityID](fixtures.SeriesCourseDraftID), IfMatch: testhelper.ETag(7)}

	_, err := c.EmailBroadcastSeriesPublish(t.Context(), params)

	testhelper.ExternalRefusal(t, err, http.StatusPreconditionFailed)
}

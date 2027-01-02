package external_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/samber/lo"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/ent/broadcastseriesversion"
	externalapi "github.com/getsphericon/sphericon/gen/external"
	"github.com/getsphericon/sphericon/internal/domain/identity/apitokens"
	"github.com/getsphericon/sphericon/internal/fixtures"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/paths"
	"github.com/getsphericon/sphericon/internal/testhelper"
	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/definitionstate"
)

// fakeSeriesSchedule is a weekly schedule, its time from faker.
func fakeSeriesSchedule(faker *gofakeit.Faker) externalapi.BroadcastSeriesScheduleInput {
	return externalapi.BroadcastSeriesScheduleInput{
		Recurrence: externalapi.BroadcastSeriesRecurrenceWeekly,
		LocalTime:  externalapi.LocalTime(fmt.Sprintf("%02d:00", faker.Hour())),
		Weekdays:   []externalapi.Weekday{externalapi.WeekdayMonday, externalapi.WeekdayFriday},
		DayOfMonth: externalapi.NilBroadcastSeriesDayOfMonth{Null: true},
	}
}

// fakeSeriesFeed is the address of a feed, its site from faker.
func fakeSeriesFeed(faker *gofakeit.Faker) externalapi.OptNilBroadcastSeriesFeedURL {
	return externalapi.NewOptNilBroadcastSeriesFeedURL(externalapi.BroadcastSeriesFeedURL("https://" + faker.Username() + ".example.com/feed.xml"))
}

// fakeNewEmailSeriesForm is a valid form of a new email series to all of Acme's Contacts, filled from faker.
func fakeNewEmailSeriesForm(faker *gofakeit.Faker) *externalapi.CreateEmailBroadcastSeriesInput {
	return &externalapi.CreateEmailBroadcastSeriesInput{
		Name: externalapi.Name(faker.ProductName()),
		Definition: externalapi.EmailBroadcastSeriesDefinitionInput{
			Schedule:  fakeSeriesSchedule(faker),
			FeedURL:   fakeSeriesFeed(faker),
			MaxItems:  externalapi.BroadcastSeriesMaxItems(faker.IntRange(1, 10)),
			SegmentID: externalapi.NewOptNilEntityID(testhelper.EID[externalapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
			Content: externalapi.EmailBroadcastVariantInput{
				Channel: externalapi.EmailBroadcastVariantInputChannelEmail,
				Subject: externalapi.NewOptString("New: {{ feed.items.first.title }}"),
			},
		},
	}
}

// fakeNewSMSSeriesForm is a valid form of a new SMS series to all of Acme's Contacts, filled from faker.
func fakeNewSMSSeriesForm(faker *gofakeit.Faker) *externalapi.CreateSMSBroadcastSeriesInput {
	return &externalapi.CreateSMSBroadcastSeriesInput{
		Name: externalapi.Name(faker.ProductName()),
		Definition: externalapi.SMSBroadcastSeriesDefinitionInput{
			Schedule:  fakeSeriesSchedule(faker),
			FeedURL:   fakeSeriesFeed(faker),
			MaxItems:  externalapi.BroadcastSeriesMaxItems(faker.IntRange(1, 10)),
			SegmentID: externalapi.NewOptNilEntityID(testhelper.EID[externalapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
			Content: externalapi.SMSBroadcastVariantInput{
				Channel: externalapi.SMSBroadcastVariantInputChannelSMS,
				Text:    externalapi.NewOptString("New: {{ feed.list }}"),
			},
		},
	}
}

// fakeNewTelegramSeriesForm is a valid form of a new Telegram series to all of Acme's Contacts, filled from faker.
func fakeNewTelegramSeriesForm(faker *gofakeit.Faker) *externalapi.CreateTelegramBroadcastSeriesInput {
	return &externalapi.CreateTelegramBroadcastSeriesInput{
		Name: externalapi.Name(faker.ProductName()),
		Definition: externalapi.TelegramBroadcastSeriesDefinitionInput{
			Schedule:  fakeSeriesSchedule(faker),
			FeedURL:   fakeSeriesFeed(faker),
			MaxItems:  externalapi.BroadcastSeriesMaxItems(faker.IntRange(1, 10)),
			SegmentID: externalapi.NewOptNilEntityID(testhelper.EID[externalapi.EntityID](fixtures.SegmentAllContactsAcmeID)),
			Content: externalapi.TelegramBroadcastVariantInput{
				Channel: externalapi.TelegramBroadcastVariantInputChannelTelegram,
				Text:    externalapi.NewOptString("New: {{ feed.list }}"),
			},
		},
	}
}

// madeSeries is what the create of a series answered: where it is, its ETag and its draft's feed.
type madeSeries struct {
	created

	etag string
	feed externalapi.NilBroadcastSeriesFeedURL
}

// A Broadcast series of each Channel is its own resource, /api/<channel>-broadcast-series (ADR 0344): its
// create takes that Channel's content and the definition's schedule, feed and Segment, and answers the
// draft, inactive.
func TestExternalSeriesOfEveryChannelIsCreatedAtItsOwnAddress(t *testing.T) {
	faker := gofakeit.New(1)
	email, sms, telegram := fakeNewEmailSeriesForm(faker), fakeNewSMSSeriesForm(faker), fakeNewTelegramSeriesForm(faker)
	cases := []struct {
		channel channels.Channel
		feed    externalapi.BroadcastSeriesFeedURL
		create  func(*testing.T, *externalapi.Client) madeSeries
	}{
		{channels.Email, email.Definition.FeedURL.Value, func(t *testing.T, c *externalapi.Client) madeSeries {
			t.Helper()
			// test writes: the create over /api is the operation under test
			res, err := c.EmailBroadcastSeriesCreate(t.Context(), email, externalapi.EmailBroadcastSeriesCreateParams{})
			require.NoError(t, err)
			return madeSeries{created{res.Location, res.Response.ID}, res.ETag, res.Response.Draft.Value.FeedURL}
		}},
		{channels.SMS, sms.Definition.FeedURL.Value, func(t *testing.T, c *externalapi.Client) madeSeries {
			t.Helper()
			// test writes: the create over /api is the operation under test
			res, err := c.SMSBroadcastSeriesCreate(t.Context(), sms, externalapi.SMSBroadcastSeriesCreateParams{})
			require.NoError(t, err)
			return madeSeries{created{res.Location, res.Response.ID}, res.ETag, res.Response.Draft.Value.FeedURL}
		}},
		{channels.Telegram, telegram.Definition.FeedURL.Value, func(t *testing.T, c *externalapi.Client) madeSeries {
			t.Helper()
			// test writes: the create over /api is the operation under test
			res, err := c.TelegramBroadcastSeriesCreate(t.Context(), telegram, externalapi.TelegramBroadcastSeriesCreateParams{})
			require.NoError(t, err)
			return madeSeries{created{res.Location, res.Response.ID}, res.ETag, res.Response.Draft.Value.FeedURL}
		}},
	}
	for _, c := range cases {
		t.Run(string(c.channel), func(t *testing.T) {
			env := testhelper.Setup(t)

			made := c.create(t, env.ExternalScoped(t, authorScopes...))

			assert.Equal(t, c.feed, made.feed.Value)
			assert.Equal(t, applink.At(paths.API, string(c.channel)+"-broadcast-series", string(made.id)).String(), made.location)
			stored := env.Unscoped.BroadcastSeries.GetX(t.Context(), testhelper.Key(made.id))
			assert.Equal(t, testhelper.ETag(stored.Revision), made.etag)
			assert.Equal(t, c.channel, stored.Channel)
			assert.Equal(t, definitionstate.ActivityStateInactive, stored.ActivityState)
			draft := env.Unscoped.BroadcastSeriesVersion.Query().Where(broadcastseriesversion.BroadcastSeriesID(stored.ID)).OnlyX(t.Context())
			assert.Equal(t, definitionstate.PublicationStateDraft, draft.PublicationState)
			assert.Nil(t, draft.SegmentVersion, "a draft pins no version")
		})
	}
}

// Publishing a series sends from then on, so it takes the send scope (ADR 0016): every other scope of
// Broadcasts together is refused, and nothing is started.
func TestExternalSeriesIsNotPublishedWithoutTheSendScope(t *testing.T) {
	id, tag := testhelper.EID[externalapi.EntityID](fixtures.SeriesCourseDraftID), testhelper.ETag(1)
	publishes := map[channels.Channel]func(context.Context, *externalapi.Client) error{
		channels.Email: func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.EmailBroadcastSeriesPublish(ctx, externalapi.EmailBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
		channels.SMS: func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.SMSBroadcastSeriesPublish(ctx, externalapi.SMSBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
		channels.Telegram: func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.TelegramBroadcastSeriesPublish(ctx, externalapi.TelegramBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
		channels.WhatsApp: func(ctx context.Context, c *externalapi.Client) error {
			_, err := c.WhatsappBroadcastSeriesPublish(ctx, externalapi.WhatsappBroadcastSeriesPublishParams{BroadcastSeriesID: id, IfMatch: tag})
			return err
		},
	}
	for channel, publish := range publishes {
		t.Run(string(channel), func(t *testing.T) {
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

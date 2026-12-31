package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// fakeSMSBroadcastForm is a valid form of an SMS Broadcast to all of Acme's Contacts, filled from faker.
func fakeSMSBroadcastForm(faker *gofakeit.Faker) *siteapi.SiteUpdateSMSBroadcastInput {
	return &siteapi.SiteUpdateSMSBroadcastInput{
		Name:          siteapi.Name(faker.ProductName()),
		SegmentID:     siteapi.NewNilEntityID(eid(fixtures.SegmentAllContactsAcmeID)),
		TopicID:       siteapi.NilEntityID{Null: true},
		IntegrationID: siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeSmsID)),
		TestShare:     siteapi.NilSplitTestShare{Null: true},
		WinnerMetric:  siteapi.NilWinnerMetric{Null: true},
		TestDuration:  siteapi.NilSplitTestHours{Null: true},
		Variants: []siteapi.SiteSMSBroadcastVariantInput{{
			Channel:      siteapi.SiteSMSBroadcastVariantInputChannelSMS,
			Text:         faker.ProductName(),
			LinkTracking: true,
		}},
	}
}

// fakeNewSMSBroadcastForm is a valid form of a new SMS Broadcast to all of Acme's Contacts, filled from faker.
func fakeNewSMSBroadcastForm(faker *gofakeit.Faker) *siteapi.SiteCreateSMSBroadcastInput {
	return &siteapi.SiteCreateSMSBroadcastInput{
		Name:          siteapi.Name(faker.ProductName()),
		SegmentID:     siteapi.NewOptEntityID(eid(fixtures.SegmentAllContactsAcmeID)),
		IntegrationID: siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeSmsID)),
		Variants: []siteapi.SMSBroadcastVariantInput{{
			Channel: siteapi.SMSBroadcastVariantInputChannelSMS,
			Text:    siteapi.NewOptString(faker.ProductName()),
		}},
	}
}

// fakeTelegramBroadcastForm is a valid form of a Telegram Broadcast to all of Acme's Contacts, filled from faker.
func fakeTelegramBroadcastForm(faker *gofakeit.Faker) *siteapi.SiteUpdateTelegramBroadcastInput {
	return &siteapi.SiteUpdateTelegramBroadcastInput{
		Name:          siteapi.Name(faker.ProductName()),
		SegmentID:     siteapi.NewNilEntityID(eid(fixtures.SegmentAllContactsAcmeID)),
		TopicID:       siteapi.NilEntityID{Null: true},
		IntegrationID: siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeTelegramID)),
		TestShare:     siteapi.NilSplitTestShare{Null: true},
		WinnerMetric:  siteapi.NilWinnerMetric{Null: true},
		TestDuration:  siteapi.NilSplitTestHours{Null: true},
		Variants: []siteapi.SiteTelegramBroadcastVariantInput{{
			Channel:           siteapi.SiteTelegramBroadcastVariantInputChannelTelegram,
			Text:              faker.ProductName(),
			ImageURL:          "https://cdn.example.com/a.png",
			Buttons:           []siteapi.TelegramButtonInput{{Label: faker.Word(), URL: "https://example.com/a"}},
			UnsubscribeButton: faker.Word(),
		}},
	}
}

// fakeNewTelegramBroadcastForm is a valid form of a new Telegram Broadcast to all of Acme's Contacts,
// filled from faker.
func fakeNewTelegramBroadcastForm(faker *gofakeit.Faker) *siteapi.SiteCreateTelegramBroadcastInput {
	return &siteapi.SiteCreateTelegramBroadcastInput{
		Name:          siteapi.Name(faker.ProductName()),
		SegmentID:     siteapi.NewOptEntityID(eid(fixtures.SegmentAllContactsAcmeID)),
		IntegrationID: siteapi.NewOptNilEntityID(eid(fixtures.IntegrationAcmeTelegramID)),
		Variants: []siteapi.TelegramBroadcastVariantInput{{
			Channel:           siteapi.TelegramBroadcastVariantInputChannelTelegram,
			Text:              siteapi.NewOptString(faker.ProductName()),
			ImageURL:          siteapi.NewOptString("https://cdn.example.com/a.png"),
			Buttons:           []siteapi.TelegramButtonInput{{Label: faker.Word(), URL: "https://example.com/a"}},
			LinkPreview:       siteapi.NewOptBool(false),
			UnsubscribeButton: siteapi.NewOptString(faker.Word()),
		}},
	}
}

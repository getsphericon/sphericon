package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/fixtures"
)

// fakeContactForm is a valid contact form filled from faker: a test sets only the fields it is about.
func fakeContactForm(faker *gofakeit.Faker) *siteapi.SiteUpdateContactInput {
	return &siteapi.SiteUpdateContactInput{
		Email:     faker.Email(),
		FirstName: faker.FirstName(),
		LastName:  faker.LastName(),
		City:      faker.City(),
		TimeZone:  siteapi.NewNilTimeZoneName(siteapi.TimeZoneName(faker.TimeZoneRegion())),
		Country:   siteapi.NewNilCountryCode(siteapi.CountryCode(faker.CountryAbr())),
		Birthday:  siteapi.NewNilDate(faker.PastDate()),
	}
}

// fakeNewContactForm is a valid form of a new contact filled from faker.
func fakeNewContactForm(faker *gofakeit.Faker) *siteapi.SiteCreateContactInput {
	return &siteapi.SiteCreateContactInput{
		Email:     siteapi.NewOptString(faker.Email()),
		FirstName: siteapi.NewOptString(faker.FirstName()),
		LastName:  siteapi.NewOptString(faker.LastName()),
		City:      siteapi.NewOptString(faker.City()),
		TimeZone:  siteapi.NewOptNilTimeZoneName(siteapi.TimeZoneName(faker.TimeZoneRegion())),
		Country:   siteapi.NewOptNilCountryCode(siteapi.CountryCode(faker.CountryAbr())),
		Birthday:  siteapi.NewOptNilDate(faker.PastDate()),
	}
}

// fakeBroadcastForm is a valid form of an email Broadcast to all of Acme's Contacts, filled from faker.
func fakeBroadcastForm(faker *gofakeit.Faker) *siteapi.SiteUpdateEmailBroadcastInput {
	return &siteapi.SiteUpdateEmailBroadcastInput{
		Name:          siteapi.Name(faker.ProductName()),
		SegmentID:     siteapi.NewNilEntityID(eid(fixtures.SegmentAllContactsAcmeID)),
		TopicID:       siteapi.NilEntityID{Null: true},
		IntegrationID: siteapi.NewNilEntityID(eid(fixtures.IntegrationAcmeDefaultID)),
		TestShare:     siteapi.NilSplitTestShare{Null: true},
		WinnerMetric:  siteapi.NilWinnerMetric{Null: true},
		TestDuration:  siteapi.NilSplitTestHours{Null: true},
		FromEmail:     "hello@codebasics.dev",
		Variants: []siteapi.SiteEmailBroadcastVariantInput{{
			Channel:  siteapi.SiteEmailBroadcastVariantInputChannelEmail,
			Subject:  faker.ProductName(),
			FromName: faker.Company(),
			Style: siteapi.MessageStyleInput{
				BackgroundColor: "#ffffff", TextColor: "#111827", AccentColor: "#2563eb", ButtonTextColor: "#ffffff",
				HeadingFont: "Arial, Helvetica, sans-serif", BodyFont: "Arial, Helvetica, sans-serif", ButtonRadius: 4,
			},
		}},
	}
}

// fakeNewBroadcastForm is a valid form of a new email Broadcast to all of Acme's Contacts, filled from faker.
func fakeNewBroadcastForm(faker *gofakeit.Faker) *siteapi.SiteCreateEmailBroadcastInput {
	return &siteapi.SiteCreateEmailBroadcastInput{
		Name:      siteapi.Name(faker.ProductName()),
		SegmentID: siteapi.NewOptEntityID(eid(fixtures.SegmentAllContactsAcmeID)),
		Variants: []siteapi.EmailBroadcastVariantInput{{
			Channel: siteapi.EmailBroadcastVariantInputChannelEmail,
			Subject: siteapi.NewOptString(faker.ProductName()),
		}},
	}
}

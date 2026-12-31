package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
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

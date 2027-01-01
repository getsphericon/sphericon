package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// fakeRevenueSettingsForm is a valid form of the revenue settings, its windows from faker.
func fakeRevenueSettingsForm(faker *gofakeit.Faker) *siteapi.SiteUpdateRevenueSettingsInput {
	return &siteapi.SiteUpdateRevenueSettingsInput{
		ReportingCurrency:     siteapi.NewOptNilCurrencyCode("USD"),
		AttributionWindowDays: siteapi.NewOptAttributionWindowDays(siteapi.AttributionWindowDays(faker.Uint8()%90 + 1)),
		AdWindowDays:          siteapi.NewOptAdWindowDays(siteapi.AdWindowDays(faker.Uint8()%90 + 1)),
	}
}

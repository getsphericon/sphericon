package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeNewConnectionForm is a valid form of a new Vonage account with its first SMS sender, filled from faker.
func fakeNewConnectionForm(faker *gofakeit.Faker) *siteapi.SiteCreateConnectionInput {
	return &siteapi.SiteCreateConnectionInput{
		ProviderID:    "vonage",
		Name:          siteapi.Name(faker.Company()),
		Authorization: testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key", "apiSecret": "fixture-secret"}),
		Sender:        smsFirstSender("vonage"),
	}
}

// fakeNewFixtureConnectionForm is a valid form of a new account of the made-up sending Provider with its
// first email sender, filled from faker.
func fakeNewFixtureConnectionForm(faker *gofakeit.Faker) *siteapi.SiteCreateConnectionInput {
	return &siteapi.SiteCreateConnectionInput{
		ProviderID:    testhelper.FixtureSendingProviderID,
		Name:          siteapi.Name(faker.Company()),
		Authorization: testhelper.SiteAccess(nil, map[string]string{"apiKey": "fixture-key"}),
		Sender:        firstSender(siteapi.SiteSenderValues{"from": "hello@example.com"}),
	}
}

// fakeNewSourceForm is a valid form of a new account of a Provider that sends nothing, filled from faker.
func fakeNewSourceForm(faker *gofakeit.Faker, provider string, settings siteapi.ConnectionAuthorizationInput) *siteapi.SiteCreateConnectionInput {
	return &siteapi.SiteCreateConnectionInput{ProviderID: provider, Name: siteapi.Name(faker.Company()), Authorization: settings}
}

// fakeConnectionForm is a valid form of a Connection filled from faker: it renames the account.
func fakeConnectionForm(faker *gofakeit.Faker) *siteapi.SiteUpdateConnectionInput {
	return &siteapi.SiteUpdateConnectionInput{Name: siteapi.Name(faker.Company())}
}

// fakeNewSenderForm is a valid form of a new sender of config, named from faker.
func fakeNewSenderForm(faker *gofakeit.Faker, config siteapi.SiteGenericConfigInput) *siteapi.SiteCreateIntegrationInput {
	return &siteapi.SiteCreateIntegrationInput{
		Name:   siteapi.NewOptName(siteapi.Name(faker.Company())),
		Config: siteapi.SiteCreateIntegrationConfigInput{OneOf: siteapi.NewSiteGenericConfigInputSiteCreateIntegrationConfigInputSum(config)},
	}
}

// fakeNewOAuthForm is a valid form of an authorization of a new account of the Provider, named from faker.
func fakeNewOAuthForm(faker *gofakeit.Faker, provider string, settings siteapi.ConnectionAuthorizationInput) *siteapi.SiteStartConnectionOAuthInput {
	return &siteapi.SiteStartConnectionOAuthInput{
		ProviderID: provider, Name: faker.Company(), Authorization: siteapi.NewOptConnectionAuthorizationInput(settings),
	}
}

package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
)

// fakeImportMappingForm is a valid mapping of an import's file filled from faker, "no" its answer to
// the question whether the file's addresses are verified (ADR 0428): a test gives the columns, one per
// column of its file, and sets only the fields it is about.
func fakeImportMappingForm(faker *gofakeit.Faker, columns ...siteapi.ContactImportColumnInput) *siteapi.ContactImportMappingInput {
	return &siteapi.ContactImportMappingInput{
		Columns:          columns,
		DecimalSeparator: siteapi.ContactImportDecimalSeparatorPoint,
		DefaultCountry:   siteapi.NilCountryCode{Null: true},
		Tag:              faker.ProductName(),
		EmailVerified:    siteapi.NewNilBool(false),
	}
}

// fakeConsentEvidence is what a consent column says of the consent it records, given as text for every
// row and filled from faker.
func fakeConsentEvidence(faker *gofakeit.Faker) siteapi.ContactImportConsentEvidenceInput {
	return siteapi.ContactImportConsentEvidenceInput{
		Wording: faker.Sentence(), WordingColumn: siteapi.NilInt32{Null: true},
		Source: faker.ProductName(), SourceColumn: siteapi.NilInt32{Null: true},
		Brand: faker.Company(), BrandColumn: siteapi.NilInt32{Null: true},
	}
}

// fakeSuppressionForm is a valid form of a new Suppression of an email address filled from faker.
func fakeSuppressionForm(faker *gofakeit.Faker) *siteapi.SiteCreateSuppressionInput {
	return &siteapi.SiteCreateSuppressionInput{
		Channel:     siteapi.NewOptSuppressionChannel(siteapi.SuppressionChannelEmail),
		Destination: faker.Email(),
	}
}

// fakeTokenForm is a valid form of a new API token that reads Contacts, its name filled from faker.
func fakeTokenForm(faker *gofakeit.Faker) *siteapi.SiteCreateTokenInput {
	return &siteapi.SiteCreateTokenInput{
		Name:   siteapi.Name(faker.ProductName()),
		Scopes: []siteapi.APITokenScope{siteapi.APITokenScopeContactsRead},
	}
}

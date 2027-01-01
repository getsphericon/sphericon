package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeBrandKitForm is a valid form of a Brand kit filled from faker, its footer one paragraph of text.
func fakeBrandKitForm(faker *gofakeit.Faker) *siteapi.SiteSaveBrandKitInput {
	return &siteapi.SiteSaveBrandKitInput{
		AccentColor:     siteapi.HexColor(faker.HexColor()),
		TextColor:       siteapi.HexColor(faker.HexColor()),
		BackgroundColor: siteapi.HexColor(faker.HexColor()),
		ButtonTextColor: siteapi.HexColor(faker.HexColor()),
		HeadingFont:     "Georgia, serif",
		BodyFont:        "Verdana, sans-serif",
		LogoURL:         "https://cdn.example.com/" + faker.LetterN(8) + ".png",
		WebsiteURL:      "https://shop.example.com/" + faker.LetterN(8),
		ButtonRadius:    int32(faker.Uint8() % 33),
		Footer:          testhelper.ParagraphDocument[[]siteapi.EmailBlock](faker.Company()),
	}
}

// fakeNewTemplateForm is a valid form of a new marketing Template filled from faker.
func fakeNewTemplateForm(faker *gofakeit.Faker) *siteapi.SiteCreateTemplateInput {
	return &siteapi.SiteCreateTemplateInput{
		Purpose:     siteapi.TemplatePurposeMarketing,
		Name:        siteapi.Name(faker.ProductName()),
		Subject:     siteapi.NewOptString(faker.ProductName()),
		PreviewText: siteapi.NewOptPreviewText(siteapi.PreviewText(faker.ProductName())),
		Doc:         siteapi.NewOptNilEmailBlockArray(testhelper.ParagraphDocument[[]siteapi.EmailBlock](faker.ProductName())),
	}
}

// fakeNewWebhookForm is a valid form of a new Webhook endpoint of every ordinary Event filled from faker.
func fakeNewWebhookForm(faker *gofakeit.Faker) *siteapi.CreateWebhookInput {
	return &siteapi.CreateWebhookInput{URL: "https://hooks.example.com/" + faker.LetterN(12)}
}

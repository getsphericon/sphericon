package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/kernel/applink"
	"github.com/getsphericon/sphericon/internal/kernel/origin"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeAPITokenForm is a valid form of a new API token that reads Contacts, filled from faker.
func fakeAPITokenForm(faker *gofakeit.Faker) *siteapi.SiteCreateTokenInput {
	return &siteapi.SiteCreateTokenInput{
		Name:   siteapi.Name(faker.ProductName()),
		Scopes: []siteapi.APITokenScope{siteapi.APITokenScopeContactsRead},
	}
}

// fakeAPITokenUpdateForm is a valid form of an API token's name, filled from faker.
func fakeAPITokenUpdateForm(faker *gofakeit.Faker) *siteapi.SiteUpdateTokenInput {
	return &siteapi.SiteUpdateTokenInput{Name: siteapi.Name(faker.ProductName())}
}

// fakeLinkIdentityForm is a valid form that turns Link identity tokens on for one site, filled from faker.
func fakeLinkIdentityForm(faker *gofakeit.Faker) *siteapi.SiteSetLinkIdentityInput {
	return &siteapi.SiteSetLinkIdentityInput{
		LinkIdentityEnabled: true,
		LinkIdentityHosts:   []siteapi.ListedHostname{siteapi.ListedHostname(faker.DomainName())},
	}
}

// fakeProfileForm is a valid form of a User's profile: a new name from faker, and the rest left as it is.
func fakeProfileForm(faker *gofakeit.Faker) *siteapi.SiteUpdateMeInput {
	return &siteapi.SiteUpdateMeInput{Name: siteapi.NewOptUserName(siteapi.UserName(faker.Name()))}
}

// fakeProfilePasswordForm is a valid form of a User's profile that changes current for a password from faker.
func fakeProfilePasswordForm(faker *gofakeit.Faker, current string) *siteapi.SiteUpdateMeInput {
	return &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(current),
		NewPassword:     siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
	}
}

// fakeProfileEmailForm is a valid form of a User's email change, proven with current, to an address from faker.
func fakeProfileEmailForm(faker *gofakeit.Faker, current string) *siteapi.SiteEmailChangeInput {
	return &siteapi.SiteEmailChangeInput{NewEmail: siteapi.EmailAddress(faker.Email()), CurrentPassword: current}
}

// fakePersonalTokenForm is a valid form of a new Personal token that reads Contacts, proven with password,
// filled from faker.
func fakePersonalTokenForm(faker *gofakeit.Faker, password string) *siteapi.SiteCreatePersonalTokenInput {
	return &siteapi.SiteCreatePersonalTokenInput{
		Name:            siteapi.Name(faker.ProductName()),
		Scopes:          []siteapi.PersonalScope{siteapi.PersonalScopeContactsRead},
		CurrentPassword: siteapi.NewOptString(password),
	}
}

// fakeSendingDomainForm is a valid form of a new Sending domain, filled from faker.
func fakeSendingDomainForm(faker *gofakeit.Faker) *siteapi.CreateSendingDomainInput {
	return &siteapi.CreateSendingDomainInput{Domain: "mail." + faker.DomainName()}
}

// fakeWebhookEndpointForm is a valid form of a new Webhook endpoint that takes every Event, filled from faker.
func fakeWebhookEndpointForm(faker *gofakeit.Faker) *siteapi.CreateWebhookInput {
	return &siteapi.CreateWebhookInput{URL: applink.At("hooks").On(origin.Origin("https://" + faker.DomainName()))}
}

// fakeNewEmailTemplateForm is a valid form of a new marketing template with no document yet, filled from faker.
func fakeNewEmailTemplateForm(faker *gofakeit.Faker) *siteapi.SiteCreateTemplateInput {
	return &siteapi.SiteCreateTemplateInput{
		Purpose: siteapi.TemplatePurposeMarketing,
		Name:    siteapi.Name(faker.ProductName()),
		Subject: siteapi.NewOptString(faker.ProductName()),
	}
}

// fakePeopleSignUpForm is a valid password Sign-up of the fixture Instance, with the address from faker and the
// required Sign-up items accepted.
func fakePeopleSignUpForm(faker *gofakeit.Faker) *siteapi.SiteSignUpInput {
	return &siteapi.SiteSignUpInput{
		Name:        siteapi.UserName(faker.Name()),
		Email:       siteapi.EmailAddress(faker.Email()),
		Password:    siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeOrganizationNameForm is a valid answer of the screen that names a first Organization.
func fakeOrganizationNameForm(faker *gofakeit.Faker) *siteapi.SiteNameOrganizationInput {
	return &siteapi.SiteNameOrganizationInput{Name: siteapi.Name(faker.Company())}
}

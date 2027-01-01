package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeSigninPassword is a password the rule takes, filled from faker.
func fakeSigninPassword(faker *gofakeit.Faker) string {
	return faker.Password(true, true, true, false, false, 16)
}

// fakePasswordResetForm is a valid form of a followed reset link filled from faker, for token.
func fakePasswordResetForm(faker *gofakeit.Faker, token string) *siteapi.SiteResetPasswordInput {
	return &siteapi.SiteResetPasswordInput{Token: token, Password: fakeSigninPassword(faker)}
}

// fakeVerifyEmailForm is a valid form of a verification link followed in another browser than the
// Sign-up browser, filled from faker, for token.
func fakeVerifyEmailForm(faker *gofakeit.Faker, token string) *siteapi.SiteVerifyEmailInput {
	return &siteapi.SiteVerifyEmailInput{
		Token:       token,
		Password:    siteapi.NewOptString(fakeSigninPassword(faker)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeEmailChangeForm is a valid request of an email change filled from faker, proven with password.
func fakeEmailChangeForm(faker *gofakeit.Faker, password string) *siteapi.SiteEmailChangeInput {
	return &siteapi.SiteEmailChangeInput{NewEmail: siteapi.EmailAddress(faker.Email()), CurrentPassword: password}
}

// fakePasswordChangeForm is a valid change of a User's password filled from faker, proven with
// password.
func fakePasswordChangeForm(faker *gofakeit.Faker, password string) *siteapi.SiteUpdateMeInput {
	return &siteapi.SiteUpdateMeInput{
		CurrentPassword: siteapi.NewOptString(password), NewPassword: siteapi.NewOptString(fakeSigninPassword(faker)),
	}
}

// fakeSignUpForm is a valid Sign-up filled from faker, which ticks the required acceptance.
func fakeSignUpForm(faker *gofakeit.Faker) *siteapi.SiteSignUpInput {
	return &siteapi.SiteSignUpInput{
		Name:        siteapi.UserName(faker.Name()),
		Email:       siteapi.EmailAddress(faker.Email()),
		Password:    siteapi.NewOptString(fakeSigninPassword(faker)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeInvitedAccountForm is a valid acceptance of an Invitation that sets up the account, filled from
// faker.
func fakeInvitedAccountForm(faker *gofakeit.Faker) *siteapi.SiteAcceptInvitationInput {
	return &siteapi.SiteAcceptInvitationInput{
		Name:        siteapi.NewOptUserName(siteapi.UserName(faker.Name())),
		Password:    siteapi.NewOptString(fakeSigninPassword(faker)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakePasskeyForm is a registration of a Passkey filled from faker, proven with password (blank for a User
// who has none). The authenticator's response to the begun ceremony is the test's.
func fakePasskeyForm(faker *gofakeit.Faker, password string) *siteapi.SitePasskeyRegistrationInput {
	return &siteapi.SitePasskeyRegistrationInput{Name: siteapi.Name(faker.ProductName()), CurrentPassword: siteapi.NewOptString(password)}
}

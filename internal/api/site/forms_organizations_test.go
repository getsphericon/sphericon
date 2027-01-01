package site_test

import (
	"github.com/brianvoe/gofakeit/v7"

	externalapi "github.com/getsphericon/sphericon/gen/external"
	siteapi "github.com/getsphericon/sphericon/gen/site"
	"github.com/getsphericon/sphericon/internal/testhelper"
)

// fakeOrganizationForm is a valid form of an Organization at its first revision, filled from faker.
func fakeOrganizationForm(faker *gofakeit.Faker) *siteapi.SiteUpdateOrganizationInput {
	return &siteapi.SiteUpdateOrganizationInput{Name: siteapi.Name(faker.Company()), Revision: 1}
}

// fakeOrganizationTokenForm is a valid form of a new Organization token that lists Workspaces, filled from
// faker.
func fakeOrganizationTokenForm(faker *gofakeit.Faker) *siteapi.SiteCreateOrganizationTokenInput {
	return &siteapi.SiteCreateOrganizationTokenInput{
		Name:   siteapi.Name(faker.ProductName()),
		Scopes: []siteapi.OrganizationTokenScope{siteapi.OrganizationTokenScopeWorkspacesRead},
	}
}

// fakeOrganizationInvitationForm is a valid form that invites one address from the Organization into the
// Workspace as a member, filled from faker.
func fakeOrganizationInvitationForm(faker *gofakeit.Faker, workspaceID int64) *siteapi.SiteCreateOrganizationInvitationInput {
	return &siteapi.SiteCreateOrganizationInvitationInput{
		Emails:     []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(faker.Email())},
		Workspaces: []siteapi.SiteOrganizationInvitationWorkspace{{WorkspaceID: eid(workspaceID), Role: siteapi.SiteInvitableRoleMember}},
	}
}

// fakeBillingMemberForm is a valid form that makes the holder of an address a Billing member, filled from
// faker.
func fakeBillingMemberForm(faker *gofakeit.Faker) *siteapi.SiteCreateOrganizationBillingMemberInput {
	return &siteapi.SiteCreateOrganizationBillingMemberInput{Email: siteapi.SiteInvitationAddress(faker.Email())}
}

// fakeInvitationForm is a valid form that invites one address into a Workspace as a member, filled from
// faker.
func fakeInvitationForm(faker *gofakeit.Faker) *siteapi.SiteCreateInvitationInput {
	return &siteapi.SiteCreateInvitationInput{
		Emails: []siteapi.SiteInvitationAddress{siteapi.SiteInvitationAddress(faker.Email())},
		Role:   siteapi.SiteInvitableRoleMember,
	}
}

// fakeAcceptInvitationForm is a valid form that sets up a new account on an Invitation, filled from faker:
// a name, a password and the required answers of the Sign-up items.
func fakeAcceptInvitationForm(faker *gofakeit.Faker) *siteapi.SiteAcceptInvitationInput {
	return &siteapi.SiteAcceptInvitationInput{
		Name:        siteapi.NewOptUserName(siteapi.UserName(faker.Name())),
		Password:    siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeWorkspaceForm is a valid form of a new Workspace of a User who has one Organization to put it in,
// filled from faker.
func fakeWorkspaceForm(faker *gofakeit.Faker) *siteapi.SiteCreateWorkspaceInput {
	return &siteapi.SiteCreateWorkspaceInput{Name: siteapi.Name(faker.Company())}
}

// fakeWorkspaceUpdateForm is a valid form of a Workspace's settings: the name from faker and the postal
// address every Workspace of Tidewater has.
func fakeWorkspaceUpdateForm(faker *gofakeit.Faker) *siteapi.SiteUpdateWorkspaceInput {
	return &siteapi.SiteUpdateWorkspaceInput{
		Name: siteapi.Name(faker.Company()),
		PostalAddress: siteapi.NewOptNilPostalAddressInput(siteapi.PostalAddressInput{
			Country: siteapi.NewOptString("US"), Line1: siteapi.NewOptString("100 Market Street"),
			Locality: siteapi.NewOptString("Springfield"), Region: siteapi.NewOptString("IL"), PostalCode: siteapi.NewOptString("62701"),
		}),
	}
}

// fakeResultForm is a valid form of a Result that counts one customer action, filled from faker.
func fakeResultForm(faker *gofakeit.Faker) *siteapi.SiteWorkspaceResultInput {
	return resultEvent(faker.ProductName(), faker.Verb()+"_event")
}

// fakeJoinLinkSignUpForm is a valid form of a Sign-up from the Join link with token, "" for none, filled from
// faker.
func fakeJoinLinkSignUpForm(faker *gofakeit.Faker, token string) *siteapi.SiteSignUpInput {
	return &siteapi.SiteSignUpInput{
		Name:        siteapi.UserName(faker.Name()),
		Email:       siteapi.EmailAddress(faker.Email()),
		Password:    siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
		SignupItems: testhelper.RequiredSignupAnswers(),
		JoinLink:    siteapi.OptString{Value: token, Set: token != ""},
	}
}

// fakeJoinerVerificationForm is a valid form of a verification link followed in a browser other than the
// Sign-up's, with a password from faker.
func fakeJoinerVerificationForm(faker *gofakeit.Faker, token string) *siteapi.SiteVerifyEmailInput {
	return &siteapi.SiteVerifyEmailInput{
		Token:       token,
		Password:    siteapi.NewOptString(faker.Password(true, true, true, false, false, 16)),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeJoinerResetForm is a valid form of a followed password reset link, with a password from faker.
func fakeJoinerResetForm(faker *gofakeit.Faker, token string) *siteapi.SiteResetPasswordInput {
	return &siteapi.SiteResetPasswordInput{
		Token:       token,
		Password:    faker.Password(true, true, true, false, false, 16),
		SignupItems: testhelper.RequiredSignupAnswers(),
	}
}

// fakeTransactionalEmailForm is a valid form of a Transactional email of the Template to one address, filled
// from faker.
func fakeTransactionalEmailForm(faker *gofakeit.Faker, templateID int64) *externalapi.SendTransactionalEmailInput {
	return &externalapi.SendTransactionalEmailInput{
		TemplateID:  testhelper.EID[externalapi.EntityID](templateID),
		Destination: externalapi.EmailAddress(faker.Email()),
	}
}

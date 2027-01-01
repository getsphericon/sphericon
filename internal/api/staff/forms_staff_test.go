package staff_test

import (
	"strings"

	"github.com/brianvoe/gofakeit/v7"

	staffapi "github.com/getsphericon/sphericon/gen/staff"
)

func fakeStaffSignupItemForm(faker *gofakeit.Faker) *staffapi.StaffSignupItemInput {
	return &staffapi.StaffSignupItemInput{
		Key:  staffapi.SignupItemKey(strings.ToLower(faker.LetterN(12))),
		Line: staffapi.SignupItemLine(faker.Sentence(6)),
		Kind: staffapi.SignupItemKindNotice,
	}
}

func fakeStaffInvitationForm(faker *gofakeit.Faker) *staffapi.StaffInvitationInput {
	return &staffapi.StaffInvitationInput{Email: staffapi.EmailAddress(faker.Email()), Permissions: []staffapi.StaffPermission{}}
}

func fakeStaffPassword(faker *gofakeit.Faker) string {
	return faker.Password(true, true, true, false, false, 24)
}

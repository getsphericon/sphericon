// Package consentdecision names what a consent record states and where it was stated: the decision and the source of a Consent record.
package consentdecision

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Decision is what a person decided about a Sign-up item.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Decision string

const (
	Accepted  Decision = "accepted"
	Declined  Decision = "declined"
	Withdrawn Decision = "withdrawn"
	Shown     Decision = "shown"
)

// decisionOrder is every Decision, in the order of the closed list.
var decisionOrder = closedset.Order[Decision]{
	Accepted:  0,
	Declined:  1,
	Withdrawn: 2,
	Shown:     3,
}

// Values is every Decision as a string, for the ent enum columns typed with it.
func (Decision) Values() []string { return decisionOrder.Values() }

// Source is where a consent decision was made.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Source string

const (
	SignUpForm      Source = "sign_up_form"
	ProviderScreen  Source = "provider_screen"
	Invitation      Source = "invitation"
	AccountSettings Source = "account_settings"
	// VerificationLink is the page of a verification link opened outside the Sign-up browser.
	VerificationLink Source = "verification_link"
	// PasswordReset is the reset link page that completes a Sign-up outside the Sign-up browser.
	PasswordReset Source = "password_reset"
)

// sourceOrder is every Source, in the order of the closed list.
var sourceOrder = closedset.Order[Source]{
	SignUpForm:       0,
	ProviderScreen:   1,
	Invitation:       2,
	AccountSettings:  3,
	VerificationLink: 4,
	PasswordReset:    5,
}

// Values is every Source as a string, for the ent enum columns typed with it.
func (Source) Values() []string { return sourceOrder.Values() }

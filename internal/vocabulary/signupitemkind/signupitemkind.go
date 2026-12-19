// Package signupitemkind names the kinds of Sign-up item.
package signupitemkind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what a Sign-up item asks of a person.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Kind string

const (
	RequiredAcceptance Kind = "required_acceptance"
	OptionalConsent    Kind = "optional_consent"
	Notice             Kind = "notice"
)

// kindOrder is every Kind, in the order of the closed list.
var kindOrder = closedset.Order[Kind]{
	RequiredAcceptance: 0,
	OptionalConsent:    1,
	Notice:             2,
}

// Values is every Kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string { return kindOrder.Values() }

// Package organizationrole names the roles a User may have in an Organization (ADR 0411).
package organizationrole

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Role is what a User may do in an Organization; most have neither.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Role string

const (
	// Owner is the Organization Owner, who may do what a Billing member may.
	Owner Role = "owner"
	// BillingMember opens the Billing page and nothing else.
	BillingMember Role = "billing_member"
)

// roleOrder is every Role, in the order of the closed list.
var roleOrder = closedset.Order[Role]{
	Owner:         0,
	BillingMember: 1,
}

// Values is every Role as a string, for the ent enum columns typed with it.
func (Role) Values() []string { return roleOrder.Values() }

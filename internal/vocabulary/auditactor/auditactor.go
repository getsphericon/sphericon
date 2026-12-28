// Package auditactor names what wrote an audit entry: the kinds of actor the audit trail stores.
package auditactor

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what acted: the actor of an audit entry.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Kind string

const (
	User     Kind = "user"
	APIToken Kind = "api_token"
	// OrganizationToken is an Organization token (ADR 0412).
	OrganizationToken Kind = "organization_token"
	Staff             Kind = "staff"
	Service           Kind = "service"
	System            Kind = "system"
)

// kindOrder is every Kind, in the order of the closed list.
var kindOrder = closedset.Order[Kind]{
	User:              0,
	APIToken:          1,
	OrganizationToken: 2,
	Staff:             3,
	Service:           4,
	System:            5,
}

// Values is every Kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string { return kindOrder.Values() }

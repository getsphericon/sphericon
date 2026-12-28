// Package auditcredential names the credential an audit entry's actor used, as the audit trail stores it.
package auditcredential

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is the credential an actor used.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Kind string

const (
	Session         Kind = "session"
	PersonalToken   Kind = "personal_token"
	AgentConnection Kind = "agent_connection"
	APIToken        Kind = "api_token"
	// OrganizationToken is an Organization token (ADR 0412).
	OrganizationToken Kind = "organization_token"
)

// kindOrder is every Kind, in the order of the closed list.
var kindOrder = closedset.Order[Kind]{
	Session:           0,
	PersonalToken:     1,
	AgentConnection:   2,
	APIToken:          3,
	OrganizationToken: 4,
}

// Values is every Kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string { return kindOrder.Values() }

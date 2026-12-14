// Package authorkind names who wrote a change to an authored object (GLOSSARY: Author, ADR 0132):
// the one list the author tables store and the contracts' AuthorKind carries. It is a leaf, so the
// ent schema types the author tables' kind with it.
package authorkind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what wrote a change.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md). A new kind (ADR 0139's
// assistant) is added by adding its constant, then following the lint errors, which name order
// below among the tables and switches that do not list it, and those of `mise run generate`, where
// goverter maps it to the contract's AuthorKind.
type Kind string

const (
	// User is a User in the app, in their own session.
	User Kind = "user"
	// APIToken is the Workspace's API token, or a User's Personal token, named with its User.
	APIToken Kind = "api_token"
	// AgentConnection is an Agent connection, named with the User it acts for and its client's self-declared
	// name and host.
	AgentConnection Kind = "agent_connection"
)

// order is every kind, in the order of the closed list.
var order = closedset.Order[Kind]{User: 0, APIToken: 1, AgentConnection: 2}

// Values is every kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string { return order.Values() }

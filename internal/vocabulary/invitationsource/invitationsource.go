// Package invitationsource names what an Invitation was made from, which says who may renew it and
// while whose right it works (ADR 0411).
package invitationsource

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Source is where an Invitation was made.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Source string

const (
	// Workspace is an Invitation made on a Workspace's team: it works while its author may invite
	// there (ADR 0354).
	Workspace Source = "workspace"
	// Organization is one made from the Organization: it works while its author is an Organization
	// Owner.
	Organization Source = "organization"
	// Token is one made with an Organization token (ADR 0412): it works while the token does.
	Token Source = "token"
)

// sourceOrder is every Source, in the order of the closed list.
var sourceOrder = closedset.Order[Source]{
	Workspace:    0,
	Organization: 1,
	Token:        2,
}

// Values is every Source as a string, for the ent enum columns typed with it.
func (Source) Values() []string { return sourceOrder.Values() }

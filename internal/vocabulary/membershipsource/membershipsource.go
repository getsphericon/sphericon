// Package membershipsource names how a person became a member of a Workspace.
package membershipsource

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Source is how a Membership came to be.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Source string

const (
	Creator    Source = "creator"
	Invitation Source = "invitation"
	Domain     Source = "domain"
	Link       Source = "link"
	// Organization is an Organization Owner who made themself an Owner (ADR 0411).
	Organization Source = "organization"
)

// sourceOrder is every Source, in the order of the closed list.
var sourceOrder = closedset.Order[Source]{
	Creator:      0,
	Invitation:   1,
	Domain:       2,
	Link:         3,
	Organization: 4,
}

// Values is every Source as a string, for the ent enum columns typed with it.
func (Source) Values() []string { return sourceOrder.Values() }

// Package suspensionactor names who suspended a Workspace.
package suspensionactor

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what suspended a Workspace.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Kind string

const (
	System Kind = "system"
	CLI    Kind = "cli"
	Staff  Kind = "staff"
)

// kindOrder is every Kind, in the order of the closed list.
var kindOrder = closedset.Order[Kind]{
	System: 0,
	CLI:    1,
	Staff:  2,
}

// Values is every Kind as a string, for the ent enum columns typed with it.
func (Kind) Values() []string { return kindOrder.Values() }

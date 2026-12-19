// Package signupchoice names the Instance's sign-up setting as Staff stores it.
package signupchoice

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Choice is the stored sign-up choice: the mode's default or an override.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Choice string

const (
	ModeDefault Choice = "mode_default"
	Open        Choice = "open"
	Closed      Choice = "closed"
)

// choiceOrder is every Choice, in the order of the closed list.
var choiceOrder = closedset.Order[Choice]{
	ModeDefault: 0,
	Open:        1,
	Closed:      2,
}

// Values is every Choice as a string, for the ent enum columns typed with it.
func (Choice) Values() []string { return choiceOrder.Values() }

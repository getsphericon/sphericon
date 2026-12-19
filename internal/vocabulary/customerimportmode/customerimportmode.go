// Package customerimportmode names which customers a Connection imports. It is a leaf, so an ent schema
// can type a column with it.
package customerimportmode

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Mode is which customers a Connection imports from its provider.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type Mode string

const (
	Disabled Mode = "disabled"
	All      Mode = "all"
	Manual   Mode = "manual"
)

// order is every member of Mode, in the order they are listed.
var order = closedset.Order[Mode]{Disabled: 0, All: 1, Manual: 2}

// Modes is every member of Mode, in order.
func Modes() []Mode { return order.Members() }

// Values is every member of Mode, as an ent enum column takes them.
func (Mode) Values() []string { return order.Values() }

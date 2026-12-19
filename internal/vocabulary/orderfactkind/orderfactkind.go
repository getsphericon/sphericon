// Package orderfactkind names what a financial fact of an Order is: the purchase, a change of it, a
// refund or a cancellation. An Order's retained facts and the Movements derived from them store the
// same set, so both ent columns are typed with it and no conversion between them is needed. It is a
// leaf, so the ent schema can type a column with it.
package orderfactkind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what a financial fact of an Order is.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new kind is added by adding
// its constant, then following the lint errors.
type Kind string

const (
	// Completed is the original purchase.
	Completed Kind = "completed"
	// Updated changes the total of the purchase.
	Updated Kind = "updated"
	// Refunded gives an amount back.
	Refunded Kind = "refunded"
	// Cancelled voids the purchase.
	Cancelled Kind = "cancelled"
)

// order is every kind, in the order of the column's values.
var order = closedset.Order[Kind]{Completed: 0, Updated: 1, Refunded: 2, Cancelled: 3}

// Values is every kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }

// Package dealturnkind names how a CRM's deal turned (ADR 0426): into Won or out of it. It is a leaf, so the
// ent schema can type a column with it.
package dealturnkind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is how a deal turned.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Kind string

const (
	// Won is a winning: each one is an Order of its own.
	Won Kind = "won"
	// Left is a deal that is won no more, which ends the winning before it.
	Left Kind = "left"
)

var order = closedset.Order[Kind]{Won: 0, Left: 1}

// Values is every kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }

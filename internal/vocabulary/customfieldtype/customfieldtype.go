// Package customfieldtype names what a Custom field holds: the type its values are stored and read in. It is a leaf, so the ent schema types the column with it.
package customfieldtype

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Type is the type of a Custom field's values.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Type string

const (
	// String is text.
	String Type = "string"
	// Number is a number.
	Number Type = "number"
	// Bool is a boolean.
	Bool Type = "bool"
	// Datetime is a point in time.
	Datetime Type = "datetime"
)

var order = closedset.Order[Type]{String: 0, Number: 1, Bool: 2, Datetime: 3}

// Values is every Type as a string, for the ent enum column typed with it.
func (Type) Values() []string { return order.Values() }

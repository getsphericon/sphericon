// Package customfieldtype names what a Custom field holds: the type its values are stored and read in. It is a leaf, so the ent schema types the column with it.
package customfieldtype

import (
	"time"

	"github.com/getsphericon/sphericon/internal/vocabulary/closedset"
	"github.com/getsphericon/sphericon/libs/calendar/localcalendar"
)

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

// IsDatetime reports whether value is one a datetime Custom field reads: a string in one of the ISO
// forms of a date (localcalendar.ISODate, #817). A value of another JSON type is none.
func IsDatetime(value any) bool {
	_, ok := DateIn(value, time.UTC)
	return ok
}

// DateIn is the calendar date of a datetime Custom field's value, read in the Workspace time zone
// (ADR 0087), and false when the value is none (IsDatetime).
func DateIn(value any, workspace *time.Location) (localcalendar.Date, bool) {
	s, ok := value.(string)
	if !ok {
		return localcalendar.Date{}, false
	}
	return localcalendar.ISODate(s, workspace)
}

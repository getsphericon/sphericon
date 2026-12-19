// Package downloadpurpose names what a Download link serves.
package downloadpurpose

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Purpose is what a Download link serves.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type Purpose string

const (
	ContactsExport Purpose = "contacts_export"
	ImportReport   Purpose = "import_report"
)

// purposeOrder is every Purpose, in the order of the closed list.
var purposeOrder = closedset.Order[Purpose]{
	ContactsExport: 0,
	ImportReport:   1,
}

// Values is every Purpose as a string, for the ent enum columns typed with it.
func (Purpose) Values() []string { return purposeOrder.Values() }

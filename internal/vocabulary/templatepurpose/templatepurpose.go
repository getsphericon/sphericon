// Package templatepurpose names what an email Template is for (GLOSSARY: Template, ADR 0255): the
// one list the Template's column stores and the contracts' TemplatePurpose carries. It is a leaf, so
// the ent schema types the column with it.
package templatepurpose

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Purpose is what a Template is written for, chosen when it is created and never changed.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new purpose is added by adding
// its constant, then following the lint errors and those of `mise run generate`.
type Purpose string

const (
	// Marketing is a Template a Broadcast or an Automation's email step copies; it carries the footer.
	Marketing Purpose = "marketing"
	// Transactional is a Template a Transactional send references; it has no footer.
	Transactional Purpose = "transactional"
)

// order is every purpose, in the order of the closed list.
var order = closedset.Order[Purpose]{Marketing: 0, Transactional: 1}

// Valid says whether p is one of the purposes.
func (p Purpose) Valid() bool { return order.Has(p) }

// Values is every purpose as a string, for the ent enum column typed with it.
func (Purpose) Values() []string { return order.Values() }

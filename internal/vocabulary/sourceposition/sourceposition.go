// Package sourceposition names which Source of a Contact a row is (GLOSSARY: Source, ADR 0425). It is a leaf, so the ent schema types the column with it.
package sourceposition

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Position is the first or the last.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Position string

const (
	// First is the earliest Source seen of the Contact, a direct one included.
	First Position = "first"
	// Last is the latest one that is not direct, or the latest direct one when there is no other.
	Last Position = "last"
)

// Positions is every Position.
var Positions = closedset.Order[Position]{First: 0, Last: 1}

// Values is every Position as a string, for the ent enum column typed with it.
func (Position) Values() []string { return Positions.Values() }

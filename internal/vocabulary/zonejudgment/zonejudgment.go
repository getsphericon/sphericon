// Package zonejudgment names how a Sending window judged a message (ADR 0134): by the zones the
// recipient may be in. It is a leaf, so an ent schema can type a column with it.
package zonejudgment

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Judgment is how a Sending window judged a message, by the zones its recipient may be in.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type Judgment string

const (
	// Unjudged: no window held the message.
	Unjudged Judgment = "unjudged"
	// NoZone: a window held it but the recipient is in no zone.
	NoZone Judgment = "no_zone"
	// OneZone: the recipient may be in a single zone.
	OneZone Judgment = "one_zone"
	// SeveralZones: the window had to be open in more than one zone.
	SeveralZones Judgment = "several_zones"
)

// order is every member of Judgment, in the order they are listed.
var order = closedset.Order[Judgment]{Unjudged: 0, NoZone: 1, OneZone: 2, SeveralZones: 3}

// All is every member of Judgment, in order.
func All() []Judgment { return order.Members() }

// Values is every member of Judgment, as an ent enum column takes them.
func (Judgment) Values() []string { return order.Values() }

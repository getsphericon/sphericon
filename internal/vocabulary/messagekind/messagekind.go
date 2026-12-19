// Package messagekind names which surface asked for an Outbound message: the kind a message is
// stored with and a send policy decides over. It is a leaf, so an ent schema can type a column with it.
// A Test send is a surface (messagesurface) but never an Outbound message, so it is no kind.
package messagekind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is the surface that asked for an Outbound message.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type Kind string

const (
	Broadcast     Kind = "broadcast"
	Automation    Kind = "automation"
	Transactional Kind = "transactional"
	Confirmation  Kind = "confirmation"
	Preference    Kind = "preference"
)

// order is every member of Kind, in the order they are listed.
var order = closedset.Order[Kind]{Broadcast: 0, Automation: 1, Transactional: 2, Confirmation: 3, Preference: 4}

// All is every member of Kind, in order.
func All() []Kind { return order.Members() }

// Values is every member of Kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }

// Package ordersubscription names where a Connection's subscription to its provider's orders stands.
// It is a leaf, so an ent schema can type a column with it.
package ordersubscription

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is where a Connection's order subscription stands.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type State string

const (
	Inactive    State = "inactive"
	Registering State = "registering"
	Active      State = "active"
	Releasing   State = "releasing"
)

// order is every member of State, in the order they are listed.
var order = closedset.Order[State]{Inactive: 0, Registering: 1, Active: 2, Releasing: 3}

// All is every member of State, in order.
func All() []State { return order.Members() }

// Values is every member of State, as an ent enum column takes them.
func (State) Values() []string { return order.Values() }

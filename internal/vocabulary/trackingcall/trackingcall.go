// Package trackingcall names the calls of the tracker and the API a tracking attempt records. It is a
// leaf, so an ent schema can type a column with it.
package trackingcall

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Call is the call of the tracker or the API a tracking attempt came through.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type Call string

const (
	Event    Call = "event"
	Identify Call = "identify"
	Group    Call = "group"
	Alias    Call = "alias"
)

// order is every member of Call, in the order they are listed.
var order = closedset.Order[Call]{Event: 0, Identify: 1, Group: 2, Alias: 3}

// All is every member of Call, in order.
func All() []Call { return order.Members() }

// Values is every member of Call, as an ent enum column takes them.
func (Call) Values() []string { return order.Values() }

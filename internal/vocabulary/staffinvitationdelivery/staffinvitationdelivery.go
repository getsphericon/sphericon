// Package staffinvitationdelivery names the delivery states of a Staff invitation's link.
package staffinvitationdelivery

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is where the delivery of a Staff invitation's current link stands.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a member is added by adding its
// constant and its place in order, then following the lint errors.
type State string

const (
	Copy   State = "copy"
	Queued State = "queued"
	Sent   State = "sent"
	Failed State = "failed"
)

// stateOrder is every State, in the order of the closed list.
var stateOrder = closedset.Order[State]{
	Copy:   0,
	Queued: 1,
	Sent:   2,
	Failed: 3,
}

// Values is every State as a string, for the ent enum columns typed with it.
func (State) Values() []string { return stateOrder.Values() }

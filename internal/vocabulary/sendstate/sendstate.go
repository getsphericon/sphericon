// Package sendstate names where a Broadcast stands in its send. It is a leaf, so the ent schema types its column with it.
package sendstate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// SendState is where a Broadcast stands in its send: a draft, scheduled for a time, sending, or how it ended.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new send state is added by
// adding its constant, then following the lint errors, which name sendStateOrder below among the tables and
// switches that do not list it.
type SendState string

const (
	SendStateDraft     SendState = "draft"
	SendStateScheduled SendState = "scheduled"
	SendStateSending   SendState = "sending"
	SendStateSent      SendState = "sent"
	SendStateFailed    SendState = "failed"
	SendStateCancelled SendState = "cancelled"
)

// sendStateOrder is every send state, in the order its column lists them.
var sendStateOrder = closedset.Order[SendState]{
	SendStateDraft:     0,
	SendStateScheduled: 1,
	SendStateSending:   2,
	SendStateSent:      3,
	SendStateFailed:    4,
	SendStateCancelled: 5,
}

// Values is every send state, as an ent enum column takes them.
func (SendState) Values() []string { return sendStateOrder.Values() }

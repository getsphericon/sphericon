// Package webhookdisabled names why a webhook endpoint is off (ADR 0039). It is a leaf, so the ent schema types its column
// with it.
package webhookdisabled

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Reason is why a webhook endpoint is off: an owner turned it off, the receiver answered 410, or deliveries
// failed for longer than the window.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new reason is added by
// adding its constant, then following the lint errors, which name reasonOrder below among the tables and
// switches that do not list it.
type Reason string

const (
	ReasonOwner             Reason = "owner"
	ReasonGone              Reason = "gone"
	ReasonPersistentFailure Reason = "persistent_failure"
)

// reasonOrder is every reason, in the order its column lists them.
var reasonOrder = closedset.Order[Reason]{
	ReasonOwner:             0,
	ReasonGone:              1,
	ReasonPersistentFailure: 2,
}

// Values is every reason, as an ent enum column takes them.
func (Reason) Values() []string { return reasonOrder.Values() }

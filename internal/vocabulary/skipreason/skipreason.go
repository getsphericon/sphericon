// Package skipreason names why an Outbound send is Skipped (GLOSSARY: Outcome, ADR 0178): the one
// closed list of reasons a send is final for its Destination, which the Outbound message stores and
// the contracts' SkippedReason carries. It is a leaf, so the ent schema types its column with it.
// Send-eligibility gives the first six; Outbound send the rest.
package skipreason

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Reason is why a send is Skipped.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new reason is added by adding
// its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it, and TestEveryReasonHasItsColumnInTheFigures.
type Reason string

// The reasons Send-eligibility gives a Destination (ADR 0001, 0013, 0077, 0163, 0428).
const (
	// Suppressed: the Destination is on the Workspace's Suppression list.
	Suppressed Reason = "suppressed"
	// UnsubscribedEverything: the Destination unsubscribed from everything on the Channel.
	UnsubscribedEverything Reason = "unsubscribed_everything"
	// UnsubscribedSource: the Destination unsubscribed from the message's Sending source.
	UnsubscribedSource Reason = "unsubscribed_source"
	// ControlGroup: the message is marketing and its Contact is in the Workspace's Control group,
	// which receives none (ADR 0163).
	ControlGroup Reason = "control_group"
	// NoConfirmation: the Channel asks for a Confirmation the Destination does not have.
	NoConfirmation Reason = "no_confirmation"
	// AddressNotVerified: the message is marketing email, the Workspace sends it only to a Verified
	// address, and this one is not (ADR 0428).
	AddressNotVerified Reason = "address_not_verified"
)

// The reasons Outbound send gives a send.
const (
	// NoDestination: the Contact has no Destination on the Channel (no address, no Binding), so
	// there is nothing to send to (ADR 0081).
	NoDestination Reason = "no_destination"
	// ContactErased: the send's Contact was erased after it was queued (ADR 0021); nothing is
	// recorded for it.
	ContactErased Reason = "contact_erased"
	// NoLocalTime: no moment of the week is open in every zone that may be the recipient's, so a
	// marketing SMS cannot wait for its Sending window (ADR 0134).
	NoLocalTime Reason = "no_local_time"
	// FrequencyCap: the Destination is over its Frequency cap (ADR 0137, 0178).
	FrequencyCap Reason = "frequency_cap"
)

// order is every reason, Send-eligibility's first.
var order = closedset.Order[Reason]{
	Suppressed: 0, UnsubscribedEverything: 1, UnsubscribedSource: 2, ControlGroup: 3, NoConfirmation: 4,
	AddressNotVerified: 5, NoDestination: 6, ContactErased: 7, NoLocalTime: 8, FrequencyCap: 9,
}

// All is every reason, in the order of the closed list.
func All() []Reason { return order.Members() }

// Values is every reason, as an ent enum column takes them.
func (Reason) Values() []string { return order.Values() }

// Parse reads s as a Reason, the one way a stored or received string becomes one: ok is false for
// a value that names none.
func Parse(s string) (Reason, bool) { return order.Parse(s) }

// Listed is the reason a read gives for a stored one: r when the closed list names it, else nil.
func Listed(r *Reason) *Reason { return order.Listed(r) }

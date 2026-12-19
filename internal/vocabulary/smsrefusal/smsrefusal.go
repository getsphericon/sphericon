// Package smsrefusal names whom a refusal of an SMS provider concerns (ADR 0079): the closed list a
// provider's adapter reads from its error code or failure kind, so that the send path and the
// reading of a delivery report take their course from it and never read a provider's codes. It is a
// leaf: the facts of the Inbound adapters, the send path and the classifiers all name it.
package smsrefusal

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Refusal is whom a refusal of the provider concerns, as the provider's adapter reads its error
// code.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new refusal is added by adding
// its constant, then following the lint errors, which name order below among the tables and
// switches that do not list it.
type Refusal string

const (
	// Account concerns the account: the credentials, an account that is not active, a sender the
	// account cannot use. Every send through the Integration would get it.
	Account Refusal = "account"
	// Rate is a rate signal: too many calls, a full queue. A later send gets past it.
	Rate Refusal = "rate"
	// Destination concerns the number alone: invalid, or not reachable from the sender.
	Destination Refusal = "destination"
	// OptedOut says the person stopped the sender's messages at the provider (texted STOP to it
	// there): the number's Channel-wide opt-out (ADR 0077), and the message is Skipped.
	OptedOut Refusal = "opted_out"
	// DeadNumber says the number reaches no handset: it does not exist or is not a mobile number. It
	// is suppressed like a hard bounce.
	DeadNumber Refusal = "dead_number"
	// Content means the provider refused the text for its content.
	Content Refusal = "content"
	// Ambiguous tells nothing of whom it concerns (an unknown code): it is recorded on the message
	// only, so a transient problem never suppresses a real person.
	Ambiguous Refusal = "ambiguous"
	// Transient is a failure of the provider itself (a 5xx), which a retry may get past.
	Transient Refusal = "transient"
)

// order is every refusal.
var order = closedset.Order[Refusal]{
	Account: 0, Rate: 1, Destination: 2, OptedOut: 3, DeadNumber: 4, Content: 5, Ambiguous: 6, Transient: 7,
}

// All is every refusal, in the order of the closed list.
func All() []Refusal { return order.Members() }

// Parse reads s as a Refusal, the one way a received string becomes one: ok is false for a value
// that names none.
func Parse(s string) (Refusal, bool) { return order.Parse(s) }

// Package smsrefusal names whom a refusal of an SMS provider concerns (ADR 0079): the closed list a
// provider's adapter reads from its error code or failure kind, so that the send path and the
// reading of a delivery report take their course from it and never read a provider's codes. It is a
// leaf: the facts of the Inbound adapters, the send path and the classifiers all name it.
package smsrefusal

// Refusal is whom a refusal of the provider concerns, as the provider's adapter reads its error
// code.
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
)

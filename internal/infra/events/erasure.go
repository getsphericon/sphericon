package events

// Erasure is what a Contact's Erasure does with an Event row (ADR 0021).
type Erasure int

const (
	// ErasureDeleted deletes the Event.
	ErasureDeleted Erasure = iota + 1
	// ErasureKept keeps the Event as an anonymous row, without the Contact, its destination and its
	// personal properties.
	ErasureKept
)

// ErasurePolicy is what every Projected event declares, so Erasure never guesses (Registry.Validate
// refuses a Projected event without it). Kept: email's and the other Channels' delivery facts,
// which the deliverability and engagement figures count. Deleted: a customer's own (tracked, not
// ours to keep), marketing.confirmed and sms.confirmed (consent proof for a person who is gone),
// the returns email.resubscribed and telegram.resubscribed (proof like a Confirmation's),
// telegram.received and sms.received (the person's own words) and the Contact's own changes and contact.opt_outs_carried (the new destination of a changed address). The
// other telegram.* System events are kept like email's, bound and unbound included: they say a
// Contact's chat came and went, and with the Contact and the Destination dropped they are counts; the sms.*
// ones are kept like their email twins, and contact.consent_superseded like an unsubscribe. An
// Engagement tracking refusal is kept like an unsubscribe and its grant deleted like a
// Confirmation's proof (ADR 0120).
type ErasurePolicy interface {
	OnErasure() Erasure
}

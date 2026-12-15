package events

// ErasureKept is an optional capability of a Projected event whose Event row a Contact's Erasure
// keeps as an anonymous row (ADR 0021), without the Contact, its destination and its personal
// properties: email's and the other Channels' delivery facts, which the deliverability and
// engagement figures count. Every other Event is deleted: a customer's own (tracked, not ours to
// keep), marketing.confirmed and sms.confirmed (consent proof for a person who is gone), the
// returns email.resubscribed and telegram.resubscribed (proof like a Confirmation's),
// telegram.received and sms.received (the person's own words) and the Contact's own changes. The
// other telegram.* System events are kept like email's, bound and unbound included: they say a
// Contact's chat came and went, and with the Contact and the Destination dropped they are counts; the sms.*
// ones are kept like their email twins, and contact.consent_superseded like an unsubscribe. An
// Engagement tracking refusal is kept like an unsubscribe and its grant deleted like a
// Confirmation's proof (ADR 0120).
type ErasureKept interface {
	KeptOnErasure()
}

func (*ContactCreated) KeptOnErasure()           {}
func (*EmailEngagement) KeptOnErasure()          {}
func (*EmailDelivery) KeptOnErasure()            {}
func (*BindingChange) KeptOnErasure()            {}
func (*TelegramSent) KeptOnErasure()             {}
func (*TelegramClicked) KeptOnErasure()          {}
func (*TelegramUnsubscribed) KeptOnErasure()     {}
func (*SmsSent) KeptOnErasure()                  {}
func (*SmsDelivery) KeptOnErasure()              {}
func (*SmsClicked) KeptOnErasure()               {}
func (*SmsUnsubscribed) KeptOnErasure()          {}
func (*ConsentSuperseded) KeptOnErasure()        {}
func (*EngagementTrackingDenied) KeptOnErasure() {}

// KeptOnErasure reports whether a Contact's Erasure keeps an Event of action as an anonymous row
// (ErasureKept) rather than deleting it; a customer's own action is never kept.
func KeptOnErasure(action string) bool {
	r := current()
	r.derive()
	return r.kept[action]
}

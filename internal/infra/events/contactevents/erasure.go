package contactevents

// The Events of the contacts context whose row a Contact's Erasure keeps as an anonymous row
// (events.ErasureKept): the opt-outs and the refusals, which the figures count. Every other Event
// of the context is deleted.

func (*ContactCreated) KeptOnErasure()           {}
func (*BindingChange) KeptOnErasure()            {}
func (*TelegramUnsubscribed) KeptOnErasure()     {}
func (*SmsUnsubscribed) KeptOnErasure()          {}
func (*EmailUnsubscribed) KeptOnErasure()        {}
func (*ConsentSuperseded) KeptOnErasure()        {}
func (*EngagementTrackingDenied) KeptOnErasure() {}

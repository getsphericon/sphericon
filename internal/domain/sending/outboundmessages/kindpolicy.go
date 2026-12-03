package outboundmessages

// kindPolicy is what a message of its kind may be made to do by the limits on the way out: count
// and wait under the limits of one recipient (ADR 0178), and be deferred by the limits of the
// sender (ADR 0023). Each Ref states its own (Ref.policy), so a new kind of Outbound message does
// not compile until it says all three. A Test send is no Outbound message (it never reaches Send)
// and has none.
type kindPolicy struct {
	// counts: the message takes a place under the Frequency cap of each Destination it is claimed for.
	counts bool
	// waits: the Frequency cap and the Sending window hold the message back.
	waits bool
	// defers: a spent Provider limit or Send cap, or a provider's "too fast", is a Deferral of the
	// message. One that does not defer spends both buckets without waiting, and a provider's "too
	// fast" is a retryable error for its caller.
	defers bool
}

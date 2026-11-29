package outboundmessages

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
)

// IsTracked is whether an Outbound message is tracked (ADR 0120): its render decided it goes out
// tracked and its tracking was not withdrawn since. A message no render decided is untracked.
func IsTracked(msg *ent.OutboundMessage) bool {
	return msg.Tracked && msg.TrackingWithdrawnAt == nil
}

// TrackedMessages is IsTracked as a predicate: the messages that went out tracked and whose
// tracking was not withdrawn.
func TrackedMessages() predicate.OutboundMessage {
	return outboundmessage.And(outboundmessage.Tracked(true), outboundmessage.TrackingWithdrawnAtIsNil())
}

// UntrackedMessages is TrackedMessages' complement: the messages no render decided, that went out
// untracked, or whose tracking was withdrawn since.
func UntrackedMessages() predicate.OutboundMessage {
	return outboundmessage.Not(TrackedMessages())
}

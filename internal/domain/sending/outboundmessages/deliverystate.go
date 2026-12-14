package outboundmessages

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
)

// DeliveryState is where a message is in its delivery: what the send decided, and for a sent one
// what the provider reported since. The values are the contract's `MessageDeliveryState`.
type DeliveryState string

// The members of DeliveryState.
const (
	// DeliveryPending: claimed, the provider has not answered yet.
	DeliveryPending DeliveryState = "pending"
	// DeliverySent: the provider accepted the message; no report of its delivery has come.
	DeliverySent DeliveryState = "sent"
	// DeliveryDelivered: the provider reported the message delivered.
	DeliveryDelivered DeliveryState = "delivered"
	// DeliveryBounced: the provider reported the message bounced.
	DeliveryBounced DeliveryState = "bounced"
	// DeliverySkipped: not sent, for good.
	DeliverySkipped DeliveryState = "skipped"
	// DeliveryFailed: failed for good.
	DeliveryFailed DeliveryState = "failed"
	// DeliveryUnconfirmed: handed to the provider, whose answer never came (ADR 0245): it may or may
	// not have gone out, and is never sent again.
	DeliveryUnconfirmed DeliveryState = "unconfirmed"
)

// DeliveryStateOf is where m is in its delivery. A bounce is final, so it wins over a delivery
// report that came first.
func DeliveryStateOf(m *ent.OutboundMessage) DeliveryState {
	switch m.DeliveryState {
	case outboundmessage.DeliveryStatePending:
		return DeliveryPending
	case outboundmessage.DeliveryStateSkipped:
		return DeliverySkipped
	case outboundmessage.DeliveryStateFailed:
		return DeliveryFailed
	case outboundmessage.DeliveryStateUnconfirmed:
		return DeliveryUnconfirmed
	case outboundmessage.DeliveryStateSent:
		// What the provider reported since the send.
		switch {
		case m.BouncedAt != nil:
			return DeliveryBounced
		case m.DeliveredAt != nil:
			return DeliveryDelivered
		}
		return DeliverySent
	}
	// A state outside the enum (a zero value) is not a delivery that went out.
	return DeliveryPending
}

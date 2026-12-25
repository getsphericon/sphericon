package outboundmessages

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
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
	// DeliveryUndelivered: the provider reported that the message did not reach the person (SMS).
	DeliveryUndelivered DeliveryState = "undelivered"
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
	case deliverystate.Pending:
		return DeliveryPending
	case deliverystate.Skipped:
		return DeliverySkipped
	case deliverystate.Failed:
		return DeliveryFailed
	case deliverystate.Unconfirmed:
		return DeliveryUnconfirmed
	case deliverystate.Sent:
		// What the provider reported since the send.
		switch {
		case m.BouncedAt != nil:
			return DeliveryBounced
		case m.UndeliveredAt != nil:
			return DeliveryUndelivered
		case m.DeliveredAt != nil:
			return DeliveryDelivered
		}
		return DeliverySent
	}
	// A state outside the enum (a zero value) is not a delivery that went out.
	return DeliveryPending
}

// inDeliveryState keeps the messages DeliveryStateOf answers state for, so a list narrowed to a state
// holds exactly the messages that show it.
func inDeliveryState(state DeliveryState) predicate.OutboundMessage {
	sent := outboundmessage.DeliveryStateEQ(deliverystate.Sent)
	switch state {
	case DeliveryBounced:
		return outboundmessage.And(sent, outboundmessage.BouncedAtNotNil())
	case DeliveryUndelivered:
		return outboundmessage.And(sent, outboundmessage.BouncedAtIsNil(), outboundmessage.UndeliveredAtNotNil())
	case DeliveryDelivered:
		return outboundmessage.And(sent, outboundmessage.BouncedAtIsNil(), outboundmessage.UndeliveredAtIsNil(), outboundmessage.DeliveredAtNotNil())
	case DeliverySent:
		return outboundmessage.And(sent, outboundmessage.BouncedAtIsNil(), outboundmessage.UndeliveredAtIsNil(), outboundmessage.DeliveredAtIsNil())
	case DeliveryPending, DeliverySkipped, DeliveryFailed, DeliveryUnconfirmed:
		// Decided by the send alone, and stored under the same name.
	}
	return outboundmessage.DeliveryStateEQ(deliverystate.State(state))
}

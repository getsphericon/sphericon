package outboundmessages

import (
	"github.com/getsphericon/sphericon/ent"
	"github.com/getsphericon/sphericon/ent/outboundmessage"
)

// DeliveryStatus is where a message is in its delivery: what the send decided, and for a sent one
// what the provider reported since. The values are the contract's `MessageStatus`.
type DeliveryStatus string

// The members of DeliveryStatus.
const (
	// DeliveryPending: claimed, the provider has not answered yet.
	DeliveryPending DeliveryStatus = "pending"
	// DeliverySent: the provider accepted the message; no report of its delivery has come.
	DeliverySent DeliveryStatus = "sent"
	// DeliveryDelivered: the provider reported the message delivered.
	DeliveryDelivered DeliveryStatus = "delivered"
	// DeliveryBounced: the provider reported the message bounced.
	DeliveryBounced DeliveryStatus = "bounced"
	// DeliverySkipped: not sent, for good.
	DeliverySkipped DeliveryStatus = "skipped"
	// DeliveryFailed: failed for good.
	DeliveryFailed DeliveryStatus = "failed"
)

// DeliveryStatusOf is where m is in its delivery. A bounce is final, so it wins over a delivery
// report that came first.
func DeliveryStatusOf(m *ent.OutboundMessage) DeliveryStatus {
	switch m.Status {
	case outboundmessage.StatusPending:
		return DeliveryPending
	case outboundmessage.StatusSkipped:
		return DeliverySkipped
	case outboundmessage.StatusFailed:
		return DeliveryFailed
	case outboundmessage.StatusSent:
		// What the provider reported since the send.
		switch {
		case m.BouncedAt != nil:
			return DeliveryBounced
		case m.DeliveredAt != nil:
			return DeliveryDelivered
		}
		return DeliverySent
	}
	return DeliverySent
}

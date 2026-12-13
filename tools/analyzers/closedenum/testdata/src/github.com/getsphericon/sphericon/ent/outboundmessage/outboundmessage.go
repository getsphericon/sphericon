// Package outboundmessage stands in for the ent package of the Outbound message.
package outboundmessage

type DeliveryState string

const (
	DeliveryStatePending DeliveryState = "pending"
	DeliveryStateSent    DeliveryState = "sent"
	DeliveryStateSkipped DeliveryState = "skipped"
	DeliveryStateFailed  DeliveryState = "failed"
)

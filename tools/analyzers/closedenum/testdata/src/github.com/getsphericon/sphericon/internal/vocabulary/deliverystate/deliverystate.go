// Package deliverystate stands in for the vocabulary type of an Outbound message's delivery state.
package deliverystate

type State string

const (
	Pending State = "pending"
	Sent    State = "sent"
	Skipped State = "skipped"
	Failed  State = "failed"
)

// Package handedover says which Outbound messages were handed to a provider: the Sent ones and the
// Unconfirmed ones, whose answer never came and which are never sent again (ADR 0245). Every cap
// counts them as one (the Provider limit, the Send cap, the Frequency cap) and every report counts
// them from when they were handed over; a place that names the states by hand misses the next one.
package handedover

import "github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"

// States is the delivery states of a message handed to a provider.
func States() []deliverystate.State {
	return []deliverystate.State{deliverystate.Sent, deliverystate.Unconfirmed}
}

// With is States and the others.
func With(others ...deliverystate.State) []deliverystate.State {
	return append(States(), others...)
}

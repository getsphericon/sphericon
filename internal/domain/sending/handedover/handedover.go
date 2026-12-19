// Package handedover says which Outbound messages were handed to a provider: the Sent ones and the
// Unconfirmed ones, whose answer never came and which are never sent again (ADR 0245). Every cap
// counts them as one (the Provider limit, the Send cap, the Frequency cap) and every report counts
// them from when they were handed over; a place that names the states by hand misses the next one.
package handedover

import (
	"github.com/getsphericon/sphericon/ent/outboundmessage"
	"github.com/getsphericon/sphericon/ent/predicate"
	"github.com/getsphericon/sphericon/internal/vocabulary/deliverystate"
	"github.com/getsphericon/sphericon/internal/vocabulary/messagekind"
)

// States is the delivery states of a message handed to a provider.
func States() []deliverystate.State {
	return []deliverystate.State{deliverystate.Sent, deliverystate.Unconfirmed}
}

// With is States and the others.
func With(others ...deliverystate.State) []deliverystate.State {
	return append(States(), others...)
}

// Counted matches the messages a provider took that count as sent: Sent and not Captured. A Captured
// message never left the app (a test send into the capture inbox), and an Unconfirmed one is never
// counted as accepted (GLOSSARY: Unconfirmed). Attention items, the domain advice, the Instance
// figures and the Usage all count a send by this one rule.
func Counted() predicate.OutboundMessage {
	return outboundmessage.And(
		outboundmessage.DeliveryStateEQ(deliverystate.Sent),
		outboundmessage.Captured(false),
	)
}

// MarketingKinds is the kinds of message that make up the marketing stream.
func MarketingKinds() []messagekind.Kind {
	return []messagekind.Kind{messagekind.Broadcast, messagekind.Automation}
}

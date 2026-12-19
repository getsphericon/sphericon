// Package inputtrust names how far an Event source input is believed: what its Events claim and what only a server may state. It is a leaf, so the ent schema types the column with it.
package inputtrust

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// State is how far the Events of an Event source input are trusted.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	// Claim is an input whose Events are claims of the page that sent them.
	Claim State = "claim"
	// ServerOnly is an input only a server may write.
	ServerOnly State = "server_only"
)

var order = closedset.Order[State]{Claim: 0, ServerOnly: 1}

// Values is every State as a string, for the ent enum column typed with it.
func (State) Values() []string { return order.Values() }

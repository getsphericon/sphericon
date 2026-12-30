// Package winnerpick decides whether the Winner of a Split test can be picked now (ADR 0152).
package winnerpick

import "github.com/getsphericon/sphericon/internal/vocabulary/sendstate"

// Test is what the decision reads of a Broadcast.
type Test struct {
	Variants  int
	SendState sendstate.State
	// Picked is whether it has its Winner: a pick is final.
	Picked bool
	// Archived is whether it is archived, which makes it read-only to its owner.
	Archived bool
}

// HasTest says whether the Broadcast has a Split test to pick a Winner of, picked or not: more than
// one Variant, and its test share going out or gone. A sent one has no rest left to wait, whatever its
// test share, and the pick only marks its Winner.
func (t Test) HasTest() bool {
	return t.Variants > 1 && (t.SendState == sendstate.Sending || t.SendState == sendstate.Sent)
}

// ByHand says whether a person can pick the Winner now.
func (t Test) ByHand() bool { return t.HasTest() && !t.Picked && !t.Archived }

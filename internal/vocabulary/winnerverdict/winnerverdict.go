// Package winnerverdict names how the Winner of a Split test was picked (ADR 0152). It is a leaf,
// so the ent schema types its column with it.
package winnerverdict

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Verdict is what is said of the Winner of a Split test, read once when it is picked and stored.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new verdict is added by adding
// its constant, then following the lint errors, which name verdictOrder below among the tables and
// switches that do not list it.
type Verdict string

const (
	// PickedByHand: a person picked the Winner, and nothing is said of significance.
	PickedByHand Verdict = "picked_by_hand"
	// Significant: at the test's end the leader was ahead of the runner-up at 95% confidence.
	Significant Verdict = "significant"
	// NoSignificantWinner: at the test's end the leader was ahead by less than that. It is still the
	// Variant the rest of the audience was sent.
	NoSignificantWinner Verdict = "no_significant_winner"
)

// verdictOrder is every verdict, in the order its column lists them.
var verdictOrder = closedset.Order[Verdict]{
	PickedByHand:        0,
	Significant:         1,
	NoSignificantWinner: 2,
}

// Values is every verdict, as an ent enum column takes them.
func (Verdict) Values() []string { return verdictOrder.Values() }

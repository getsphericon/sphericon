// Package segmentverdict names what an Automation observed of a Contact against a Segment: the verdict a segment observation
// stores. It is a leaf, so the ent schema types its column with it.
package segmentverdict

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Verdict is where a Contact stood against a Segment when it was evaluated.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new verdict is added by
// adding its constant, then following the lint errors, which name verdictOrder below among the tables and
// switches that do not list it.
type Verdict string

const (
	VerdictUnknown Verdict = "unknown"
	VerdictOutside Verdict = "outside"
	VerdictInside  Verdict = "inside"
)

// verdictOrder is every verdict, in the order its column lists them.
var verdictOrder = closedset.Order[Verdict]{
	VerdictUnknown: 0,
	VerdictOutside: 1,
	VerdictInside:  2,
}

// Values is every verdict, as an ent enum column takes them.
func (Verdict) Values() []string { return verdictOrder.Values() }

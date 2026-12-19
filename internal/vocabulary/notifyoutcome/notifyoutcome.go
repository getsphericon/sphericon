// Package notifyoutcome names how a Notify step ended. It is a leaf, so the ent schema types its column with it.
package notifyoutcome

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Outcome is how a Notify ended: queued (a Notice's event was published), or skipped with an
// automationstep.SkipReason.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new outcome is added by
// adding its constant, then following the lint errors, which name outcomeOrder below among the tables and
// switches that do not list it.
type Outcome string

const (
	OutcomeQueued  Outcome = "queued"
	OutcomeSkipped Outcome = "skipped"
)

// outcomeOrder is every outcome, in the order its column lists them.
var outcomeOrder = closedset.Order[Outcome]{
	OutcomeQueued:  0,
	OutcomeSkipped: 1,
}

// Values is every outcome, as an ent enum column takes them.
func (Outcome) Values() []string { return outcomeOrder.Values() }

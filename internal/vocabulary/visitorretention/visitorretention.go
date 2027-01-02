// Package visitorretention names how long a Workspace keeps a Visitor nobody identified (ADR 0215).
package visitorretention

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Period is how long after its last visit a Visitor with no Contact is kept, in calendar months.
//
// It is a closed enum (rule 19 of REVIEW.md): a member is added by adding its
// constant, its place in order and its months, then following the lint errors.
type Period string

const (
	OneMonth         Period = "1m"
	ThreeMonths      Period = "3m"
	SixMonths        Period = "6m"
	ThirteenMonths   Period = "13m"
	TwentyFiveMonths Period = "25m"
)

// periodOrder is every Period, the shortest first.
var periodOrder = closedset.Order[Period]{
	OneMonth:         0,
	ThreeMonths:      1,
	SixMonths:        2,
	ThirteenMonths:   3,
	TwentyFiveMonths: 4,
}

// Values is every Period as a string, for the ent enum columns typed with it.
func (Period) Values() []string { return periodOrder.Values() }

var months = map[Period]int{
	OneMonth:         1,
	ThreeMonths:      3,
	SixMonths:        6,
	ThirteenMonths:   13,
	TwentyFiveMonths: 25,
}

// Months is how many calendar months the Period lasts.
func (p Period) Months() int { return months[p] }

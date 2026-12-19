// Package entrypolicy names how an Automation enrolls a Contact again (ADR 0127). It is a leaf, so the ent schema types its
// column with it.
package entrypolicy

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// EntryPolicy is the Entry policy of the Event Trigger: once enrolls a Contact in the Automation at most once, ever;
// again enrolls it again once its previous Enrollment ended and the cooldown passed since that
// Enrollment began.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new entry policy is added by
// adding its constant, then following the lint errors, which name entryPolicyOrder below among the tables and
// switches that do not list it.
type EntryPolicy string

const (
	EntryPolicyOnce  EntryPolicy = "once"
	EntryPolicyAgain EntryPolicy = "again"
)

// entryPolicyOrder is every entry policy, in the order its column lists them.
var entryPolicyOrder = closedset.Order[EntryPolicy]{
	EntryPolicyOnce:  0,
	EntryPolicyAgain: 1,
}

// Values is every entry policy, as an ent enum column takes them.
func (EntryPolicy) Values() []string { return entryPolicyOrder.Values() }

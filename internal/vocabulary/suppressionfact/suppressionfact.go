// Package suppressionfact names what a Suppression stores: why a Destination is suppressed and who added it. It is a leaf, so the ent schema types the columns with it.
package suppressionfact

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Reason is why a Destination is suppressed.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Reason string

const (
	// Bounce is a hard bounce.
	Bounce Reason = "bounce"
	// SoftBounceRun is a run of soft bounces.
	SoftBounceRun Reason = "soft_bounce_run"
	// Complaint is a complaint of the person.
	Complaint Reason = "complaint"
	// Manual is a member's own suppression.
	Manual Reason = "manual"
)

var order = closedset.Order[Reason]{Bounce: 0, SoftBounceRun: 1, Complaint: 2, Manual: 3}

// Values is every Reason as a string, for the ent enum column typed with it.
func (Reason) Values() []string { return order.Values() }

// Origin is who added a Suppression.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Origin string

const (
	// OriginManual is a member.
	OriginManual Origin = "manual"
	// OriginProvider is a Provider's report.
	OriginProvider Origin = "provider"
	// OriginImported is an import.
	OriginImported Origin = "imported"
)

var originOrder = closedset.Order[Origin]{OriginManual: 0, OriginProvider: 1, OriginImported: 2}

// Values is every Origin as a string, for the ent enum column typed with it.
func (Origin) Values() []string { return originOrder.Values() }

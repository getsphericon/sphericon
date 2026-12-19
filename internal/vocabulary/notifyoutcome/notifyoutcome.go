// Package notifyoutcome names how a Notify step ended and why a skipped one did nothing. It is a leaf, so the ent schema types its column with it.
package notifyoutcome

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Outcome is how a Notify ended: queued (a Notice's event was published), or skipped with a
// SkipReason.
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

// SkipReason is why a skipped Notify did nothing, in the order of the checks: the column
// `notifies.skip_reason` keeps these four only, whatever the Automation step's own reasons are.
type SkipReason string

const (
	// SkipNoMembers: every chosen Member has left the Workspace.
	SkipNoMembers SkipReason = "no_members"
	// SkipNoSystemSender: the Instance has no outbound mail.
	SkipNoSystemSender SkipReason = "no_system_sender"
	// SkipNotifyCap: the Workspace's hourly cap of queued Notifies was reached.
	SkipNotifyCap SkipReason = "notify_cap"
	// SkipRenderFailed: the text cannot be rendered with this Contact's data.
	SkipRenderFailed SkipReason = "render_failed"
)

// skipReasonOrder is every reason, in the order its column lists them.
var skipReasonOrder = closedset.Order[SkipReason]{
	SkipNoMembers:      0,
	SkipNoSystemSender: 1,
	SkipNotifyCap:      2,
	SkipRenderFailed:   3,
}

// Values is every reason, as an ent enum column takes them.
func (SkipReason) Values() []string { return skipReasonOrder.Values() }

// Package runstate names where an Enrollment stands and how it ended: the progress state, exit reason and failure
// kind an Enrollment stores. They are leaves, so the ent schema types its columns with them.
package runstate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// ProgressState is where an Enrollment stands: active, or how it ended. exited: it left early (an unsubscribe, a
// suppression or an exit event mid-run), distinct from completing the sequence. goal_reached: the
// Contact did what the Automation was for (its goal event) before the steps ran out.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new progress state is added by
// adding its constant, then following the lint errors, which name progressStateOrder below among the tables and
// switches that do not list it.
type ProgressState string

const (
	ProgressStateActive      ProgressState = "active"
	ProgressStateCompleted   ProgressState = "completed"
	ProgressStateFailed      ProgressState = "failed"
	ProgressStateExited      ProgressState = "exited"
	ProgressStateGoalReached ProgressState = "goal_reached"
)

// progressStateOrder is every progress state, in the order its column lists them.
var progressStateOrder = closedset.Order[ProgressState]{
	ProgressStateActive:      0,
	ProgressStateCompleted:   1,
	ProgressStateFailed:      2,
	ProgressStateExited:      3,
	ProgressStateGoalReached: 4,
}

// Values is every progress state, as an ent enum column takes them.
func (ProgressState) Values() []string { return progressStateOrder.Values() }

// ExitReason is the reason of the winning terminal transition of an Enrollment, for the Enrollment path.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new exit reason is added by
// adding its constant, then following the lint errors, which name exitReasonOrder below among the tables and
// switches that do not list it.
type ExitReason string

const (
	ExitReasonConfigured   ExitReason = "configured"
	ExitReasonDeactivated  ExitReason = "deactivated"
	ExitReasonDirect       ExitReason = "direct"
	ExitReasonTelegramLink ExitReason = "telegram_link"
	ExitReasonReply        ExitReason = "reply"
	ExitReasonMerged       ExitReason = "merged"
)

// exitReasonOrder is every exit reason, in the order its column lists them.
var exitReasonOrder = closedset.Order[ExitReason]{
	ExitReasonConfigured:   0,
	ExitReasonDeactivated:  1,
	ExitReasonDirect:       2,
	ExitReasonTelegramLink: 3,
	ExitReasonReply:        4,
	ExitReasonMerged:       5,
}

// Values is every exit reason, as an ent enum column takes them.
func (ExitReason) Values() []string { return exitReasonOrder.Values() }

// FailureKind is why a failed Enrollment failed, set by an HTTP step (ADR 0039): invalid_body and execution are the
// step's own; the rest are the webhook delivery's (webhookerror.Kind), which the run stores as it gets
// them.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new failure kind is added by
// adding its constant, then following the lint errors, which name failureKindOrder below among the tables and
// switches that do not list it.
type FailureKind string

const (
	FailureKindExecution         FailureKind = "execution"
	FailureKindInvalidBody       FailureKind = "invalid_body"
	FailureKindTimeout           FailureKind = "timeout"
	FailureKindBlockedAddress    FailureKind = "blocked_address"
	FailureKindHTTPStatus        FailureKind = "http_status"
	FailureKindNetwork           FailureKind = "network"
	FailureKindDNS               FailureKind = "dns"
	FailureKindConnectionRefused FailureKind = "connection_refused"
	FailureKindConnectionReset   FailureKind = "connection_reset"
	FailureKindTLS               FailureKind = "tls"
	FailureKindProtocol          FailureKind = "protocol"
)

// failureKindOrder is every failure kind, in the order its column lists them.
var failureKindOrder = closedset.Order[FailureKind]{
	FailureKindExecution:         0,
	FailureKindInvalidBody:       1,
	FailureKindTimeout:           2,
	FailureKindBlockedAddress:    3,
	FailureKindHTTPStatus:        4,
	FailureKindNetwork:           5,
	FailureKindDNS:               6,
	FailureKindConnectionRefused: 7,
	FailureKindConnectionReset:   8,
	FailureKindTLS:               9,
	FailureKindProtocol:          10,
}

// Values is every failure kind, as an ent enum column takes them.
func (FailureKind) Values() []string { return failureKindOrder.Values() }

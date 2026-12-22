// Package syncrun names what a Sync run is: one execution of an Import stream (ADR 0350). It is a
// leaf, so the ent schema types its columns with it.
package syncrun

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what runs: a Member's import, or the schedule's reconciliation.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Kind string

const (
	Import         Kind = "import"
	Reconciliation Kind = "reconciliation"
)

var kinds = closedset.Order[Kind]{Import: 0, Reconciliation: 1}

// Values is every Kind as a string, for the ent enum column typed with it.
func (Kind) Values() []string { return kinds.Values() }

// Result is where a run stands, or how it ended.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Result string

const (
	Running Result = "running"
	// Paused is never stored: a running run of a stream that waits reads so.
	Paused    Result = "paused"
	Succeeded Result = "succeeded"
	Failed    Result = "failed"
	// Stopped is a run ended short of its end by a change of the settings or a new start.
	Stopped Result = "stopped"
)

var results = closedset.Order[Result]{Running: 0, Paused: 1, Succeeded: 2, Failed: 3, Stopped: 4}

// Values is every Result as a string, for the ent enum column typed with it.
func (Result) Values() []string { return results.Values() }

// ErrorCode is why a read of a run failed. It is the app's own closed set: no text of a Provider
// becomes one.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type ErrorCode string

const (
	AuthorizationRejected ErrorCode = "authorization_rejected"
	PermissionDenied      ErrorCode = "permission_denied"
	SetupRequired         ErrorCode = "setup_required"
	SettingsRejected      ErrorCode = "settings_rejected"
	RecordsRejected       ErrorCode = "records_rejected"
	StreamUnsupported     ErrorCode = "stream_unsupported"
	ServiceUnavailable    ErrorCode = "service_unavailable"
)

var errorCodes = closedset.Order[ErrorCode]{
	AuthorizationRejected: 0, PermissionDenied: 1, SetupRequired: 2, SettingsRejected: 3,
	RecordsRejected: 4, StreamUnsupported: 5, ServiceUnavailable: 6,
}

// Values is every ErrorCode as a string, for the ent enum column typed with it.
func (ErrorCode) Values() []string { return errorCodes.Values() }

// Action is what a Member does about a failure.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Action string

const (
	Retry     Action = "retry"
	Authorize Action = "authorize"
	Wait      Action = "wait"
)

// Action is what to do about the failure.
func (c ErrorCode) Action() Action {
	switch c {
	case AuthorizationRejected, PermissionDenied:
		return Authorize
	case SetupRequired, SettingsRejected, RecordsRejected:
		return Retry
	case StreamUnsupported, ServiceUnavailable:
	}
	return Wait
}

// Package syncrun names what a Sync run is: one execution of an Import stream (ADR 0350), one load of a
// table of a Warehouse feed (ADR 0417), or one read of an ad account's spend (ADR 0427). It is a leaf, so the ent schema types its columns with it.
package syncrun

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what runs: a Member's import, the schedule's reconciliation, a load of a Warehouse feed, or a
// read of ad spend.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Kind string

const (
	Import         Kind = "import"
	Reconciliation Kind = "reconciliation"
	WarehouseFeed  Kind = "warehouse_feed"
	AdSpend        Kind = "ad_spend"
)

var kinds = closedset.Order[Kind]{Import: 0, Reconciliation: 1, WarehouseFeed: 2, AdSpend: 3}

// Values is every Kind as a string, for the ent enum column typed with it.
func (Kind) Values() []string { return kinds.Values() }

// State is where a run stands, or how it ended.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type State string

const (
	Running State = "running"
	// Paused is never stored: a running run of a stream that waits reads so.
	Paused    State = "paused"
	Succeeded State = "succeeded"
	Failed    State = "failed"
	// Stopped is a run ended short of its end by a change of the settings or a new start.
	Stopped State = "stopped"
)

var states = closedset.Order[State]{Running: 0, Paused: 1, Succeeded: 2, Failed: 3, Stopped: 4}

// Values is every State as a string, for the ent enum column typed with it.
func (State) Values() []string { return states.Values() }

// ErrorCode is why a read of a run failed. It is the app's own closed set: no text of a Provider
// becomes one.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type ErrorCode string

const (
	AuthorizationRejected ErrorCode = "authorization_rejected"
	PermissionDenied      ErrorCode = "permission_denied"
	// SetupRequired is something to be put right at the service, which the answer did not name.
	SetupRequired ErrorCode = "setup_required"
	// SettingsRejected is a wrong setting, of the account or of the stream.
	SettingsRejected ErrorCode = "settings_rejected"
	// ForeignTables is a database where tables or views that a Warehouse feed did not make have its names.
	ForeignTables      ErrorCode = "foreign_tables"
	RecordsRejected    ErrorCode = "records_rejected"
	StreamUnsupported  ErrorCode = "stream_unsupported"
	ServiceUnavailable ErrorCode = "service_unavailable"
	// RequestRefused is the service refusing the app's own request, which repeating does not change.
	RequestRefused ErrorCode = "request_refused"
)

var errorCodes = closedset.Order[ErrorCode]{
	AuthorizationRejected: 0, PermissionDenied: 1, SetupRequired: 2, SettingsRejected: 3, ForeignTables: 4,
	RecordsRejected: 5, StreamUnsupported: 6, ServiceUnavailable: 7, RequestRefused: 8,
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
	case SetupRequired, SettingsRejected, ForeignTables, RecordsRejected:
		return Retry
	case StreamUnsupported, ServiceUnavailable, RequestRefused:
	}
	return Wait
}

// SkipReason is why a run skipped a record: what of it the app refused, or why the adapter could not
// return it. It is the app's own closed set: a value of the record never becomes one.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type SkipReason string

const (
	EmailInvalid SkipReason = "email_invalid"
	PhoneInvalid SkipReason = "phone_invalid"
	// DataInvalid is any other value of the record: an order's total, an Event's time.
	DataInvalid SkipReason = "data_invalid"
	// RecordUnreadable is a record the adapter could not return: a value it needs is missing or
	// cannot be read.
	RecordUnreadable SkipReason = "record_unreadable"
	// RecordUnsupported is a record the adapter could not return: it is sound, and the contract has
	// no place for it.
	RecordUnsupported SkipReason = "record_unsupported"
	// OrderConflict is a won deal that disagrees with the Order it already made: it names another currency.
	OrderConflict SkipReason = "order_conflict"
)

var skipReasons = closedset.Order[SkipReason]{
	EmailInvalid: 0, PhoneInvalid: 1, DataInvalid: 2, RecordUnreadable: 3, RecordUnsupported: 4, OrderConflict: 5,
}

// Values is every SkipReason as a string, for the ent enum column typed with it.
func (SkipReason) Values() []string { return skipReasons.Values() }

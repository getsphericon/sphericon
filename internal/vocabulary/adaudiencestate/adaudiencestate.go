// Package adaudiencestate names what an Ad audience stands as (ADR 0402). It is a leaf, so the ent schema
// types its columns with it.
package adaudiencestate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Wanted is what a Member wants of an Ad audience. A new one is added by adding its constant, then
// following the lint errors (rule 19 of docs/standards/review-rules.md), as for State and Issue.
type Wanted string

const (
	// WantedOn keeps the list at the platform in step with the Segment version.
	WantedOn Wanted = "on"
	// WantedRemoved deletes the list at the platform, and then the Ad audience.
	WantedRemoved Wanted = "removed"
)

var wantedOrder = closedset.Order[Wanted]{WantedOn: 0, WantedRemoved: 1}

// Values is every Wanted, as an ent enum column takes them.
func (Wanted) Values() []string { return wantedOrder.Values() }

// Call is whether the platform has answered for the list last handed to it.
type Call string

const (
	// CallAnswered leaves no list at the platform that the app does not know the id of.
	CallAnswered Call = "answered"
	// CallUnanswered is a list that may stand at the platform and that the app does not know the id of: one
	// handed over with no answer recorded, or one the platform kept when its audience went.
	CallUnanswered Call = "unanswered"
)

var callOrder = closedset.Order[Call]{CallAnswered: 0, CallUnanswered: 1}

// Values is every Call, as an ent enum column takes them.
func (Call) Values() []string { return callOrder.Values() }

// State is what the platform last said of the list.
type State string

const (
	// StatePending has no list at the platform that it answered for yet.
	StatePending State = "pending"
	// StateProcessing is a list the platform still matches against its users.
	StateProcessing State = "processing"
	// StateReady is a list the platform shows ads to.
	StateReady State = "ready"
	// StateTooSmall is a list with fewer people than the platform takes.
	StateTooSmall State = "tooSmall"
	// StateFailed is a list the platform could not process.
	StateFailed State = "failed"
	// StateMissing is a list the platform no longer has: a Member turns the Ad audience on again.
	StateMissing State = "missing"
)

var stateOrder = closedset.Order[State]{
	StatePending: 0, StateProcessing: 1, StateReady: 2, StateTooSmall: 3, StateFailed: 4, StateMissing: 5,
}

// Values is every State, as an ent enum column takes them.
func (State) Values() []string { return stateOrder.Values() }

// Issue is why the last call of an Ad audience did not do what it was made for.
type Issue string

const (
	// IssueConnectionUnavailable is an account the app cannot open or read the settings of.
	IssueConnectionUnavailable Issue = "connectionUnavailable"
	// IssueInvalidCredentials is credentials the platform refuses.
	IssueInvalidCredentials Issue = "invalidCredentials"
	// IssuePermissionDenied is an account that may not do this.
	IssuePermissionDenied Issue = "permissionDenied"
	// IssueSetupRequired is something to be done at the platform first: a deletion refused because
	// something there is built on the list, or terms not accepted.
	IssueSetupRequired Issue = "setupRequired"
	// IssueRequestRefused is a platform that refuses the call for no reason closer than that.
	IssueRequestRefused Issue = "requestRefused"
	// IssueUnavailable is a platform or an executor that did not answer.
	IssueUnavailable Issue = "temporarilyUnavailable"
	// IssueUnsupported is an adapter that cannot do what was asked.
	IssueUnsupported Issue = "unsupported"
)

var issueOrder = closedset.Order[Issue]{
	IssueConnectionUnavailable: 0, IssueInvalidCredentials: 1, IssuePermissionDenied: 2,
	IssueSetupRequired: 3, IssueUnavailable: 4, IssueUnsupported: 5, IssueRequestRefused: 6,
}

// Values is every Issue, as an ent enum column takes them.
func (Issue) Values() []string { return issueOrder.Values() }

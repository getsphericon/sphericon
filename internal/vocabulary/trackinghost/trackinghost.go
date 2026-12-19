// Package trackinghost names the states of a tracking domain's host (ADR 0038) and the changes of it
// that are recorded. It is a leaf, so an ent schema can type a column with it.
package trackinghost

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// RotationState is whether a tracking host is the one in use, its replacement, or retired.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type RotationState string

const (
	Current     RotationState = "current"
	Replacement RotationState = "replacement"
	Retired     RotationState = "retired"
)

// rotationStateOrder is every member of RotationState, in the order they are listed.
var rotationStateOrder = closedset.Order[RotationState]{Current: 0, Replacement: 1, Retired: 2}

// AllRotationState is every member of RotationState, in order.
func AllRotationState() []RotationState { return rotationStateOrder.Members() }

// Values is every member of RotationState, as an ent enum column takes them.
func (RotationState) Values() []string { return rotationStateOrder.Values() }

// ServingState is how far a tracking host is from serving.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type ServingState string

const (
	// Pending: until a live DNS check finds the CNAME at the Instance's edge host.
	Pending ServingState = "pending"
	// DNSVerified: the edge may now provision.
	DNSVerified ServingState = "dns_verified"
	// Serving: an HTTPS probe of the host succeeds.
	Serving ServingState = "serving"
)

// servingStateOrder is every member of ServingState, in the order they are listed.
var servingStateOrder = closedset.Order[ServingState]{Pending: 0, DNSVerified: 1, Serving: 2}

// AllServingState is every member of ServingState, in order.
func AllServingState() []ServingState { return servingStateOrder.Members() }

// Values is every member of ServingState, as an ent enum column takes them.
func (ServingState) Values() []string { return servingStateOrder.Values() }

// Reason is why a tracking host is refused its place.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type Reason string

const (
	// HostTaken: another Workspace's host is the same.
	HostTaken Reason = "host_taken"
)

// reasonOrder is every member of Reason, in the order they are listed.
var reasonOrder = closedset.Order[Reason]{HostTaken: 0}

// AllReason is every member of Reason, in order.
func AllReason() []Reason { return reasonOrder.Members() }

// Values is every member of Reason, as an ent enum column takes them.
func (Reason) Values() []string { return reasonOrder.Values() }

// ChangeState is the state a host entered or left, as its change is recorded.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new member is added by adding
// its constant, then following the lint errors, which name order among the tables and switches
// that do not list it.
type ChangeState string

const (
	// ChangedDNSVerified: the host entered dns_verified.
	ChangedDNSVerified ChangeState = "dns_verified"
	// ChangedServing: the host entered serving.
	ChangedServing ChangeState = "serving"
	// Removed: the host left dns_verified or serving.
	Removed ChangeState = "removed"
)

// changeStateOrder is every member of ChangeState, in the order they are listed.
var changeStateOrder = closedset.Order[ChangeState]{ChangedDNSVerified: 0, ChangedServing: 1, Removed: 2}

// AllChangeState is every member of ChangeState, in order.
func AllChangeState() []ChangeState { return changeStateOrder.Members() }

// Values is every member of ChangeState, as an ent enum column takes them.
func (ChangeState) Values() []string { return changeStateOrder.Values() }

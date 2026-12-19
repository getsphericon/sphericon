// Package definitionstate names the lifecycle of a Versioned definition (ADR 0065): whether it acts, and which of its
// versions a version is. They are leaves, so the ent schema types its columns with them.
package definitionstate

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// ActivityState is whether a Versioned definition acts. active: it acts (enrolls Contacts, fires); inactive: it acts
// on nothing. Publish makes it active, Deactivate and Archive inactive. Independent of which version
// is live: Deactivate keeps the live version live.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new activity state is added by
// adding its constant, then following the lint errors, which name activityStateOrder below among the tables and
// switches that do not list it.
type ActivityState string

const (
	ActivityStateActive   ActivityState = "active"
	ActivityStateInactive ActivityState = "inactive"
)

// activityStateOrder is every activity state, in the order its column lists them.
var activityStateOrder = closedset.Order[ActivityState]{
	ActivityStateActive:   0,
	ActivityStateInactive: 1,
}

// Values is every activity state, as an ent enum column takes them.
func (ActivityState) Values() []string { return activityStateOrder.Values() }

// PublicationState is which of its owner's versions a version is. draft: the one version above live, rewritten in
// place until Publish makes it live or Revert deletes it; live: what the owner does; superseded: a
// former live version a Publish replaced, kept because the Enrollments and Firings that began on it
// finish there.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md): a new publication state is added by
// adding its constant, then following the lint errors, which name publicationStateOrder below among the tables and
// switches that do not list it.
type PublicationState string

const (
	PublicationStateDraft      PublicationState = "draft"
	PublicationStateLive       PublicationState = "live"
	PublicationStateSuperseded PublicationState = "superseded"
)

// publicationStateOrder is every publication state, in the order its column lists them.
var publicationStateOrder = closedset.Order[PublicationState]{
	PublicationStateDraft:      0,
	PublicationStateLive:       1,
	PublicationStateSuperseded: 2,
}

// Values is every publication state, as an ent enum column takes them.
func (PublicationState) Values() []string { return publicationStateOrder.Values() }

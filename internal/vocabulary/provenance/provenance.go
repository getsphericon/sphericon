// Package provenance names how a consent fact came to be: a Confirmation's and an Engagement
// tracking consent's. It is a leaf, so the ent schema types those columns with it and an Event
// carries it as it is stored.
package provenance

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Confirmation is how a Confirmation came to be.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Confirmation string

const (
	// DoubleOptIn is the person confirming through the link of a Confirmation request.
	DoubleOptIn Confirmation = "double_opt_in"
	// Grandfathered is a Confirmation the Workspace held before double opt-in (ADR 0013).
	Grandfathered Confirmation = "grandfathered"
	// ImportedConfirmation is a Confirmation imported with its evidence (ADR 0077).
	ImportedConfirmation Confirmation = "imported"
	// Keyword is a text message's start keyword.
	Keyword Confirmation = "keyword"
	// Carried is a Confirmation carried over by an address change (ADR 0274).
	Carried Confirmation = "carried"
)

var confirmationOrder = closedset.Order[Confirmation]{DoubleOptIn: 0, Grandfathered: 1, ImportedConfirmation: 2, Keyword: 3, Carried: 4}

// Values is every Confirmation provenance as a string, for the ent enum column typed with it.
func (Confirmation) Values() []string { return confirmationOrder.Values() }

// Tracking is who recorded an Engagement tracking consent.
//
// It is a closed enum (rule 19 of docs/standards/review-rules.md).
type Tracking string

const (
	// Page is the person on a page reached from a message.
	Page Tracking = "page"
	// Manual is a member on the Contact card.
	Manual Tracking = "manual"
	// ImportedTracking is the customer, through the API or an import.
	ImportedTracking Tracking = "imported"
	// OnsiteForm is an On-site form's checkbox.
	OnsiteForm Tracking = "onsite_form"
	Merge      Tracking = "merge"
)

var trackingOrder = closedset.Order[Tracking]{Page: 0, Manual: 1, ImportedTracking: 2, OnsiteForm: 3, Merge: 4}

// Values is every Tracking provenance as a string, for the ent enum column typed with it.
func (Tracking) Values() []string { return trackingOrder.Values() }

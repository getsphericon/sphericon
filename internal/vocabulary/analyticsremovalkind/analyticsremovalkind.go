// Package analyticsremovalkind names what a removal the Analytics store (ADR 0432) and a Warehouse
// feed (ADR 0417) apply to their copies removes. It is a leaf, so the ent schema can type a column with it.
package analyticsremovalkind

import "github.com/getsphericon/sphericon/internal/vocabulary/closedset"

// Kind is what a removal removes: the subject id of the row names the one erased or deleted.
//
// It is a closed enum (rule 19 of REVIEW.md): a new kind is added by adding
// its constant, then following the lint errors.
type Kind string

const (
	// Contact is an erased Contact: its Events and Orders leave the copy, whether Postgres deleted or
	// anonymized them.
	Contact Kind = "contact"
	// ContactMerged is a Contact that was merged into another, which has its Events and Orders now. A Warehouse
	// feed alone applies it, to its table of the Contacts.
	ContactMerged Kind = "contact_merged"
	// Workspace is a Workspace's final erasure: its whole file goes. It names no subject.
	Workspace Kind = "workspace"
	// Event is an Event deleted in Postgres.
	Event Kind = "event"
	// Order is an Order deleted in Postgres, with its lines and Movements.
	Order Kind = "order"
	// OrderMovement is an Order movement deleted in Postgres, as a restatement of its Order deletes
	// the ones it makes again.
	OrderMovement Kind = "order_movement"
	// Tag is a Tag deleted from the catalogue. A Warehouse feed alone applies it: it keeps the names of
	// the Tags.
	Tag Kind = "tag"
	// AdSpend is a row of ad spend deleted in Postgres (ADR 0427). A Warehouse feed alone applies it.
	AdSpend Kind = "ad_spend"
)

var order = closedset.Order[Kind]{Contact: 0, Workspace: 1, Event: 2, Order: 3, OrderMovement: 4, Tag: 5, ContactMerged: 6, AdSpend: 7}

// Values is every kind, as an ent enum column takes them.
func (Kind) Values() []string { return order.Values() }

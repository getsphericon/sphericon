package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/analyticsremovalkind"
)

// AnalyticsRemoval is the record of a row Postgres removed that the readers of the write stamp apply
// to their copies, the Analytics store (ADR 0432) and a Warehouse feed (ADR 0417): an Erasure of a
// Contact, a Workspace's final erasure, or a hard delete of an Event, an Order, an Order movement or a
// Tag (analyticsstore.Hook records those on the application's client). It names the Workspace, what was removed (the
// kind) and its id, none for a whole Workspace. It is written in the transaction of the removal and
// stamped by WrittenXIDMixin, so a reader reads it up to the same horizon as the rows. A job prunes
// it after 30 days: a copy older than the oldest one kept is rebuilt. Neither id is a key: the row
// and the Workspace are gone.
type AnalyticsRemoval struct {
	ent.Schema
}

func (AnalyticsRemoval) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "analytics_removals"}, FeedRead{}}
}

func (AnalyticsRemoval) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}}
}

func (AnalyticsRemoval) Fields() []ent.Field {
	return []ent.Field{
		field.Int64(WorkspaceColumn).
			Immutable().
			Annotations(
				NotWorkspaceOwned{Reason: "the record outlives the Workspace whose final erasure it records"},
				NoKey{Reason: "a Workspace's final erasure deletes its row, and the record stays for the store"},
			),
		field.Enum("kind").GoType(analyticsremovalkind.Kind("")).Immutable(),
		// The id of the Contact, Event, Order or Order movement removed; null when the whole
		// Workspace was erased.
		field.Int64("subject_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{Reason: "the row is gone: its removal is what the record is for"}),
	}
}

func (AnalyticsRemoval) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the store's loader: the removals written between two transactions, of every
		// Workspace it keeps, in the order they were written.
		index.Fields("written_xid", "id"),
		// Backs the prune by age.
		index.Fields("created_at"),
	}
}

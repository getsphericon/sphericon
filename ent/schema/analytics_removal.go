package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AnalyticsRemoval is the record of an Erasure of a Contact, or of a Workspace's final erasure, that
// the Analytics store applies to its copy (ADR 0347): the Workspace and the erased Contact, none for
// the whole Workspace. It is written in the transaction of the erasure and stamped by WrittenXIDMixin,
// so the store's loader reads it up to the same horizon as the rows. A job prunes it after 30 days:
// a file older than the oldest one kept is rebuilt. Neither id is a key: the Contact and the
// Workspace are gone.
type AnalyticsRemoval struct {
	ent.Schema
}

func (AnalyticsRemoval) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "analytics_removals"}}
}

func (AnalyticsRemoval) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}}
}

func (AnalyticsRemoval) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64(WorkspaceColumn).
			Immutable().
			Annotations(
				NotWorkspaceOwned{Reason: "the record outlives the Workspace whose final erasure it records"},
				NoKey{Reason: "a Workspace's final erasure deletes its row, and the record stays for the store"},
			),
		// The erased Contact; null when the whole Workspace was erased.
		field.Int64("contact_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{Reason: "the Contact is gone: its row is deleted by the Erasure"}),
	}
}

func (AnalyticsRemoval) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the store's loader: the removals written between two transactions.
		index.Fields("workspace_id", "written_xid", "id"),
		// Backs the prune by age.
		index.Fields("created_at"),
	}
}

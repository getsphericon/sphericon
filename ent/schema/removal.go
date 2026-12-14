package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Removal is one row of a Workspace's Removals Export stream (ADR 0246, GLOSSARY: Removal): the
// tombstone of a row of another stream that was deleted for a reason other than an Erasure, so a
// consumer deletes it from its copy. Today it is an open or click Event a refusal of Engagement
// tracking deleted. It is an Enterprise table: only the ee/export bus subscriber writes it, one
// row per deleted row, deduplicated by the unique key over the Workspace, the stream and the row's
// id. It is never deleted for its age (ADR 0215): only the erase of its Workspace removes it. The
// row id is a plain number with no edge: the row is gone.
type Removal struct {
	ent.Schema
}

func (Removal) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "removals"},
		entsql.WithUpsert(true),
	}
}

func (Removal) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WrittenXIDMixin{}, WorkspaceMixin{Ref: "removals"}}
}

func (Removal) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The stream the removed row belonged to (`events`).
		field.String("stream").
			NotEmpty().
			Immutable(),
		// The removed row's id in that stream, which points at nothing: the row is gone.
		field.Int64("row_id").
			Immutable().
			Annotations(NoKey{
				Reason: "tombstone of a deleted row of another stream: its row is gone, so there is nothing for a key to point at",
			}),
		// When the row was removed.
		field.Time("removed_at").
			Annotations(Attribute(reasonHistory)).
			Immutable(),
	}
}

func (Removal) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "stream", "row_id").Unique().StorageKey("removals_workspace_id_stream_row_id"),
		// Backs the Removals stream (ADR 0251): the keyset page over (written_xid, id).
		index.Fields("workspace_id", "written_xid", "id"),
	}
}

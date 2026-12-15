package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// Topic is a subject a person can leave as a whole ("Promotions"), named for the people who read it
// (ADR 0276). It is archived, never deleted, so the opt-outs of it stay (ADR 0100). Its name is the
// one the person reads, unique among the Topics that are not archived.
type Topic struct {
	ent.Schema
}

func (Topic) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "topics"},
		Audited{Action: "topic", NameField: NameColumn},
	}
}

func (Topic) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "topics"}, ArchiveMixin{}, RevisionMixin{}}
}

func (Topic) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).
			NotEmpty(),
	}
}

func (Topic) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Topic list (ADR 0222): the keyset page newest first over
		// (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
		// A name is held by one Topic that is not archived; an archived Topic leaves it free, and
		// restoring one whose name has been taken since is refused.
		index.Fields("workspace_id", "name").
			Unique().
			Annotations(entsql.IndexWhere("archived_at IS NULL")).
			StorageKey("topics_workspace_id_name"),
	}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrganizationDeletionBlock is a mark an outside service sets on an Organization under a key of its
// own, with a message and an optional link: while it is there the Organization is not deleted (ADR
// 0411). The core stores and reads it and gives it no meaning.
type OrganizationDeletionBlock struct {
	ent.Schema
}

func (OrganizationDeletionBlock) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organization_deletion_blocks"}}
}

func (OrganizationDeletionBlock) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationDeletionBlock) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_id").
			Immutable(),
		field.String("key").
			NotEmpty().
			Immutable(),
		field.String("message"),
		// Where the block can be resolved; nil for none.
		field.String("action_url").
			Optional().
			Nillable(),
	}
}

func (OrganizationDeletionBlock) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("deletion_blocks").
			Field("organization_id").
			Required().
			Unique().
			Immutable(),
	}
}

func (OrganizationDeletionBlock) Indexes() []ent.Index {
	return []ent.Index{
		// One block per key and Organization: setting it again renews it.
		index.Fields("organization_id", "key").
			Unique(),
	}
}

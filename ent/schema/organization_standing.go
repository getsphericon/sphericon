package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrganizationStanding is what the service keeps about one Organization for itself: its place in the
// service feed. Hooks write it, so it lives beside the Organization and moves no revision of it (ADR
// 0168), as WorkspaceStanding does beside a Workspace. One row per Organization, made with it.
type OrganizationStanding struct {
	ent.Schema
}

func (OrganizationStanding) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "organization_standing"},
		entsql.WithUpsert(true),
	}
}

func (OrganizationStanding) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationStanding) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_id").
			Immutable(),
		// The Organization's place in the service feed (ADR 0009): a position that only grows. Set
		// only by internal/domain/identity/organizationfeed.
		field.Int64("feed_position").
			Default(0),
	}
}

func (OrganizationStanding) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("standing").
			Field("organization_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (OrganizationStanding) Indexes() []ent.Index {
	return []ent.Index{
		// The feed pages by (feed_position, organization_id).
		index.Fields("feed_position", "organization_id"),
	}
}

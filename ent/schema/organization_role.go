package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/organizationrole"
)

// OrganizationRole is a User's role in an Organization (ADR 0411): at most one per pair.
type OrganizationRole struct {
	ent.Schema
}

func (OrganizationRole) Annotations() []schema.Annotation {
	// A Billing member role is given with ON CONFLICT DO NOTHING.
	return []schema.Annotation{entsql.Annotation{Table: "organization_roles"}, entsql.WithUpsert(true)}
}

func (OrganizationRole) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationRole) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_id"),
		field.Int64("user_id"),
		field.Enum("role").GoType(organizationrole.Role("")),
	}
}

func (OrganizationRole) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("roles").
			Field("organization_id").
			Required().
			Unique(),
		edge.From("user", User.Type).
			Ref("organization_roles").
			Field("user_id").
			Required().
			Unique(),
	}
}

func (OrganizationRole) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "organization_id").
			Unique(),
		// Backs the key to the Organization, whose Owners are read by it.
		index.Fields("organization_id"),
	}
}

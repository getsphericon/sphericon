package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrganizationHold is a Staff hold set on an Organization (ADR 0009, ADR 0411): it freezes the
// outbound sending of every Workspace of it, one created later too. It states what a Hold of one
// Workspace states and stands apart from those: the two are set and cleared on their own. It is not
// Workspace-owned; internal/domain/sending/holds reads it for a Workspace through the Workspace's
// own row. It is not audited by itself: the module records each change in the Audit log of every
// live Workspace of the Organization.
type OrganizationHold struct {
	ent.Schema
}

func (OrganizationHold) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "organization_holds"},
		entsql.WithUpsert(true),
	}
}

func (OrganizationHold) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, holdTerms{}}
}

func (OrganizationHold) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_id").
			Immutable(),
	}
}

func (OrganizationHold) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("holds").
			Field("organization_id").
			Required().
			Unique().
			Immutable(),
	}
}

const OrganizationHoldSetterKeyIndex = "organization_holds_key_setter"

func (OrganizationHold) Indexes() []ent.Index {
	return []ent.Index{
		// One hold per key and Staff owner per Organization, as for a Workspace's (Hold).
		index.Fields("organization_id", "key", "staff_member_id").
			Unique().
			Annotations(entsql.IndexNullsNotDistinct()).
			StorageKey(OrganizationHoldSetterKeyIndex),
	}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// InvitedAddress is one address invited by one email of an Organization, when an Invitation is made,
// renewed or resent (ADR 0317, ADR 0411): what the Organization's daily number of invited addresses
// counts. An Invitation row cannot be the count, for a revocation deletes it and a renewal rewrites
// it in place. A row is a fact (review rule 9.3, ADR 0215): written with the issue, never deleted by
// age, and the count reads the last day of them (invitations.Module). It names no Invitation and no
// Workspace, for either may be gone: deleting a Workspace gives nothing back.
type InvitedAddress struct{ ent.Schema }

func (InvitedAddress) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "invited_addresses"}}
}

func (InvitedAddress) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (InvitedAddress) Fields() []ent.Field {
	return []ent.Field{field.Int64("organization_id")}
}

func (InvitedAddress) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("invited_addresses").
			Field("organization_id").
			Required().
			Unique(),
	}
}

func (InvitedAddress) Indexes() []ent.Index {
	return []ent.Index{index.Fields("organization_id", "created_at")}
}

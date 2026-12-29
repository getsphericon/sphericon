package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// Organization is what every Workspace belongs to (ADR 0411). It holds people and no data: it is
// not Workspace-owned.
type Organization struct {
	ent.Schema
}

func (Organization) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organizations"}}
}

func (Organization) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, RevisionMixin{}}
}

func (Organization) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn),
		// When the Organization was deleted (ADR 0411); nil while it is live. A deleted one is a
		// tombstone: its name is blank and it has no role, Invitation, hold or deletion block, and it
		// stays because the tombstones of its Workspaces refer to it.
		field.Time("deleted_at").
			Optional().
			Nillable().
			Annotations(Latch()),
	}
}

func (Organization) Edges() []ent.Edge {
	return []ent.Edge{
		// An Organization is deleted only as a tombstone, which its Workspaces go on referring to.
		edge.To("workspaces", Workspace.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("roles", OrganizationRole.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("audit_entries", OrganizationAuditEntry.Type).
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("oauth_codes", OrganizationOAuthCode.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("tokens", OrganizationToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("invitations", Invitation.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("holds", OrganizationHold.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("deletion_blocks", OrganizationDeletionBlock.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("invited_addresses", InvitedAddress.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("standing", OrganizationStanding.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

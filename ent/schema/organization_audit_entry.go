package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/auditactor"
)

// OrganizationAuditEntry is one entry of the Organization audit log (ADR 0411): someone changed the
// Organization itself. It is the Organization's counterpart of a Workspace's Audit entry, and it is
// core: written on every Instance, whatever the License key, since entries cannot be made up later.
// It belongs to no Workspace, so Workspace deletion never erases it.
// internal/domain/identity/organizationaudit writes it in the transaction of the change; nothing
// updates or deletes an entry.
type OrganizationAuditEntry struct {
	ent.Schema
}

func (OrganizationAuditEntry) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organization_audit_entries"}}
}

// Mixin gives the entry its creation time: when the change was made.
func (OrganizationAuditEntry) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationAuditEntry) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_id").
			Immutable(),
		field.Enum("actor_kind").
			GoType(auditactor.Kind("")).
			Immutable(),
		field.String("actor_id").
			Optional().
			Nillable().
			Immutable().
			Annotations(NoKey{
				Reason: "snapshot of the actor's id: the entry outlives the User or token that acted, and the id is a string whose table depends on actor_kind",
			}),
		// Snapshot of the actor's display name, so the entry stays readable after the actor is gone.
		field.String("actor_name").
			Optional().
			Nillable().
			Immutable(),
		// <entity>.<verb>, e.g. organization.rename.
		field.String("action").
			NotEmpty().
			Immutable(),
		// The old and the new value of each changed field.
		field.JSON("diff", map[string]any{}).
			Immutable(),
	}
}

func (OrganizationAuditEntry) Edges() []ent.Edge {
	return []ent.Edge{
		// An Organization is deleted only as a tombstone, which its entries go on referring to.
		edge.From("organization", Organization.Type).
			Ref("audit_entries").
			Field("organization_id").
			Required().
			Unique().
			Immutable(),
	}
}

func (OrganizationAuditEntry) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
	}
}

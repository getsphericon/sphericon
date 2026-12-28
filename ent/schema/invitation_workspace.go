package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/memberrole"
)

// InvitationWorkspace is one Workspace an Invitation admits to, with the Role it gives there (ADR
// 0411).
type InvitationWorkspace struct{ ent.Schema }

func (InvitationWorkspace) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "invitation_workspaces"}}
}

func (InvitationWorkspace) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "invitation_workspaces"}}
}

func (InvitationWorkspace) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("invitation_id").Immutable(),
		field.Enum("role").GoType(memberrole.Invited("")),
	}
}

func (InvitationWorkspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("invitation", Invitation.Type).
			Ref("places").
			Field("invitation_id").
			Required().
			Immutable().
			Unique(),
	}
}

func (InvitationWorkspace) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "invitation_id").Unique(),
		index.Fields("invitation_id"),
	}
}

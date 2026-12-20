package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// InvitationIssue is one issue of an Invitation of the Workspace, made, renewed or resent (ADR
// 0317): what the Workspace's daily number of invitations counts. An Invitation row cannot be the
// count, for a revocation deletes it and a renewal rewrites it in place. A row is a fact (review
// rule 9.3, ADR 0215): written with the issue, never deleted by age, and the count reads the last
// day of them (invitations.Module); it names no Invitation, for the Invitation may be gone.
type InvitationIssue struct{ ent.Schema }

func (InvitationIssue) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "invitation_issues"}}
}

func (InvitationIssue) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "invitation_issues"}}
}

func (InvitationIssue) Fields() []ent.Field {
	return []ent.Field{field.Int64("id").Immutable()}
}

func (InvitationIssue) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "created_at")}
}

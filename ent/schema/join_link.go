package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// JoinLink is the one shared link of a Workspace that admits anyone who follows it as a member
// (ADR 0317): at most one row per Workspace, made on demand by a member with `members:manage` and
// ending 30 days later. A new link deletes the row and makes another, so a person half-way through a
// sign-up on the old one (User.pending_join_link) is admitted by nothing. Its audit entries
// (`join_link.create`, `join_link.revoke`) are explicit, since a revocation is no plain delete.
type JoinLink struct {
	ent.Schema
}

func (JoinLink) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "join_links"}}
}

func (JoinLink) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "join_links"}}
}

func (JoinLink) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The raw token, sealed under the Encryption key so the invite dialog and the Access tab show
		// the link again.
		field.String("token_encrypted").
			Sensitive(),
		// SHA-256 of the raw token: what a lookup by the link finds the row by.
		field.String("token_hash").
			NotEmpty().
			Sensitive().
			Immutable(),
		// The member who made the link, nil once their User is deleted. The join Notice goes to them.
		field.Int64("created_by").
			Optional().
			Nillable().
			Immutable(),
		// "Tell me when someone joins", the creator's choice, kept with the link.
		field.Bool("notify_creator").
			Immutable().
			Annotations(Attribute("the creator's choice at creation; a new link asks again")),
		field.Time("expires_at").
			Immutable().
			Annotations(Attribute(reasonExpiry)),
	}
}

func (JoinLink) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("creator", User.Type).
			Ref("created_join_links").
			Field("created_by").
			Immutable().
			Unique(),
		// A person who signed up from the link and has not verified the address yet.
		edge.To("pending_users", User.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		// A Sign-in provider's sign-up held for the Sign-up items goes with its link.
		edge.To("pending_signups", PendingSignup.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (JoinLink) Indexes() []ent.Index {
	return []ent.Index{
		// One Join link per Workspace.
		index.Fields("workspace_id").Unique(),
		index.Fields("token_hash").Unique(),
		index.Fields("created_by"),
	}
}

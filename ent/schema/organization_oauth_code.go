package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrganizationOAuthCode is OAuthCode for a consent to an Organization (ADR 0412): the single-use
// code an Organization Owner's consent mints, which the token endpoint exchanges for an agent
// connection to the Organization. It is not Workspace-owned.
type OrganizationOAuthCode struct {
	ent.Schema
}

func (OrganizationOAuthCode) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organization_oauth_codes"}}
}

func (OrganizationOAuthCode) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationOAuthCode) Fields() []ent.Field {
	return []ent.Field{
		// SHA-256 of the code; the plaintext is only ever in the redirect.
		field.String("code_hash").
			NotEmpty().
			Unique().
			Immutable().
			Sensitive(),
		field.String("redirect_uri").
			NotEmpty().
			Immutable(),
		field.String("code_challenge").
			NotEmpty().
			Immutable(),
		field.Time("expires_at").
			Annotations(Attribute(reasonExpiry)),
		field.Time("used_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		field.Int64("client_id"),
		field.Int64("organization_id"),
		// The approving Organization Owner, whose agent connection the code becomes.
		field.Int64("user_id"),
	}
}

func (OrganizationOAuthCode) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("client", OAuthClient.Type).
			Ref("organization_codes").
			Field("client_id").
			Required().
			Unique(),
		edge.From("organization", Organization.Type).
			Ref("oauth_codes").
			Field("organization_id").
			Required().
			Unique(),
		edge.From("user", User.Type).
			Ref("organization_oauth_codes").
			Field("user_id").
			Required().
			Unique(),
	}
}

func (OrganizationOAuthCode) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("client_id"),
		index.Fields("organization_id", "user_id"),
		index.Fields("user_id"),
	}
}

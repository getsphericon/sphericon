package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// OrganizationOAuthRefreshToken is OAuthRefreshToken for an agent connection to an Organization
// (ADR 0412): single-use, rotated by the refresh_token grant, and kept once used so that presenting
// it again is recognised as reuse and revokes the connection.
type OrganizationOAuthRefreshToken struct {
	ent.Schema
}

func (OrganizationOAuthRefreshToken) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organization_oauth_refresh_tokens"}}
}

func (OrganizationOAuthRefreshToken) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationOAuthRefreshToken) Fields() []ent.Field {
	return []ent.Field{
		// SHA-256 of the token; the plaintext is only ever in the token response.
		field.String("token_hash").
			NotEmpty().
			Unique().
			Immutable().
			Sensitive(),
		field.Time("expires_at").
			Annotations(Attribute(reasonExpiry)),
		field.Time("used_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// The agent connection whose secret the refresh rotates.
		field.Int64("organization_token_id"),
	}
}

func (OrganizationOAuthRefreshToken) Indexes() []ent.Index {
	return []ent.Index{index.Fields("organization_token_id")}
}

func (OrganizationOAuthRefreshToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization_token", OrganizationToken.Type).
			Ref("refresh_tokens").
			Field("organization_token_id").
			Required().
			Unique(),
	}
}

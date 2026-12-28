package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
)

// OrganizationToken is an Organization's bearer credential (ADR 0412): it manages the
// Organization's Workspaces and people and reads none of their data. It is not Workspace-owned.
// Without an OAuth client it is an Organization token of /api, which belongs to the Organization and
// outlives the User who made it. With one it is an Organization Owner's agent connection, for /mcp
// alone: created_by_id is that User, and it ends with their Organization Owner role.
type OrganizationToken struct {
	ent.Schema
}

func (OrganizationToken) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "organization_tokens"}}
}

func (OrganizationToken) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (OrganizationToken) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("organization_id").
			Immutable(),
		field.String(NameColumn).
			NotEmpty().
			Immutable(),
		field.String("prefix").
			NotEmpty().
			Unique().
			Immutable(),
		// A refresh rotates the secret of an agent connection; an Organization token keeps its own.
		field.String("secret_hash").
			NotEmpty().
			Sensitive(),
		field.JSON("scopes", []string{}).
			Default([]string{}),
		// The version of the external API the credential pins (ADR 0222), as an API token's.
		field.String("api_version").
			GoType(apiversion.Version("")).
			NotEmpty().
			Immutable(),
		field.Time("expires_at").
			Annotations(Attribute(reasonExpiry)).
			Optional().
			Nillable(),
		field.Time("revoked_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		field.Time("last_used_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// The User who made it, who owns a Workspace it creates when the request names nobody,
		// while they are an Organization Owner; null once they are deleted.
		field.Int64("created_by_id").
			Optional().
			Nillable(),
		// The OAuth client the User approved, for an agent connection; null for an Organization token.
		field.Int64("oauth_client_id").
			Optional().
			Nillable().
			Immutable(),
	}
}

func (OrganizationToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("organization", Organization.Type).
			Ref("tokens").
			Field("organization_id").
			Required().
			Unique().
			Immutable(),
		edge.From("created_by", User.Type).
			Ref("organization_tokens").
			Field("created_by_id").
			Unique(),
		// An agent connection ends with the client it was approved for.
		edge.From("oauth_client", OAuthClient.Type).
			Ref("organization_connections").
			Field("oauth_client_id").
			Unique().
			Immutable(),
		// The refresh tokens of an agent connection end with it.
		edge.To("refresh_tokens", OrganizationOAuthRefreshToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// A token's row is revoked, not deleted; the Invitations made with a deleted one admit nobody.
		edge.To("invitations", Invitation.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
		// The Idempotency-Keys it sent end with it.
		edge.To("idempotency_keys", OrganizationIdempotencyKey.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (OrganizationToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("organization_id"),
		index.Fields("created_by_id"),
		index.Fields("oauth_client_id"),
	}
}

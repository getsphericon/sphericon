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

// APIToken is a bearer credential of the external /api surface (and /mcp). Without a Membership
// it is the Workspace's API token, minted by hand with tokens:manage, which outlives the people
// who made it. With one it is a User's own credential (GLOSSARY, ADR 0061), which can do no more
// than the User's current Role allows and ends with the Membership (removal, Leaving, User
// deletion) through the cascade of membership_id: an Agent connection when it names the OAuth client the
// User consented to, a Personal token (like an Agent connection, but of no agent) when it names none.
type APIToken struct {
	ent.Schema
}

func (APIToken) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "api_tokens"},
		Audited{Action: "api_token", NameField: NameColumn},
	}
}

func (APIToken) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "api_tokens"}}
}

func (APIToken) Fields() []ent.Field {
	return []ent.Field{
		field.String(NameColumn).
			NotEmpty(),
		field.String("prefix").
			NotEmpty().
			Unique().
			Immutable(),
		field.String("secret_hash").
			NotEmpty().
			Sensitive(),
		field.JSON("scopes", []string{}).
			Default([]string{}),
		// The version of the external API the credential pins (ADR 0222): the current one when it is
		// made. A request without a Sphericon-Version header is answered at it.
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
		// The Membership of the User whose Agent connection or Personal token it is; null for the
		// Workspace's API token.
		field.Int64("membership_id").
			Optional().
			Nillable().
			Immutable(),
		// The OAuth client the User approved, for an Agent connection; null for a Personal token and for
		// the Workspace's API token. It needs a Membership: an Agent connection is a User's.
		field.Int64("oauth_client_id").
			Optional().
			Nillable().
			Immutable(),
	}
}

func (APIToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("membership", Membership.Type).
			Ref("agent_connections").
			Field("membership_id").
			Unique().
			Immutable(),
		// An Agent connection ends with the client it was approved for.
		edge.From("oauth_client", OAuthClient.Type).
			Ref("agent_connections").
			Field("oauth_client_id").
			Unique().
			Immutable(),
		// The Idempotency-Keys it sent end with it (ADR 0222).
		edge.To("idempotency_keys", IdempotencyKey.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// The Webhook endpoints that leave its changes out (ADR 0420). A revoked token keeps its row, so it
		// stays named; the row itself goes only with the Workspace.
		edge.From("excluding_webhook_endpoints", WebhookEndpoint.Type).
			Ref("excluded_tokens").
			Through("token_exclusions", WebhookEndpointExcludedToken.Type),
	}
}

func (APIToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "membership_id"),
		index.Fields("oauth_client_id"),
	}
}

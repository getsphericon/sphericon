package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WebhookEndpointExcludedToken is one API token whose changes a Webhook endpoint leaves out (ADR 0420):
// the edge table of the endpoint and the token, a presence row with no id of its own and no timestamps, as
// ContactTag. An endpoint with none leaves nothing out. The row is not audited: a change of the list is
// a change of its endpoint, whose entry records it.
type WebhookEndpointExcludedToken struct {
	ent.Schema
}

func (WebhookEndpointExcludedToken) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhook_endpoint_excluded_tokens"},
		field.ID("webhook_endpoint_id", "api_token_id"),
	}
}

func (WebhookEndpointExcludedToken) Mixin() []ent.Mixin {
	return []ent.Mixin{WorkspaceMixin{Ref: "webhook_endpoint_excluded_tokens"}}
}

func (WebhookEndpointExcludedToken) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("webhook_endpoint_id").Immutable(),
		field.Int64("api_token_id").Immutable(),
	}
}

func (WebhookEndpointExcludedToken) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("webhook_endpoint", WebhookEndpoint.Type).
			Field("webhook_endpoint_id").
			Required().
			Unique().
			Immutable().
			StorageKey(edge.Symbol("webhook_endpoint_excluded_tokens_webhook_endpoint_id")).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("api_token", APIToken.Type).
			Field("api_token_id").
			Required().
			Unique().
			Immutable().
			StorageKey(edge.Symbol("webhook_endpoint_excluded_tokens_api_token_id")).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (WebhookEndpointExcludedToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "webhook_endpoint_id"),
		index.Fields("workspace_id", "api_token_id"),
	}
}

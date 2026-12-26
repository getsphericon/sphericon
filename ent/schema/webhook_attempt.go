package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookattemptorigin"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// WebhookAttempt records the outcome of one outbound request, including retries and test sends.
type WebhookAttempt struct {
	ent.Schema
}

func (WebhookAttempt) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhook_attempt"},
	}
}

func (WebhookAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "webhook_attempts"}}
}

func (WebhookAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("webhook_endpoint_id").Immutable(),
		field.String("delivery_id").Immutable(),
		field.String("event_type").Immutable(),
		field.Int("http_status").Optional().Nillable().Immutable(),
		// How the attempt was made; set by whoever sends it, never defaulted.
		field.Enum("origin").GoType(webhookattemptorigin.Origin("")).Immutable(),
		field.Enum("error_kind").GoType(webhookerror.Kind("")).Optional().Nillable().Immutable(),
	}
}

func (WebhookAttempt) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("webhook_endpoint", WebhookEndpoint.Type).
			Ref("attempts").
			Field("webhook_endpoint_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (WebhookAttempt) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the endpoint's composite one.
		index.Fields("workspace_id", "webhook_endpoint_id", "id"),
		// The prune by age, over every Workspace.
		index.Fields("created_at"),
	}
}

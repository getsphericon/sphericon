package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/webhookerror"
)

// WebhookEndpointHealth is the current failure run of one webhook endpoint (ADR 0039, ADR 0168),
// written by the delivery worker with no actor, so it is not audited and moves no revision of the
// endpoint. One row per endpoint, made with it; the run is all nil while the endpoint is healthy, and a
// 2xx clears it. The pause of its receiver stands beside the run (ADR 0418).
type WebhookEndpointHealth struct {
	ent.Schema
}

func (WebhookEndpointHealth) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhook_endpoint_health"},
	}
}

func (WebhookEndpointHealth) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "webhook_endpoint_healths"}}
}

func (WebhookEndpointHealth) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("webhook_endpoint_id").
			Unique().
			Immutable(),
		// Failed deliveries in a row.
		field.Int("consecutive_failures").
			Optional().
			Nillable(),
		// When the current run of failures began.
		field.Time("failing_since").
			Optional().
			Nillable(),
		// Closed kind of the latest failure; http_status carries last_error_status.
		field.Enum("last_error_kind").
			GoType(webhookerror.Kind("")).
			Optional().
			Nillable(),
		field.Int("last_error_status").
			Optional().
			Nillable(),
		field.Time("last_failure_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// Until when the receiver is paused, and the status of the answer that asked for it: written with
		// the refusal of a delivery and read by every replica (ADR 0418). A time that has passed says
		// nothing.
		field.Time("paused_until").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		field.Int("paused_status").
			Optional().
			Nillable(),
	}
}

func (WebhookEndpointHealth) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("webhook_endpoint", WebhookEndpoint.Type).
			Ref("health").
			Field("webhook_endpoint_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (WebhookEndpointHealth) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the endpoint's composite one.
		index.Fields("workspace_id", "webhook_endpoint_id"),
	}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/apiversion"
	"github.com/getsphericon/sphericon/internal/vocabulary/webhookdisabled"
)

// WebhookEndpoint is a workspace-scoped HTTP destination that receives domain
// events. The signing secret is stored encrypted (like integration creds); the
// "webhooks" bus subscriber fans matching events out to a river delivery job.
type WebhookEndpoint struct {
	ent.Schema
}

func (WebhookEndpoint) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "webhook_endpoints"},
		Audited{Action: "webhook_endpoint", NameField: "url", NameIsURL: true},
	}
}

func (WebhookEndpoint) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "webhook_endpoints"}, RevisionMixin{}}
}

func (WebhookEndpoint) Fields() []ent.Field {
	return []ent.Field{
		// The URL may carry a secret (a token in the path or query), so a diff records
		// only that it changed, and the name snapshot keeps the origin alone.
		field.String("url").
			NotEmpty().
			Annotations(Sensitive{}),
		// HMAC signing secret, encrypted at rest via internal/kernel/secrets.Cipher.
		field.String("secret_encrypted").
			Sensitive(),
		// The secret a Key rotation replaced, sealed like secret_encrypted: it signs beside the
		// current one until previous_secret_expires_at (ADR 0345).
		field.String("previous_secret_encrypted").
			Optional().
			Nillable().
			Sensitive(),
		// When the latest Key rotation started; null until the first one.
		field.Time("secret_rotated_at").
			Optional().
			Nillable().
			Annotations(Attribute(reasonHistory)),
		// When the previous secret stops signing. A rotation is one write conditioned on this moment
		// being null or past, so a rotation during an overlap writes nothing; a read compares it with
		// the clock.
		field.Time("previous_secret_expires_at").
			Optional().
			Nillable().
			Annotations(Attribute("the end of the previous secret's overlap, written with the rotation it belongs to; the next rotation's conditional write and a read compare it with the clock")),
		// The version of the external API the endpoint pins (ADR 0222): the current one when it is made.
		// Each delivery names it in Sphericon-Version.
		field.String("api_version").
			GoType(apiversion.Version("")).
			NotEmpty().
			Immutable(),
		// Event names this endpoint subscribes to; empty/nil means all events.
		field.Strings("event_types").
			Optional(),
		// When the endpoint was turned off (nil = enabled), with disabled_reason saying why.
		// Written by an owner or by the delivery worker, so a write is a compare-and-swap
		// on nil.
		field.Time("disabled_at").
			Annotations(Machine()).
			Optional().
			Nillable(),
		// An explicit owner enable starts a new health generation, and so do a new URL and an enable of
		// another endpoint of the Workspace with this URL, which end the pause of the receiver (ADR 0418).
		// A delivery loaded before that reset can finish its HTTP request, but its result cannot change
		// this run. Null is the initial generation, before any of them.
		field.Int64("health_generation").
			Optional().
			Nillable().
			NonNegative().
			// Moved by the enable or the new URL it follows from, which the entry records.
			Annotations(Derived{}),
		// Why the endpoint is off (ADR 0039): an owner turned it off, the receiver answered 410,
		// or deliveries failed for longer than the window. Set exactly when disabled_at is.
		field.Enum("disabled_reason").
			GoType(webhookdisabled.Reason("")).
			Optional().
			Nillable(),
	}
}

func (WebhookEndpoint) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("attempts", WebhookAttempt.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("deliveries", WebhookDelivery.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
		// The API tokens whose changes it leaves out (ADR 0420).
		edge.To("excluded_tokens", APIToken.Type).
			Through("token_exclusions", WebhookEndpointExcludedToken.Type),
		// Its failure run (ADR 0168) dies with it.
		edge.To("health", WebhookEndpointHealth.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (WebhookEndpoint) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "disabled_at"),
	}
}

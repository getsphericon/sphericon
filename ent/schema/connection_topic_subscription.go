package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/topicstate"
)

// ConnectionTopicSubscription is what the app keeps of one topic subscription of a Connection
// (ADR 0350): its parameters, its desired and actual state and its own callback key. One row per
// topic the Provider holds, or may hold, a registration of; a confirmed removal deletes it.
type ConnectionTopicSubscription struct {
	ent.Schema
}

func (ConnectionTopicSubscription) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connection_topic_subscriptions"},
	}
}

func (ConnectionTopicSubscription) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_topic_subscriptions"}}
}

func (ConnectionTopicSubscription) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Immutable(),
		// The stable identifier of the topic in the adapter's manifest.
		field.String("topic_id").NotEmpty().Immutable(),
		// The name the manifest last gave the topic, which still names it once no manifest does.
		field.String("display_name").NotEmpty(),
		field.JSON("parameters", map[string]string{}).Optional().Sensitive(),
		// The distinct sets of parameters asked for since the last change the Provider confirmed, that
		// one's included: an adapter is told them, to remove what an earlier call registered.
		field.JSON("asked_parameters", []map[string]string{}).Optional().Sensitive(),
		// The verification settings made for this address, sealed: the secret this app makes for a
		// Provider that takes one, and what the service made itself, such as its signing secret. They
		// stand over the reception settings of the Connection.
		field.String("verification_settings_encrypted").Optional().Sensitive(),
		field.Bool("desired_active").
			Annotations(Attribute("what the Member last asked for")),
		field.Bool("active").
			Annotations(Attribute("what the Provider last confirmed")),
		field.Enum("subscription_state").
			GoType(topicstate.State("")).
			Annotations(Machine()),
		// Names the change in flight, so that only its own answer settles it; unset once answered.
		field.String("operation").Optional().Sensitive(),
		// Lease: until it ends no other change of the subscription starts, so the Provider is asked
		// for one at a time. The ask sets it and the answer clears it.
		field.Time("lease_ends_at").Optional().Nillable().
			Annotations(Attribute("how long the change in flight may still wait for its answer; subscription_state is the state")),
		// Why the Provider did not confirm the last change.
		field.String("issue").Optional(),
		field.Time("reapply_at").Optional().Nillable().
			Annotations(Attribute("when a confirmed subscription is applied again")),
		field.Time("registered_at").Immutable().
			Annotations(Attribute("cutoff between imported history and live deliveries")),
		// The key of the subscription's own address, /hooks/connections/{key}: like an ingest_key it
		// names the Connection and is no authentication, which is the adapter's signature.
		field.String("callback_key").NotEmpty().Unique().Immutable().Sensitive(),
		// The address the Provider was given, which it goes on delivering to if the origin changes.
		field.String("callback_url").NotEmpty().Immutable().Sensitive(),
	}
}

func (ConnectionTopicSubscription) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("topic_subscriptions").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConnectionTopicSubscription) Indexes() []ent.Index {
	return []ent.Index{
		// Also serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id", "topic_id").Unique(),
	}
}

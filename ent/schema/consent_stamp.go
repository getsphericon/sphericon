package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/channels"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendingsource"
)

// ConsentStampSourceIndex is the stamp's key: one row per (Channel, Destination, Sending source).
const ConsentStampSourceIndex = "consent_stamps_ws_channel_dest_source"

// ConsentStamp is when the Consent observations that set the consent states of one (Channel,
// Destination, Sending source) occurred (ADR 0154): the opt-out state (an Unsubscribe, or the
// return that lifted it) and, on the `everything` source, the Confirmation state (a Confirmation,
// or the opt-out that withdrew it) and the Engagement tracking consent (ADR 0120), which has no
// Sending source. It outlives the Unsubscribe row a return deletes, so a late,
// older stop is compared with the return. A new observation changes a state only when it occurred
// later. It also keeps the stores that last said the address refuses marketing (ADR 0384). The row is also what serializes the observations of its key: each takes it FOR UPDATE
// first. Only internal/domain/contacts/consentstamps writes it. Keyed by the Destination like the
// Unsubscribe, but an sms stamp by the number's hash (lowercase hex SHA-256), never the number, so
// it holds nothing an Erasure must find (ADR 0021).
type ConsentStamp struct {
	ent.Schema
}

func (ConsentStamp) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "consent_stamps"}, entsql.WithUpsert(true)}
}

func (ConsentStamp) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "consent_stamps"}}
}

func (ConsentStamp) Fields() []ent.Field {
	return []ent.Field{
		field.Enum("channel").
			GoType(channels.Channel("")).
			Immutable(),
		field.String("destination").
			NotEmpty(),
		// The kind of the Sending source; an `automation` source names its Automation in
		// automation_id and a `topic` source its Topic in topic_id, and no other kind names either
		// (sendingsource.Of).
		field.Enum("sending_source").
			GoType(sendingsource.Kind("")).
			Immutable(),
		// The Automation of an `automation` Sending source; nil on every other kind.
		field.Int64("automation_id").
			Optional().
			Nillable().
			Immutable(),
		// The Topic of a `topic` Sending source; nil on every other kind.
		field.Int64("topic_id").
			Optional().
			Nillable().
			Immutable(),
		// When the observation that set the opt-out state occurred: a stop, or a return that
		// lifted one. Nil until one has.
		field.Time("opt_out_occurred_at").
			Optional().
			Nillable().
			Annotations(Attribute("the occurrence an observation is compared with; no move of a lifecycle reads it")),
		// On WhatsApp's everything stamp, the latest START also orders source opt-outs
		// that were still in flight when the keyword arrived. A resume leaves it alone.
		field.Time("whatsapp_start_occurred_at").
			Optional().
			Nillable().
			Annotations(Attribute("the keyword occurrence used to order source refusals")),
		// The Integration whose own sequence numbered that observation (a Telegram bot's
		// update_id), with its number: two observations of one bot are ordered by it.
		field.Int64("opt_out_integration_id").
			Optional().
			Nillable().
			Annotations(NoKey{
				Reason: "a snapshot of the bot whose sequence numbered the observation; it outlives the Integration, whose ids are never reused",
			}),
		field.Int64("opt_out_sequence").
			Optional().
			Nillable(),
		// When the observation that set the Confirmation state occurred: a Confirmation, or the
		// opt-out of everything that withdrew it. Only on the `everything` source.
		field.Time("confirmation_occurred_at").
			Optional().
			Nillable().
			Annotations(Attribute("the occurrence an observation is compared with; no move of a lifecycle reads it")),
		// When the observation that set the Engagement tracking consent occurred: a `granted` or a
		// `denied`. Only on the `everything` source.
		field.Time("engagement_tracking_occurred_at").
			Optional().
			Nillable().
			Annotations(Attribute("the occurrence an observation is compared with; no move of a lifecycle reads it")),
		// The stores (a Provider and its account) that last said this address refuses marketing
		// email, so a refusal said again without its time is not a new one (ADR 0384). Only on the
		// email `everything` source.
		field.Strings("refusing_stores").
			Optional(),
	}
}

func (ConsentStamp) Indexes() []ent.Index {
	return []ent.Index{
		// Its NULLs count as one value (NULLS NOT DISTINCT): every source but an Automation's
		// has no automation_id, and every one but a Topic's no topic_id.
		index.Fields("workspace_id", "channel", "destination", "sending_source", "automation_id", "topic_id").
			Unique().
			Annotations(entsql.IndexNullsNotDistinct()).
			StorageKey(ConsentStampSourceIndex),
		// The Automation and the Topic have no index of their own: they go only with their Workspace,
		// after these rows.
	}
}

func (ConsentStamp) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("automation", Automation.Type).Field("automation_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
		edge.To("topic", Topic.Type).Field("topic_id").Unique().Immutable().
			Annotations(entsql.OnDelete(entsql.Restrict)),
	}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// TrackingAttempt records one sanitized tracking submission for the Live Events view.
type TrackingAttempt struct{ ent.Schema }

func (TrackingAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "tracking_attempts"}}
}

func (TrackingAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.Int64("contact_id").Optional().Nillable(),
		field.String("request_id").Immutable(),
		field.String("source").Immutable(),
		field.String("action").Optional(),
		field.String("outcome"),
		field.String("reason").Optional(),
		field.String("visitor_id").Optional(),
		field.String("subject_id").Optional(),
		field.String("client_event_id").Optional(),
		field.String("email").Optional(),
		field.String("phone").Optional(),
		field.JSON("payload", map[string]any{}).Optional(),
		field.Bool("identity_token_present").Default(false).Annotations(Attribute(reasonFact)),
		field.String("identity_verification").Optional(),
	}
}

func (TrackingAttempt) Edges() []ent.Edge {
	return []ent.Edge{edge.To("contact", Contact.Type).Field("contact_id").Unique().Annotations(entsql.OnDelete(entsql.Cascade))}
}

func (TrackingAttempt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "created_at", "id"),
		index.Fields("created_at"),
		index.Fields("workspace_id", "contact_id"),
	}
}

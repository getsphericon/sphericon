package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailaddress"
	"github.com/getsphericon/sphericon/internal/vocabulary/trackingcall"
)

// TrackingAttempt records one sanitized tracking submission for the Live Events view.
type TrackingAttempt struct{ ent.Schema }

func (TrackingAttempt) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "tracking_attempts"}}
}

func (TrackingAttempt) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("contact_id").Optional().Nillable(),
		field.String("request_id").Immutable(),
		field.String("source").Immutable(),
		// The call the attempt records (ADR 0236, 0171): an Event (the tracker's, and an Event source's
		// track, page and screen), or an identify, group or alias. The action is the Event's and empty for
		// any other call.
		field.Enum("call").GoType(trackingcall.Call("")).Immutable(),
		field.String("action").Optional(),
		field.String("outcome"),
		field.String("reason").Optional(),
		field.String("visitor_id").Optional(),
		// The Event source the attempt came through (ADR 0236); null for the tracker's and the API's.
		// With visitor_id it names the Visitor, whose namespace the Event source's is.
		field.Int64("event_source_id").Optional().Nillable(),
		// The authenticated input of this attempt, for per-input Live Events (ADR 0300).
		field.Int64("event_source_input_id").Optional().Nillable().Immutable(),
		field.String("subject_id").Optional(),
		field.String("client_event_id").Optional(),
		field.String("email").GoType(emailaddress.Address("")).Optional(),
		field.String("phone").Optional(),
		field.JSON("payload", map[string]any{}).Optional(),
		field.Bool("identity_token_present").Default(false).Annotations(Attribute(reasonFact)),
		field.String("identity_verification").Optional(),
	}
}

func (TrackingAttempt) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("contact", Contact.Type).Field("contact_id").Unique().Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("event_source", EventSource.Type).Field("event_source_id").Unique().Annotations(entsql.OnDelete(entsql.NoAction)),
		edge.To("event_source_input", EventSourceInput.Type).Field("event_source_input_id").
			Unique().Immutable().Annotations(entsql.OnDelete(entsql.NoAction)),
	}
}

func (TrackingAttempt) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("workspace_id", "created_at", "id"),
		index.Fields("created_at"),
		index.Fields("workspace_id", "contact_id"),
		// Backs stitching a Visitor's attempts onto a Contact at Identify time (events.StitchVisitor).
		index.Fields("workspace_id", "visitor_id").
			Annotations(entsql.IndexWhere("contact_id IS NULL AND visitor_id IS NOT NULL")),
		index.Fields("workspace_id", "event_source_input_id", "created_at", "id").
			Annotations(entsql.IndexWhere("event_source_input_id IS NOT NULL")),
	}
}

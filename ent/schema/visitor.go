package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/visitornamespace"
)

// Visitor is an anonymous device/browser identity — a visitor_id cookie, unique per
// workspace. Before Identify it may belong to no Contact (contact_id null); Identify
// binds it to a Contact, and one Contact owns many Visitors (the same person across
// devices).
type Visitor struct {
	ent.Schema
}

func (Visitor) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "visitors"},
		entsql.WithUpsert(true),
	}
}

func (Visitor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "visitors"}}
}

func (Visitor) Fields() []ent.Field {
	return []ent.Field{
		field.String("visitor_id").
			NotEmpty(),
		// The Event source whose anonymousId this Visitor is (ADR 0236); null for the tracker's
		// Visitors. The ids of the tracker and of each Event source are separate namespaces.
		field.Int64("event_source_id").
			Optional().
			Nillable().
			Immutable(),
		// Null until Identify resolves who this device is.
		field.Int64("contact_id").
			Optional().
			Nillable(),
		field.Time("last_seen_at").
			Annotations(Attribute(reasonLatest)).
			Default(time.Now),
	}
}

func (Visitor) Edges() []ent.Edge {
	return []ent.Edge{
		// Its Telegram chats and the Start tokens issued for it die with it.
		edge.To("bindings", Binding.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("start_tokens", StartToken.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.From("event_source", EventSource.Type).
			Ref("visitors").
			Field("event_source_id").
			Unique().
			Immutable(),
		edge.From("contact", Contact.Type).
			Ref("visitors").
			Field("contact_id").
			Unique(),
	}
}

func (Visitor) Indexes() []ent.Index {
	return []ent.Index{
		// One Visitor per id in each namespace, the tracker's (no Event source) and each Event
		// source's: its NULL Event source is one value (NULLS NOT DISTINCT).
		index.Fields("workspace_id", "event_source_id", "visitor_id").
			Unique().
			Annotations(entsql.IndexNullsNotDistinct()).
			StorageKey(visitornamespace.VisitorIndex),
		index.Fields("workspace_id", "contact_id"),
		// The Visitors nobody identified by when they were last seen: those the Workspace keeps no
		// longer (ADR 0215).
		index.Fields("workspace_id", "last_seen_at").
			StorageKey("visitors_unidentified_last_seen_at").
			Annotations(entsql.IndexWhere("contact_id IS NULL")),
	}
}

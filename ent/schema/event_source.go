package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EventSource is a Workspace's door for the Events and Identify calls one customer data platform
// forwards (ADR 0236): at most one per platform. Its Key is kept as a prefix and a hash, like an API
// token's, and shown once. Removing it archives it (ADR 0100: a row a person comes back to), and
// creating the platform's Event source again brings the same row back with a new Key, so the
// Visitors that refer to it continue.
type EventSource struct {
	ent.Schema
}

func (EventSource) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "event_sources"},
		Audited{Action: "event_source", NameField: "platform"},
	}
}

func (EventSource) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "event_sources"}, ArchiveMixin{}}
}

func (EventSource) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The platform the Event source receives from. Set once: another platform is another row.
		field.Enum("platform").
			Values("segment", "rudderstack").
			Immutable(),
		// The public half of the Key, by which the Event source is found. Drawn at random, and
		// replaced with the Key by a regeneration.
		field.String("key_prefix").
			NotEmpty().
			Unique().
			Annotations(UniqueOverAll{
				Reason: "a prefix is drawn at random and names one Event source, an archived one included, which brings its row back",
			}),
		field.String("key_hash").
			NotEmpty().
			Sensitive().
			Annotations(Sensitive{}),
		// Whether the Event source receives only from server-side sources, which makes its Identify
		// proven (ADR 0236). Off by default: a platform forwards browser calls too, and an Identify
		// through it is then a claim (ADR 0171). An Owner or Admin declares it.
		field.Bool("server_only").
			Annotations(Attribute("a setting the Identify intake reads on each call; no move of the row depends on it")).
			Default(false),
		// When the Key was last replaced; nil while the first one stands.
		field.Time("regenerated_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
	}
}

func (EventSource) Edges() []ent.Edge {
	return []ent.Edge{
		// Its anonymousIds. The row is archived, never deleted: the cascade only keeps a Visitor
		// from being left to the tracker's namespace by a delete.
		edge.To("visitors", Visitor.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (EventSource) Indexes() []ent.Index {
	return []ent.Index{
		// One Event source per platform for ever: creating it again after a removal brings the row
		// back instead of making another.
		index.Fields("workspace_id", "platform").
			Unique().
			Annotations(UniqueOverAll{Reason: "a removed Event source comes back with its row, so no second row of the platform exists"}),
	}
}

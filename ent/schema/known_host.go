package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// KnownHost is a host the Workspace has sent to by a send a person confirmed in the app (ADR 0132):
// their Schedule or Send of a Broadcast, or Publish of an Automation or a Rule, writes the hosts its
// messages and HTTP calls reach, in the transaction of that move, so the next review does not mark
// them new. Nothing a token or an Agent connection did, and no
// Test or Transactional send, writes one, so an agent cannot make its own host familiar. The row is
// written once (its created_at is when the host was first confirmed) and a later confirmation of
// the host leaves it as it is. The Workspace's Sending and Tracking domains count as known without a
// row.
type KnownHost struct {
	ent.Schema
}

func (KnownHost) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "known_hosts"},
		entsql.WithUpsert(true),
	}
}

func (KnownHost) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "known_hosts"}}
}

func (KnownHost) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The host as contenthosts.Normalize writes it: lower case, ASCII, no port.
		field.String("host").
			NotEmpty().
			Immutable(),
		// The User whose confirmed send first went to the host; null once that User is deleted.
		field.Int64("user_id").
			Optional().
			Nillable().
			Immutable(),
	}
}

func (KnownHost) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("user", User.Type).
			Field("user_id").
			Unique().
			Immutable().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (KnownHost) Indexes() []ent.Index {
	return []ent.Index{
		// A Workspace knows a host once: a confirmation inserts ON CONFLICT on it.
		index.Fields("workspace_id", "host").
			Unique(),
		index.Fields("user_id"),
	}
}

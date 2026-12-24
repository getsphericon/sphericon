package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ConnectionSystemState is what the app keeps of one Connection for itself (ADR 0168): the change of
// its OAuth grant in flight, the tokens a refresh brought and when a store was last synchronized. No
// member edits it, so it lives beside the Connection and moves no revision of it; one row per
// Connection that has any of it, made by the first such write.
type ConnectionSystemState struct {
	ent.Schema
}

func (ConnectionSystemState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connection_system_state"},
		entsql.WithUpsert(true),
	}
}

func (ConnectionSystemState) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_system_states"}}
}

func (ConnectionSystemState) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").
			Unique().
			Immutable(),
		// The OAuth grant as the last refresh left it; unset while the grant is the one a member
		// authorized (Connection.authorization_encrypted), which a member's change clears.
		field.String("refreshed_authorization_encrypted").Optional().Sensitive(),
		// Names the change of the OAuth grant in flight, so that only its own answer is recorded;
		// unset once answered.
		field.String("grant_operation").Optional().Sensitive(),
		// Lease: until it ends no other change of the grant starts, since a refresh token may work
		// only once. The change sets it and its answer clears it.
		field.Time("grant_lease_ends_at").Optional().Nillable().
			Annotations(Attribute("how long the change in flight may still wait for its answer")),
		field.Time("last_store_sync_at").Optional().Nillable().
			Annotations(Attribute("most recent successful store synchronization for display")),
	}
}

func (ConnectionSystemState) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("system_state").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConnectionSystemState) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id"),
	}
}

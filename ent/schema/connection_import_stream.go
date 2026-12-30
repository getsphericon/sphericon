package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/importstream"
)

// ConnectionImportStream is what the app keeps of one Import stream of a Connection (ADR 0350): its
// settings, progress, position and reconciliation window. Imports write it, so it lives beside the
// Connection and each stream beside the others; one row per configured stream of a Connection.
type ConnectionImportStream struct {
	ent.Schema
}

func (ConnectionImportStream) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connection_import_streams"},
	}
}

func (ConnectionImportStream) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_import_streams"}}
}

func (ConnectionImportStream) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Immutable(),
		// The stable identifier of the stream in the adapter's manifest.
		field.String("stream_id").NotEmpty().Immutable(),
		// The name the manifest last gave the stream, which still names it once no manifest does.
		field.String("display_name").NotEmpty(),
		field.JSON("settings", importstream.Settings{}).Sensitive(),
		// Where the import's run stands.
		field.Enum("import_state").GoType(importstream.Phase("")).Annotations(Machine()),
		// When a run of the import was first started. A save of the settings puts the stream back to
		// idle and keeps this.
		field.Time("import_started_at").Optional().Nillable().Annotations(Latch()),
		field.JSON("progress", importstream.Progress{}),
		// The adapter's opaque position of the next historical page.
		field.Bytes("checkpoint").Optional().Sensitive(),
		// The historical cutoff of a stream that also receives its records live.
		field.Time("occurred_before").Optional().Nillable(),
		// Counts the writes of the settings and the position: a page read before another write of
		// them is dropped.
		field.Int64("revision").Default(0),
		// The window left to read of a reconciled stream; unset while the stream is not reconciled.
		field.JSON("reconciliation", &importstream.Reconciliation{}).Optional().Sensitive(),
		// When the reconciliation is next due; unset with the window.
		field.Time("reconcile_at").Optional().Nillable().
			Annotations(Attribute("when the sweep next queues the read; no move is conditioned on it")),
	}
}

func (ConnectionImportStream) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("import_streams").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConnectionImportStream) Indexes() []ent.Index {
	return []ent.Index{
		// Also serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id", "stream_id").Unique(),
	}
}

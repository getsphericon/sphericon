package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// ConnectionSyncRun is one execution of an Import stream of a Connection (ADR 0350), one load of a
// table of its Warehouse feed (ADR 0417), or one read of its ad spend (ADR 0427): its start and end, its
// result, its counts and a safe error code. Of the records it holds only the id of the last one it skipped, and it holds no credential and no text of the
// Provider. The daily sweep removes it 30 days after it finished.
type ConnectionSyncRun struct {
	ent.Schema
}

func (ConnectionSyncRun) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "connection_sync_runs"},
	}
}

func (ConnectionSyncRun) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "connection_sync_runs"}}
}

func (ConnectionSyncRun) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Immutable(),
		// The stable identifier of the stream in the adapter's manifest, or the feed's table; `ad_spend` of a read of ad spend.
		field.String("stream_id").NotEmpty().Immutable(),
		field.Enum("kind").GoType(syncrun.Kind("")).Immutable(),
		field.Enum("run_state").GoType(syncrun.State("")).Annotations(Machine()),
		field.Enum("error_code").GoType(syncrun.ErrorCode("")).Optional().Nillable(),
		field.Int64("created").Default(0),
		field.Int64("updated").Default(0),
		field.Int64("skipped").Default(0),
		field.Int64("processed").Default(0),
		// The last record skipped: its id at the service, and why.
		field.String("skipped_record_id").Optional().Nillable(),
		field.Enum("skip_reason").GoType(syncrun.SkipReason("")).Optional().Nillable(),
		field.Time("started_at").Immutable().Annotations(Attribute(reasonFact)),
		// Unset while the run goes on.
		field.Time("finished_at").Optional().Nillable().
			Annotations(Attribute("when the run ended, written by the same update as its state; only the retention sweep reads it, no move does")),
	}
}

func (ConnectionSyncRun) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("sync_runs").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (ConnectionSyncRun) Indexes() []ent.Index {
	return []ent.Index{
		// The stream's runs, newest first, and both foreign keys.
		index.Fields("workspace_id", "connection_id", "stream_id", "id"),
		// The sweep's.
		index.Fields("finished_at"),
	}
}

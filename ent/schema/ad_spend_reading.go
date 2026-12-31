package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/adspendoverlap"
	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
)

// AdSpendReading is that a Connection reads what the campaigns of its ad account spent (ADR 0427): the whole
// history first, then the last 30 days anew each day. It exists while a Member has the reading turned on. A
// read takes a period page by page, and the row holds how far it came, so that one cut short goes on from there.
type AdSpendReading struct {
	ent.Schema
}

func (AdSpendReading) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "ad_spend_readings"},
	}
}

func (AdSpendReading) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "ad_spend_readings"}}
}

func (AdSpendReading) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Unique().Immutable(),
		// The ad account the rest is of, null before the first page. New credentials may be of another account, whose
		// history is then read from its start.
		field.String("account_id").Optional().Nillable(),
		// The read under way: when it began, which marks the rows it brings, its period, and the checkpoint of the
		// page before. All are null between two reads.
		field.Time("read_started_at").Optional().Nillable().
			Annotations(Attribute("names the read under way, null between two")),
		field.Time("first_day").Optional().Nillable().SchemaType(calendarDay),
		field.Time("last_day").Optional().Nillable().SchemaType(calendarDay),
		field.Bytes("checkpoint").Optional().Sensitive(),
		// The last day of the last period read whole, null until the history was.
		field.Time("read_until").Optional().Nillable().SchemaType(calendarDay),
		field.Time("last_read_at").Optional().Nillable().
			Annotations(Attribute("when a period was last read whole")),
		field.Time("next_read_at").
			Annotations(Attribute("when the next page is due")),
		// What the reads do with spend a person gives for the same campaigns and days, for each place a Member chose for.
		field.JSON("overlap_choices", []adspendoverlap.Settled{}).Optional(),
		// The places without a choice that a page met such spend in, and since when the read waits for one.
		field.JSON("overlap", []adspendoverlap.Elsewhere{}).Optional(),
		field.Time("overlap_found_at").Optional().Nillable().
			Annotations(Attribute("since when the read waits for a Member's choice, null while it does not")),
		// Why the last page was not read, null once one is.
		field.Enum("error_code").GoType(syncrun.ErrorCode("")).Optional().Nillable(),
		// How many tries in a row failed, which is what the pauses between them grow with.
		field.Int("failures").NonNegative().Default(0),
		field.Time("failing_since").Optional().Nillable().
			Annotations(Attribute("when the first of the failures in a row was recorded, or since when a platform that only asks to wait let no period be read whole")),
	}
}

func (AdSpendReading) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("ad_spend_reading").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (AdSpendReading) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id"),
		// The sweep's, across Workspaces.
		index.Fields("next_read_at"),
	}
}

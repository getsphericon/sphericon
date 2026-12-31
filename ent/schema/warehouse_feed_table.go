package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/syncrun"
	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// xid8 is the type of a transaction's id that never wraps.
var xid8 = map[string]string{dialect.Postgres: "xid8"}

// WarehouseFeedTable is one table of a Warehouse feed (ADR 0417): how far it was loaded, and when it is
// loaded next. A call takes what was written after the position of the table and before the oldest transaction
// still running, in the order of the write stamp and then of the id: first the removals, then the rows. Each
// has a position of its own, the stamp and the id of the last one the database took, moved after every call,
// so that a load cut short goes on from there. The first load, and one that starts over, takes every row there
// is instead, and what follows it goes on from history_xid.
type WarehouseFeedTable struct {
	ent.Schema
}

func (WarehouseFeedTable) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "warehouse_feed_tables"},
	}
}

func (WarehouseFeedTable) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "warehouse_feed_tables"}}
}

func (WarehouseFeedTable) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("feed_id").Immutable(),
		// The table's name in the customer's database.
		field.Enum("table_name").GoType(warehousefeedstate.Table("")).Immutable(),
		field.Enum("load_state").
			GoType(warehousefeedstate.LoadState("")).
			Annotations(Machine()),
		// The last removal the database took. Of a removal and of a row alike, the id is that of the last one
		// written by the transaction beside it, 0 for none of them.
		field.Uint64("removed_xid").SchemaType(xid8),
		field.Int64("removed_last").NonNegative(),
		// The log keeps a removal for a while only (analyticsstore.Retention), so past that age the position
		// says nothing of what the copy lacks, and the table starts over.
		field.Time("removals_read_at").
			Annotations(Attribute("when every removal up to the position was read")),
		// The last row the database took.
		field.Uint64("loaded_xid").SchemaType(xid8),
		field.Int64("loaded_last").NonNegative(),
		// The oldest transaction running when the load of the whole history began. What was written since is
		// read again after it.
		field.Uint64("history_xid").SchemaType(xid8),
		// Which columns the rows of the table have, or get in the load anew that was asked for: how often it had gained
		// some (definition.columnsGained) by the release that asked. An earlier release, whose number is lower, leaves
		// the table alone, and a later one has it loaded anew. The release before this column gives a table the lowest number, by the database's default.
		field.Int("columns_gained").NonNegative().Annotations(entsql.Default("0")),
		// The PostgreSQL cluster whose transactions the positions count (postgres.Cluster). A database restored
		// from a dump into another one keeps the positions and counts from a number of its own. 0 while the server
		// did not name it.
		field.Int64("cluster"),
		// Why the table is loaded anew, null while it is not.
		field.Enum("start_over_reason").GoType(warehousefeedstate.StartOverReason("")).Optional().Nillable(),
		// The name of the load anew that is under way, new for each. Empty while the next call is to begin one.
		field.String("reload").Optional(),
		// When the load under way goes on, or the next one starts.
		field.Time("next_load_at").
			Annotations(Attribute("when the next call is due")),
		// A load beside the interval, which leaves next_load_at as it is. Null once it ended.
		field.Time("extra_load_at").Optional().Nillable().
			Annotations(Attribute("when the load a Member asked for beside that of the interval is due, null for none")),
		field.Time("last_loaded_at").Optional().Nillable().
			Annotations(Attribute("the moment up to which the table last had all there was")),
		// Why the last call failed, null once one succeeds.
		field.Enum("error_code").GoType(syncrun.ErrorCode("")).Optional().Nillable(),
		// How many calls in a row failed, which is what the pauses between the tries grow with.
		field.Int("failures").NonNegative().Default(0),
		field.Time("failing_since").Optional().Nillable().
			Annotations(Attribute("when the first of the failures in a row was recorded")),
		// Set by a failure that no other try mends: nothing loads the table until its Connection is
		// authorized again.
		field.Time("stopped_at").Optional().Nillable().Annotations(Machine()),
		// Lease: until it ends no other job loads the table. It outlasts the deadline of the call it was taken
		// for, so that nothing of a call that was never answered still runs in the customer's database.
		field.Time("lease_ends_at").Optional().Nillable().
			Annotations(Attribute("how long a call in flight may still write")),
		// Names the job in flight, so that only its own answer moves the row.
		field.String("operation").Optional().Sensitive(),
	}
}

func (WarehouseFeedTable) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("feed", WarehouseFeed.Type).
			Ref("tables").
			Field("feed_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (WarehouseFeedTable) Indexes() []ent.Index {
	return []ent.Index{
		// Also serves both foreign keys: the Workspace's and the feed's composite one.
		index.Fields("workspace_id", "feed_id", "table_name").Unique(),
		// The sweep's, across Workspaces.
		index.Fields("next_load_at"),
		index.Fields("extra_load_at").Annotations(entsql.IndexWhere("extra_load_at IS NOT NULL")),
	}
}

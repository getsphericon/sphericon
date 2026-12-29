package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/warehousefeedstate"
)

// WarehouseFeed is a Warehouse feed that is turned on (ADR 0417): the Workspace's data goes into the
// database a Connection names. What each of its tables has taken is a row of its own
// (WarehouseFeedTable), so that one that fails does not stop the others.
type WarehouseFeed struct {
	ent.Schema
}

func (WarehouseFeed) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "warehouse_feeds"},
	}
}

func (WarehouseFeed) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "warehouse_feeds"}}
}

func (WarehouseFeed) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("connection_id").Unique().Immutable(),
		// How often its tables are loaded.
		field.Enum("load_interval").GoType(warehousefeedstate.Interval("")),
	}
}

func (WarehouseFeed) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("connection", Connection.Type).
			Ref("warehouse_feed").
			Field("connection_id").
			Unique().
			Required().
			Immutable(),
		edge.To("tables", WarehouseFeedTable.Type).Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

func (WarehouseFeed) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Connection's composite one.
		index.Fields("workspace_id", "connection_id"),
	}
}

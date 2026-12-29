package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"

	"github.com/getsphericon/sphericon/internal/vocabulary/tablecolumn"
)

// WrittenXIDColumn is WrittenXIDMixin's column.
const WrittenXIDColumn = tablecolumn.WrittenXID

// WrittenXIDMixin gives a table whose changes are followed the transaction that last wrote each row
// (ADR 0347, which reuses ADR 0251's horizon): `xid8`, which never wraps. Its two readers, the
// Analytics store and a Warehouse feed (ADR 0417), read rows up to the oldest transaction still
// running, so neither passes a row that has yet to commit. internal/app/entclient's WrittenXID hook
// stamps it on every create and update, the transaction's id read once; a row written past ent (the
// fixtures) takes the database default, the id of the transaction that wrote it. A write no ent
// mutation makes, a foreign key's action, stamps nothing: whoever causes one writes the row first.
type WrittenXIDMixin struct {
	mixin.Schema
}

func (WrittenXIDMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Uint64(WrittenXIDColumn).
			SchemaType(map[string]string{dialect.Postgres: "xid8"}).
			Annotations(entsql.DefaultExpr("pg_current_xact_id()")),
	}
}

// Indexes give each reader its own: a table that takes the mixin has a workspace_id column.
func (WrittenXIDMixin) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the Analytics store's loader (ADR 0347): the rows written between two transactions,
		// of every Workspace it keeps, in the order they were written.
		index.Fields(WrittenXIDColumn, "id"),
		// Backs a Warehouse feed (ADR 0417): the rows of one Workspace written between two
		// transactions, without reading the other Workspaces' writes.
		index.Fields(WorkspaceColumn, WrittenXIDColumn, "id"),
	}
}

// Annotations declare the kind the mixin gives: a table whose changes are followed.
func (WrittenXIDMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{Streamed{}}
}

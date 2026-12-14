package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// WrittenXIDColumn is WrittenXIDMixin's column.
const WrittenXIDColumn = "written_xid"

// WrittenXIDMixin gives a table an Export stream reads the transaction that last wrote each row (ADR
// 0251): `xid8`, which never wraps. The Export streams' cursor is (written_xid, id), and a page stops
// before the oldest transaction still running, so it never passes a row that has yet to commit.
// internal/app/entclient's WrittenXID hook stamps it on every create and update, the transaction's
// id read once; a row written past ent (the fixtures) takes the database default, the id of the
// transaction that wrote it.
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

// Annotations declare the kind the mixin gives: a table an Export stream reads.
func (WrittenXIDMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{Streamed{}}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"

	"github.com/getsphericon/sphericon/internal/vocabulary/tablecolumn"
)

// WrittenXIDColumn is WrittenXIDMixin's column.
const WrittenXIDColumn = tablecolumn.WrittenXID

// WrittenXIDMixin gives a table the Analytics store reads the transaction that last wrote each row
// (ADR 0347, which reuses ADR 0251's horizon): `xid8`, which never wraps. The loader reads rows up to
// the oldest transaction still running, so it never passes a row that has yet to commit.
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

// Annotations declare the kind the mixin gives: a table the Analytics store reads.
func (WrittenXIDMixin) Annotations() []schema.Annotation {
	return []schema.Annotation{Streamed{}}
}

package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/mixin"
)

// TimeMixin gives every entity its int64 id and created_at and updated_at (ADR 0017), including
// append-only ones, for uniformity. The database default stamps a row written outside ent,
// as the fixture loader writes them.
type TimeMixin struct {
	mixin.Schema
}

func (TimeMixin) Fields() []ent.Field {
	return []ent.Field{
		field.Time(CreatedColumn).
			Annotations(Attribute(reasonHistory)).
			Default(time.Now).
			Immutable().
			Annotations(entsql.Default("CURRENT_TIMESTAMP")),
		field.Time(UpdatedColumn).
			Annotations(Attribute(reasonHistory)).
			Default(time.Now).
			UpdateDefault(time.Now).
			Annotations(entsql.Default("CURRENT_TIMESTAMP")),
		field.Int64("id").Immutable(),
	}
}

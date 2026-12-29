package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// SchemaState is the one row that records the database's Major and the oldest release that
// still runs on it (ADR 0033): the guard in internal/infra/db compares a starting binary with it.
// The first migration inserts the row (id 1); expand-only migrations never touch it and a
// destructive migration writes the Major and the floor. `sphericon migrate` writes who migrated.
// It belongs to the instance, not a Workspace.
type SchemaState struct {
	ent.Schema
}

func (SchemaState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "schema_state"},
	}
}

func (SchemaState) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (SchemaState) Fields() []ent.Field {
	return []ent.Field{
		// Major is the schema's Major as a counter: 1 for the first, plus one for each
		// destructive migration and each history collapse (ADR 0047). Releases map to it through
		// internal/infra/db's table of Majors.
		field.Int("major"),
		// Floor is the oldest release (a semver tag such as v0.4.7) that still runs on
		// this schema: the last release of the previous Major.
		field.String("floor"),
		// MigratedBy is the newest release (a semver tag such as v0.4.7) whose `migrate` has run to
		// its end here, with or without a migration to apply (ADR 0413). Null until a release build has.
		field.String("migrated_by").
			Optional().
			Nillable(),
	}
}

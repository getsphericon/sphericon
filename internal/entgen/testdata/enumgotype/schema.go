// Package enumgotype is a schema internal/entgen's tests load: an enum column on a vocabulary type,
// beside enums that take none (ADR 0311).
package enumgotype

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/ent/schema"
	"github.com/getsphericon/sphericon/internal/vocabulary/sendstate"
)

// Workspace is the tenant root the WorkspaceMixin's edge names.
type Workspace struct{ ent.Schema }

func (Workspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("things", Thing.Type),
	}
}

type Thing struct{ ent.Schema }

func (Thing) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "things"}}
}

func (Thing) Fields() []ent.Field {
	return []ent.Field{
		// Kept: an enum on a vocabulary type.
		field.Enum("mode").GoType(sendstate.SendState("")),
		// Broken: an enum ent generates its type for, and one on a type of its own package.
		field.Enum("kind").Values("a", "b"),
		field.Enum("level").GoType(Level("")),
	}
}

// Level is a type declared beside the schema, not under the vocabulary.
type Level string

func (Level) Values() []string { return []string{"low", "high"} }

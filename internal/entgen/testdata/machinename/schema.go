// Package machinename is a schema internal/entgen's tests load: machines named or typed against the
// rule of ADR 0243, beside one of each kind that keeps it.
package machinename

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
		// Kept: an enum named <x>_state and a moment named <x>_at.
		field.Enum("delivery_state").GoType(sendstate.SendState("")).Annotations(schema.Machine()),
		field.Time("verified_at").Optional().Nillable().Annotations(schema.Machine()),
		// Broken: a bool, an enum not named <x>_state, a time not named <x>_at, and a machine held
		// in neither an enum nor a time.
		field.Bool("enabled").Annotations(schema.Machine()),
		field.Enum("status").GoType(sendstate.SendState("")).Annotations(schema.Machine()),
		field.Enum("role").GoType(sendstate.SendState("")).Annotations(schema.Machine()),
		field.Enum("state").GoType(sendstate.SendState("")).Annotations(schema.Machine()),
		field.Time("span_start").Annotations(schema.Machine()),
		field.Int("position").Annotations(schema.Machine()),
	}
}

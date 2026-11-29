// Package authoredthrough is a schema internal/entgen's tests load: a part whose Authored fields
// record their authors on the thing it belongs to, and a piece of the part that does so through it.
package authoredthrough

import (
	"entgo.io/ent"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"

	"github.com/getsphericon/sphericon/ent/schema"
)

// Workspace is the tenant root the WorkspaceMixin's edge names.
type Workspace struct{ ent.Schema }

func (Workspace) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("things", Thing.Type),
		edge.To("thing_authors", ThingAuthor.Type),
		edge.To("parts", Part.Type),
		edge.To("pieces", Piece.Type),
		edge.To("api_tokens", ApiToken.Type),
	}
}

// User and ApiToken are what an author table references.
type User struct{ ent.Schema }

type ApiToken struct{ ent.Schema }

func (ApiToken) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.WorkspaceMixin{Ref: "api_tokens"}}
}

// Thing has no Authored field of its own: its parts' are its content.
type Thing struct{ ent.Schema }

func (Thing) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "things"}}
}

func (Thing) Fields() []ent.Field {
	return []ent.Field{
		field.String("name"),
	}
}

func (Thing) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("parts", Part.Type),
	}
}

type ThingAuthor struct{ ent.Schema }

func (ThingAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "thing_authors"}, schema.AuthorMixin{Of: Thing.Type}}
}

func (ThingAuthor) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthorTable("thing_authors")}
}

// Part is authored through its Thing.
type Part struct{ ent.Schema }

func (Part) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthoredThrough{Edge: "thing"}}
}

func (Part) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "parts"}}
}

func (Part) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("thing_id"),
		field.String("body").Annotations(schema.Authored{}),
	}
}

func (Part) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("thing", Thing.Type).Ref("parts").Field("thing_id").Required().Unique(),
		edge.To("pieces", Piece.Type),
	}
}

// Piece is authored through its Part, and so through the Part's Thing.
type Piece struct{ ent.Schema }

func (Piece) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthoredThrough{Edge: "part"}}
}

func (Piece) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "pieces"}}
}

func (Piece) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("part_id"),
		field.String("label").Annotations(schema.Authored{}),
	}
}

func (Piece) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("part", Part.Type).Ref("pieces").Field("part_id").Required().Unique(),
	}
}

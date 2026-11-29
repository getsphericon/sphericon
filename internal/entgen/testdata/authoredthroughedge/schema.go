// Package authoredthroughedge is a schema internal/entgen's tests load: a part authored through an
// edge it does not have, and a piece authored through an optional edge, so neither reaches an
// author table.
package authoredthroughedge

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

type Thing struct{ ent.Schema }

func (Thing) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "things"}}
}

func (Thing) Fields() []ent.Field {
	return []ent.Field{
		field.String("body").Annotations(schema.Authored{}),
	}
}

func (Thing) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("pieces", Piece.Type),
	}
}

type ThingAuthor struct{ ent.Schema }

func (ThingAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "thing_authors"}, schema.AuthorMixin{Of: Thing.Type}}
}

func (ThingAuthor) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthorTable("thing_authors")}
}

// Part names an edge it does not have.
type Part struct{ ent.Schema }

func (Part) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthoredThrough{Edge: "ghost"}}
}

func (Part) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "parts"}}
}

func (Part) Fields() []ent.Field {
	return []ent.Field{
		field.String("body").Annotations(schema.Authored{}),
	}
}

// Piece's edge to its Thing is optional: a row without one has no object to record on.
type Piece struct{ ent.Schema }

func (Piece) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthoredThrough{Edge: "thing"}}
}

func (Piece) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "pieces"}}
}

func (Piece) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("thing_id").Optional().Nillable(),
		field.String("label").Annotations(schema.Authored{}),
	}
}

func (Piece) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("thing", Thing.Type).Ref("pieces").Field("thing_id").Unique(),
	}
}

// Package authorswithoutauthored is a schema internal/entgen's tests load: an author table whose
// object has no Authored field.
package authorswithoutauthored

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
		field.String("body"),
	}
}

// ThingAuthor keeps the authors of Thing, whose body is not Authored.
type ThingAuthor struct{ ent.Schema }

func (ThingAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{schema.TimeMixin{}, schema.WorkspaceMixin{Ref: "thing_authors"}, schema.AuthorMixin{Of: Thing.Type}}
}

func (ThingAuthor) Annotations() []entschema.Annotation {
	return []entschema.Annotation{schema.AuthorTable("thing_authors")}
}

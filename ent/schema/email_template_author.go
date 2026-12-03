package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// EmailTemplateAuthor is an Author of a Template (ADR 0132, GLOSSARY: Author): who wrote a change
// to its name or content. A Template is never approved, so its rows keep every author since it was
// made, across the Schedules of the Broadcasts that copy it; the scoped client writes them in the
// transaction of every such write, and the Template's reads read them.
type EmailTemplateAuthor struct {
	ent.Schema
}

func (EmailTemplateAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "email_template_authors"}}
}

func (EmailTemplateAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "email_template_authors"}, AuthorMixin{Of: EmailTemplate.Type}}
}

func (EmailTemplateAuthor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
	}
}

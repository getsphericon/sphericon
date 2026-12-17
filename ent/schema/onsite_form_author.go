package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
)

// OnsiteFormAuthor is an Author of an On-site form (ADR 0132, GLOSSARY: Author): who wrote a change to its draft
// since its last Publish, which stamps its unapproved rows approved; a Revert deletes them. The
// scoped client writes it in the transaction of every write that changes an Authored field of the
// On-site form's versions (schema.AuthoredThrough); the review of the On-site form's draft reads its unapproved rows.
type OnsiteFormAuthor struct {
	ent.Schema
}

func (OnsiteFormAuthor) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "onsite_form_authors"}}
}

func (OnsiteFormAuthor) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "onsite_form_authors"}, AuthorMixin{Of: OnsiteForm.Type}}
}

func (OnsiteFormAuthor) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
	}
}

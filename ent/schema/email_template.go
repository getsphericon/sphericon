package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
)

// EmailTemplate is a workspace-scoped, reusable email body. Broadcasts copy from
// a template (no FK) so editing or deleting a template never affects a sent or
// in-flight broadcast. Its name and content are Authored: who changes them is kept in
// EmailTemplateAuthor, every author since it was made, since nothing approves a Template (ADR 0132).
type EmailTemplate struct {
	ent.Schema
}

func (EmailTemplate) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "email_templates"},
		Audited{Action: "template", NameField: NameColumn},
	}
}

func (EmailTemplate) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "email_templates"}, RevisionMixin{}}
}

func (EmailTemplate) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).
			Annotations(Authored{}).
			NotEmpty(),
		field.String("subject").
			Annotations(Authored{}).
			Default(""),
		// Email-ready HTML with Liquid merge tags (ADR 0040).
		field.String("body").
			Annotations(Authored{}).
			Default(""),
		// The editor's JSON document (ADR 0040), set only when the Template was written as a
		// document; the server rendered body from it in the same save. A body-only write clears it.
		field.JSON("doc", json.RawMessage{}).
			Annotations(Authored{}).
			Optional(),
		// The editor version that rendered doc; set and cleared with it.
		field.String("editor_version").
			Annotations(Authored{}).
			Optional().
			Nillable(),
	}
}

func (EmailTemplate) Edges() []ent.Edge {
	return []ent.Edge{
		// The Latch of a Transactional send's reference (ADR 0132) dies with it.
		edge.To("transactional_use", EmailTemplateTransactionalUse.Type).
			Unique().
			Annotations(entsql.OnDelete(entsql.Cascade)),
		// Its authors, which its reads list (ADR 0132).
		edge.From("authors", EmailTemplateAuthor.Type).
			Ref("email_template"),
	}
}

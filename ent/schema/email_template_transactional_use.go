package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// EmailTemplateTransactionalUse is the Latch of a Template a Transactional send has referenced (ADR
// 0132): editing such a Template changes mail that goes out at once, so over MCP it is send-class.
// The row is the Latch: inserted in the transaction of the first Transactional send that references
// the Template (its created_at is when), a later send's insert doing nothing, and never removed but
// with the Template. It lives beside the Template, not in it, so a send moves no revision an editor
// holds (ADR 0168).
type EmailTemplateTransactionalUse struct {
	ent.Schema
}

func (EmailTemplateTransactionalUse) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "email_template_transactional_uses"},
		entsql.WithUpsert(true),
	}
}

func (EmailTemplateTransactionalUse) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "email_template_transactional_uses"}}
}

func (EmailTemplateTransactionalUse) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			StorageKey("id").
			Immutable(),
		// One per Template.
		field.Int64("template_id").
			Unique().
			Immutable(),
	}
}

func (EmailTemplateTransactionalUse) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("template", EmailTemplate.Type).
			Ref("transactional_use").
			Field("template_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (EmailTemplateTransactionalUse) Indexes() []ent.Index {
	return []ent.Index{
		// Serves both foreign keys: the Workspace's and the Template's composite one.
		index.Fields("workspace_id", "template_id"),
	}
}

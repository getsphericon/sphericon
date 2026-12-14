package schema

import (
	"encoding/json"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/emailblocks"
	"github.com/getsphericon/sphericon/internal/vocabulary/templatepurpose"
)

// EmailTemplate is a workspace-scoped, reusable email body. Broadcasts copy from
// a template (no FK) so editing or deleting a template never affects a sent or
// in-flight broadcast. Its name and content are Authored: who changes them is kept in
// EmailTemplateAuthor, every author since it was made, since nothing approves a Template (ADR 0132).
//
// A Template is discarded, never deleted (ADR 0246, 0049): a message keeps the id of the Template it
// was rendered from.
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
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "email_templates"}, DiscardMixin{}, RevisionMixin{}}
}

func (EmailTemplate) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String(NameColumn).
			Annotations(Authored{}).
			NotEmpty(),
		// What the Template is for, chosen when it is made and never changed (ADR 0255): a Broadcast
		// and an Automation copy marketing Templates, a Transactional send references transactional ones.
		field.Enum("purpose").
			GoType(templatepurpose.Purpose("")).
			Default(string(templatepurpose.Marketing)).
			Immutable(),
		field.String("subject").
			Annotations(Authored{}).
			Default(""),
		// The line an inbox shows after the subject, rendered into body as its preheader (ADR 0218).
		field.String("preview_text").
			Annotations(Authored{}).
			Default(""),
		// The message's style (ADR 0218), copied from the Brand kit when the Template is made.
		field.JSON("style", emailblocks.Style{}).
			Annotations(Authored{}),
		// Email-ready HTML with Liquid merge tags: the render of doc, style and preview_text, made in
		// the save that writes them (ADR 0218); empty while doc is unset.
		field.String("body").
			Annotations(Authored{}).
			Default(""),
		// The message's document of Email blocks, BlockNote's Block[] (ADR 0218); unset while nothing
		// is written.
		field.JSON("doc", json.RawMessage{}).
			Annotations(Authored{}).
			Optional(),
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

func (EmailTemplate) Indexes() []ent.Index {
	return []ent.Index{
		// Backs the external Template list (ADR 0222): the keyset page newest first over
		// (created_at, id) inside one Workspace, which costs the same on every page.
		index.Fields("workspace_id", "created_at", "id"),
	}
}

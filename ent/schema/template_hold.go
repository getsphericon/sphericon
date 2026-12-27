package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/vocabulary/automationstep"
)

// TemplateHold is a source held because Meta does not let its WhatsApp template be sent (ADR 0079,
// hold reason template_unavailable): a Broadcast, or one send Step of an Automation. It holds for the
// template it names on the number it was refused through, so a source that names another one is not
// held by it. The source retries one message at retry_at, and no longer once stopped_at is set. Only
// internal/domain/sending/templateholds writes it.
type TemplateHold struct {
	ent.Schema
}

func (TemplateHold) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "template_holds"}, entsql.WithUpsert(true)}
}

func (TemplateHold) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "template_holds"}}
}

func (TemplateHold) Fields() []ent.Field {
	return []ent.Field{
		// The source: a Broadcast, or an Automation with the id of its Step.
		field.Int64("broadcast_id").
			Optional().
			Nillable().
			Immutable(),
		field.Int64("automation_id").
			Optional().
			Nillable().
			Immutable(),
		field.UUID("step_id", automationstep.ID{}).
			Optional().
			Nillable().
			Immutable(),
		// The number the template was refused through, and the template.
		field.Int64("integration_id"),
		field.String("template_name").
			NotEmpty(),
		field.String("template_language").
			NotEmpty(),
		// When the next message is retried: the templates are read from Meta first.
		field.Time("retry_at").
			Annotations(Attribute("the hourly retry's bookkeeping")),
		// When Meta was found to have withdrawn the template for good: nothing is retried after it.
		field.Time("stopped_at").
			Optional().
			Nillable().
			Annotations(Latch()),
	}
}

func (TemplateHold) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("broadcast", Broadcast.Type).
			Ref("template_holds").
			Field("broadcast_id").
			Unique().
			Immutable(),
		edge.From("automation", Automation.Type).
			Ref("template_holds").
			Field("automation_id").
			Unique().
			Immutable(),
		edge.From("integration", Integration.Type).
			Ref("template_holds").
			Field("integration_id").
			Unique().
			Required(),
	}
}

func (TemplateHold) Indexes() []ent.Index {
	return []ent.Index{
		// One hold per source: NULLs are distinct, so each key covers its own kind of source.
		index.Fields("workspace_id", "broadcast_id").
			Unique().
			StorageKey("template_holds_workspace_id_broadcast_id"),
		index.Fields("workspace_id", "automation_id", "step_id").
			Unique().
			StorageKey("template_holds_workspace_id_automation_id_step_id"),
		// Serves the Integration's composite foreign key.
		index.Fields("workspace_id", "integration_id"),
	}
}

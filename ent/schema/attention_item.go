package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AttentionItem is an ongoing blocked episode recorded by the observation job (ADR 0187).
type AttentionItem struct{ ent.Schema }

func (AttentionItem) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "attention_items"}}
}
func (AttentionItem) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		field.String("kind").Immutable().NotEmpty(),
		field.String("object_type").Immutable().NotEmpty(),
		field.String("object_id").Immutable().NotEmpty(),
		field.Time("started_at").Immutable().Annotations(Attribute("part of the episode identity delivered to subscribers")),
	}
}
func (AttentionItem) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id", "kind", "object_type", "object_id").Unique()}
}

package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AttentionBaseline marks that the Workspace's first observation has been recorded, even
// when it had no blocked items. Losing the last subscription removes the marker (ADR 0187).
type AttentionBaseline struct{ ent.Schema }

func (AttentionBaseline) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "attention_baselines"}}
}
func (AttentionBaseline) Fields() []ent.Field { return []ent.Field{field.Int64("id").Immutable()} }
func (AttentionBaseline) Indexes() []ent.Index {
	return []ent.Index{index.Fields("workspace_id").Unique()}
}

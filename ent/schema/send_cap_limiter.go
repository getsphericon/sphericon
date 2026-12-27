package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// SendCapLimiter is what a Workspace sent under its Send cap over the last 24 hours (ADR 0067, ADR
// 0406): at most one row per Workspace, created lazily on the first send under a Send cap. The row
// stores what went out and not the cap, so a changed Send cap takes effect at once.
type SendCapLimiter struct {
	ent.Schema
}

func (SendCapLimiter) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "send_cap_limiters"},
		entsql.WithUpsert(true),
	}
}

func (SendCapLimiter) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "send_cap_limiters"}}
}

func (SendCapLimiter) Fields() []ent.Field {
	return []ent.Field{
		// The messages that went out under the Send cap, by the hour of the clock in hours since the
		// Unix epoch (dailylimit.Sent): only the hours that still count. NULL is none.
		field.JSON("sent_by_hour", map[int64]int{}).
			Optional(),
		// The last release's columns (ADR 0368): sent_by_hour holds the count now.
		field.Float("day_tokens").
			Optional().
			Nillable().
			Deprecated("replaced by sent_by_hour"),
		field.Time("refilled_at").
			Optional().
			Nillable().
			Deprecated("replaced by sent_by_hour").
			Annotations(Attribute("read by the last release alone")),
	}
}

func (SendCapLimiter) Indexes() []ent.Index {
	return []ent.Index{
		// One row per Workspace.
		index.Fields("workspace_id").Unique(),
	}
}

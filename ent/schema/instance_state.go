package schema

import (
	"crypto/rand"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// InstanceState is the one row an Instance keeps about itself (ADR 0032): its random
// Instance id, the Owner's telemetry setting, whether the Telemetry report notice was
// acknowledged, when a report was last sent, the newest release the Release check
// found, the sign-up switch and the key that seals public ids. It belongs to the Instance, not a Workspace (no
// Workspace edge, no scoped wrapper); the default Send cap is suspension's (DefaultSendCap). Row
// id 1 is created at first start by internal/instancestates.
type InstanceState struct {
	ent.Schema
}

func (InstanceState) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entsql.Annotation{Table: "instance_state"},
	}
}

func (InstanceState) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}}
}

func (InstanceState) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// ActivityWorkspaceID is Staff's choice of destination for Instance activity (ADR 0225).
		field.Int64("activity_workspace_id").Optional().Nillable(),
		// SignUp is a Staff member's choice to open or close sign-up (ADR 0237); `mode_default`
		// follows the Mode (open in saas, closed in selfhosted).
		field.Enum("sign_up").
			Values("mode_default", "open", "closed").
			Default("mode_default").
			Annotations(Attribute(reasonSetting)),
		// InstanceID is derived from nothing: random bytes, generated once.
		field.String("instance_id").
			Immutable().
			DefaultFunc(rand.Text),
		// TelemetryEnabled is the Owner's in-app choice, on until they switch it off
		// (ADR 0032). The environment can override it (see internal/instancestates).
		field.Bool("telemetry_enabled").
			Annotations(Attribute(reasonSetting)).
			Default(true),
		// NoticeAcknowledgedAt is when an Owner acknowledged the one-time notice.
		field.Time("notice_acknowledged_at").
			Annotations(Latch()).
			Optional().
			Nillable(),
		// LastReportSentAt is when the last Telemetry report was sent.
		field.Time("last_report_sent_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
		// LatestRelease is the newest release the Release check found (a bare version).
		field.String("latest_release").
			Optional().
			Nillable(),
		// LatestReleaseCheckedAt is when the Release check last succeeded.
		field.Time("latest_release_checked_at").
			Annotations(Attribute(reasonLatest)).
			Optional().
			Nillable(),
	}
}

func (InstanceState) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("activity_workspace", Workspace.Type).
			Field("activity_workspace_id").
			Unique().
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

func (InstanceState) Indexes() []ent.Index {
	return []ent.Index{index.Fields("activity_workspace_id")}
}

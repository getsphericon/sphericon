package schema

import (
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"

	"github.com/getsphericon/sphericon/internal/kernel/bounds"
)

// ControlGroupPeriod is one period of a Workspace's Control group (ADR 0163): while it is open
// (ended_at null) the Contacts its salt and share draw receive no marketing message, and the report
// compares their Orders with everyone else's from started_at to ended_at. Membership is a hash of
// the salt and the Contact's id, read in SQL by Send-eligibility, so no list of members is kept. A
// Workspace has at most one open period; a reset, a change of the share or turning the group off
// ends it, and the ended rows stay for the report. Only internal/domain/identity/workspaces writes
// it, with the Workspace's revision (ADR 0119) and a `workspace.control_group_change` Audit entry.
type ControlGroupPeriod struct {
	ent.Schema
}

func (ControlGroupPeriod) Annotations() []schema.Annotation {
	a := TableWithEnumChecks("control_group_periods", ControlGroupPeriod{}.Fields())
	// A share of 1 to 20% of the Contacts (ADR 0163).
	a.Checks["control_group_periods_share_check"] = fmt.Sprintf("share BETWEEN %d AND %d", bounds.ControlGroupShareMin, bounds.ControlGroupShareMax)
	// A period ends after it starts.
	a.Checks["control_group_periods_ended_at_check"] = "ended_at IS NULL OR ended_at >= started_at"
	return []schema.Annotation{a}
}

func (ControlGroupPeriod) Mixin() []ent.Mixin {
	return []ent.Mixin{TimeMixin{}, WorkspaceMixin{Ref: "control_group_periods"}}
}

func (ControlGroupPeriod) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			StorageKey("id").
			Immutable(),
		// The random value membership hashes with the Contact's id. It draws the period's group and
		// is never shown.
		field.String("salt").
			NotEmpty().
			Immutable(),
		// The percentage of the Contacts in the group, 1 to 20.
		field.Int("share").
			Immutable(),
		// When the period began: the report counts Orders from it.
		field.Time("started_at").
			Immutable().
			Annotations(Attribute("the start of the report's period, fixed when the period is created")),
		// When the period ended (nil while it is open): the report counts Orders up to it.
		field.Time("ended_at").
			Optional().
			Nillable().
			Annotations(Latch()),
	}
}

func (ControlGroupPeriod) Indexes() []ent.Index {
	return []ent.Index{
		// At most one open period per Workspace: the one Send-eligibility reads.
		index.Fields("workspace_id").
			Unique().
			Annotations(entsql.IndexWhere("ended_at IS NULL")).
			StorageKey(ControlGroupOpenPeriodIndex),
		// The report lists a Workspace's periods newest first.
		index.Fields("workspace_id", "started_at"),
	}
}

// ControlGroupOpenPeriodIndex is the unique index of a Workspace's open Control group period.
const ControlGroupOpenPeriodIndex = "control_group_periods_open"

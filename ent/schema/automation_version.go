package schema

import (
	"fmt"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/getsphericon/sphericon/internal/kernel/automationstep"
	"github.com/getsphericon/sphericon/internal/kernel/bounds"
	"github.com/getsphericon/sphericon/internal/kernel/conditiontree"
	"github.com/getsphericon/sphericon/internal/kernel/datetrigger"
	"github.com/getsphericon/sphericon/internal/kernel/eventmatcher"
)

// AutomationVersion is one copy of an Automation's definition: its Trigger, exit and goal matchers
// and steps (ADR 0049, ADR 0065, GLOSSARY: Automation version). Each send step names its own
// Integration inside the steps (ADR 0081). The Automation points at its live version
// and at its draft, the one version above live. An Enrollment begins on the live version and
// stays on it; only the draft is rewritten in place, and nothing ever stands on it. The name,
// status and archiving stay on the Automation.
type AutomationVersion struct {
	ent.Schema
}

// Annotations adds to the enum checks the shape of the steps, of the Trigger's filter and of the exit
// and goal matchers, the cooldown's floor (ADR 0127) and that an Enrollment key is no empty name
// (ADR 0165).
func (AutomationVersion) Annotations() []schema.Annotation {
	a := TableWithEnumChecks("automation_versions", AutomationVersion{}.Fields())
	a.Checks["automation_versions_steps_check"] = stepsCheck("steps")
	a.Checks["automation_versions_trigger_filter_check"] = conditionCheck("trigger_filter")
	a.Checks["automation_versions_trigger_filter_entries_check"] = conditionEntriesCheck("trigger_filter")
	a.Checks["automation_versions_exits_check"] = jsonCheck("exits", "array")
	a.Checks["automation_versions_goal_check"] = jsonCheck("goal", "object")
	a.Checks["automation_versions_cooldown_check"] = fmt.Sprintf("cooldown_seconds >= %d", bounds.EntryCooldownMin)
	a.Checks["automation_versions_enrollment_key_check"] = "enrollment_key IS NULL OR enrollment_key <> ''"
	a.Checks["automation_versions_trigger_date_check"] = "trigger_date IS NULL OR " + jsonCheck("trigger_date", "object")
	// A Trigger is an Event matcher or a date (ADR 0126): a date Trigger has no action, filter or
	// Enrollment key, and keeps the default Entry policy and cooldown, which it does not take.
	a.Checks["automation_versions_trigger_kind_check"] = fmt.Sprintf(
		"(trigger_date IS NULL AND trigger_action <> '') OR (trigger_date IS NOT NULL AND trigger_action = '' AND "+
			"trigger_filter IS NULL AND enrollment_key IS NULL AND entry_policy = 'once' AND cooldown_seconds = %d)",
		bounds.TriggerCooldownDefault)
	// Its definition is the Automation's content (ADR 0132): an edit of the draft records its author
	// on the Automation.
	return []schema.Annotation{a, AuthoredThrough{Edge: "automation"}}
}

func (AutomationVersion) Mixin() []ent.Mixin {
	return []ent.Mixin{
		TimeMixin{}, WorkspaceMixin{Ref: "automation_versions"},
		VersionMixin{Owner: "automation", OwnerType: Automation.Type, Table: "automation_versions"},
	}
}

func (AutomationVersion) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").Immutable(),
		// The steps (automationstep.Path), a jsonb object (ADR 0169): the root path of Steps
		// (ADR 0122) with the id every version keeps, {"id":<uuid>,"steps":[{"id":<uuid>,
		// "type":"email","subject":..,"body":<html>,"integrationId":N},{"id":<uuid>,"type":"wait",
		// "seconds":N}]}. A send step's integrationId is the Integration it sends through, absent for
		// its Channel's default (ADR 0081). Every version is written with its steps, so the column has
		// no default. Sensitive: HTTP steps carry sealed URL, header values and secret (ADR 0039). The
		// version is not audited itself: the Automation's own entries say it was archived or restored.
		field.JSON("steps", automationstep.Path{}).
			Annotations(Sensitive{}, Authored{}),
		// The version's Trigger is an Event matcher (ADR 0133, eventmatcher.Matcher): the
		// Event.action that enrolls a Contact (e.g. "contact.created", "email.opened", a custom
		// collect event), a column of its own for the hot lookup of the live versions an action
		// starts, and the filter on that Event's own properties (conditiontree.EventFilter), a
		// jsonb object (ADR 0169) that Postgres runs as one SQL/JSON path (ADR 0180). NULL is no
		// filter: every Event of the action enrolls.
		// A date Trigger (ADR 0126) leaves the action empty and stores the date in trigger_date.
		field.String("trigger_action").
			Annotations(Authored{}),
		field.JSON("trigger_filter", &conditiontree.EventFilter{}).
			Annotations(Authored{}).
			Optional(),
		// A date Trigger (ADR 0126, datetrigger.Date), a jsonb object (ADR 0169): the field (the
		// birthday or a datetime Custom field by its key), the recurrence, the offset in days and the
		// local time of its occurrences. NULL for an Event Trigger.
		field.JSON("trigger_date", &datetrigger.Date{}).
			Annotations(Authored{}).
			Optional(),
		// The Event matchers that end an active Enrollment on this version early (`exited`), a
		// jsonb list (ADR 0169), and the one that ends it as having reached its goal
		// (`goal_reached`), a jsonb object, NULL for none (ADR 0133, eventmatcher.Matcher). Each is
		// an action and an optional filter on that Event's own properties; they may share an action
		// with the Trigger and with each other, and an Event matching the goal and an exit reaches
		// the goal.
		field.JSON("exits", []eventmatcher.Matcher{}).
			Default([]eventmatcher.Matcher{}).
			Annotations(entsql.Default("[]"), Authored{}),
		field.JSON("goal", &eventmatcher.Matcher{}).
			Annotations(Authored{}).
			Optional(),
		// The Entry policy of the Event Trigger (ADR 0127): `once` enrolls a Contact in the
		// Automation at most once, ever; `again` enrolls it again once its previous Enrollment
		// ended and cooldown_seconds passed since that Enrollment began. The policy of the version
		// an Enrollment would begin on decides, for every way in.
		field.Enum("entry_policy").
			Values("once", "again").
			Default("once").
			Annotations(Authored{}),
		// The least time in seconds from the beginning of a Contact's previous Enrollment in the
		// Automation to the next under `again`: at least an hour, which is also its default.
		field.Int("cooldown_seconds").
			Default(bounds.TriggerCooldownDefault).
			Annotations(Authored{}),
		// The Enrollment key of the Event Trigger (ADR 0165): the name of a property of the
		// triggering Event (`order_id`) by whose value a Contact may have several active
		// Enrollments in the Automation, one per value, the Entry policy and the cooldown counting
		// per value. NULL is no key: one active Enrollment per Contact. A property name is checked
		// for form only, as a filter's keys are (ADR 0133).
		field.String("enrollment_key").
			Annotations(Authored{}).
			Optional().
			Nillable(),
	}
}

func (AutomationVersion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("runs", AutomationRun.Type),
	}
}

func (AutomationVersion) Indexes() []ent.Index {
	return []ent.Index{
		// Trigger lookup: the live versions for a given event action.
		index.Fields("workspace_id", "trigger_action"),
		// The date scheduler's tick: the versions with a date Trigger, across Workspaces, a few
		// among many.
		index.Fields("workspace_id", "automation_id").
			Annotations(entsql.IndexWhere("trigger_date IS NOT NULL")).
			StorageKey("automation_versions_date_trigger"),
	}
}
